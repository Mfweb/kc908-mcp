// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mfweb/ktos-mcp/internal/device"
)

type demodCLIOptions struct {
	capture     bool
	outFile     string
	useStdout   bool
	format      string // "wav" or "pcm" (empty -> "pcm" for stdout, "wav" for file)
	sampleRate  uint32
	channels    string
	gateSquelch bool
	durationSec uint32
	maxBytes    uint64
}

func (o demodCLIOptions) active() bool {
	return o.capture
}

func writeWAVHeader(w io.Writer, sampleRateHz, channels, dataBytes uint32) error {
	if channels != 2 {
		channels = 1
	}
	var hdr [44]byte
	copy(hdr[0:4], "RIFF")
	if dataBytes == 0xFFFFFFFF {
		binary.LittleEndian.PutUint32(hdr[4:8], 0xFFFFFFFF)
	} else {
		binary.LittleEndian.PutUint32(hdr[4:8], 36+dataBytes)
	}
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1)
	binary.LittleEndian.PutUint16(hdr[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(hdr[24:28], sampleRateHz)
	blockAlign := uint16(channels * 2)
	binary.LittleEndian.PutUint32(hdr[28:32], sampleRateHz*uint32(blockAlign))
	binary.LittleEndian.PutUint16(hdr[32:34], blockAlign)
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], dataBytes)
	_, err := w.Write(hdr[:])
	return err
}

func runDemodCLI(ctx context.Context, dev device.DemodDevice, opt demodCLIOptions, stdout, stderr io.Writer) int {
	if opt.outFile == "" && !opt.useStdout {
		fmt.Fprintln(stderr, "demod capture error: specify --demod-out PATH or --demod-stdout")
		return 2
	}
	if opt.outFile != "" && opt.useStdout {
		fmt.Fprintln(stderr, "demod capture error: specify only one of --demod-out or --demod-stdout")
		return 2
	}

	format := strings.ToLower(strings.TrimSpace(opt.format))
	if format == "" {
		if opt.useStdout {
			format = "pcm"
		} else {
			format = "wav"
		}
	}
	if format != "wav" && format != "pcm" {
		fmt.Fprintf(stderr, "demod capture error: invalid --demod-format %q (expected wav or pcm)\n", opt.format)
		return 2
	}

	rateHz, err := device.ValidateDemodSampleRate(opt.sampleRate)
	if err != nil {
		fmt.Fprintf(stderr, "demod capture error: %v\n", err)
		return 2
	}
	reqCh, err := device.ParseDemodChannels(opt.channels)
	if err != nil {
		fmt.Fprintf(stderr, "demod capture error: %v\n", err)
		return 2
	}

	var startFlags uint32
	if opt.gateSquelch {
		startFlags |= device.DemodStartGateSquelch
	}

	var (
		out      io.Writer = stdout
		file     *os.File
		seekable bool
	)
	if opt.outFile != "" {
		f, err := os.Create(opt.outFile)
		if err != nil {
			fmt.Fprintf(stderr, "demod capture error: create %s: %v\n", opt.outFile, err)
			return 1
		}
		file = f
		out = f
		seekable = true
		defer file.Close()
	}

	st, err := dev.DemodStart(ctx, device.DemodStartConfig{
		Format:       device.DemodFmtPCM16,
		Channels:     reqCh,
		SampleRateHz: rateHz,
		Flags:        startFlags,
	})
	if err != nil {
		fmt.Fprintf(stderr, "demod capture error: start failed: %v\n", err)
		return 1
	}
	sessionID := st.SessionID
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = dev.DemodStop(stopCtx, sessionID)
	}()

	activeCh := st.Channels
	if activeCh != 1 && activeCh != 2 {
		activeCh = 1
	}
	activeRate := st.SampleRateHz
	if activeRate == 0 {
		activeRate = rateHz
	}

	headerWritten := false
	if format == "wav" && seekable {
		if err := writeWAVHeader(out, activeRate, activeCh, 0); err != nil {
			fmt.Fprintf(stderr, "demod capture error: write header: %v\n", err)
			return 1
		}
		headerWritten = true
	}

	fmt.Fprintf(stderr, "demod streaming started: session=%d mode=%s freq=%d Hz rate=%d Hz channels=%d format=%s\n",
		sessionID, device.DemodModeName(st.DemodMode), st.TunedFreqHz, activeRate, activeCh, format)

	buf := make([]byte, device.DemodPullMaxPayload)
	var (
		writtenPCM uint64
		deadline   time.Time
	)
	if opt.durationSec > 0 {
		deadline = time.Now().Add(time.Duration(opt.durationSec) * time.Second)
	}

	exitCode := 0
	for ctx.Err() == nil {
		if !deadline.IsZero() && time.Now().After(deadline) {
			break
		}
		if opt.maxBytes > 0 && writtenPCM >= opt.maxBytes {
			break
		}

		n, info, pullErr := dev.DemodPull(ctx, sessionID, buf)
		if pullErr != nil {
			if ctx.Err() == nil {
				fmt.Fprintf(stderr, "demod capture error: pull failed: %v\n", pullErr)
				exitCode = 1
			}
			break
		}
		if info.Flags&device.DemodPullSessionEnded != 0 {
			break
		}

		if n > 0 {
			if info.Channels == 1 || info.Channels == 2 {
				activeCh = info.Channels
			}
			if info.SampleRateHz != 0 {
				activeRate = info.SampleRateHz
			}
			if format == "wav" && !headerWritten {
				if err := writeWAVHeader(out, activeRate, activeCh, 0xFFFFFFFF); err != nil {
					fmt.Fprintf(stderr, "demod capture error: write streaming WAV header: %v\n", err)
					exitCode = 1
					break
				}
				headerWritten = true
			}

			chunk := buf[:n]
			if opt.maxBytes > 0 && writtenPCM+uint64(len(chunk)) > opt.maxBytes {
				rem := opt.maxBytes - writtenPCM
				fb := uint64(activeCh) * 2
				rem -= rem % fb
				chunk = chunk[:rem]
			}
			if len(chunk) > 0 {
				if _, err := out.Write(chunk); err != nil {
					fmt.Fprintf(stderr, "demod capture error: write failed: %v\n", err)
					exitCode = 1
					break
				}
				writtenPCM += uint64(len(chunk))
			}
			if opt.maxBytes > 0 && writtenPCM >= opt.maxBytes {
				break
			}
		}

		if info.Flags&device.DemodPullMoreData != 0 {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Millisecond):
		}
	}

	if format == "wav" && seekable && file != nil {
		dataLen := uint32(writtenPCM)
		if writtenPCM > 0xFFFFFFFF-36 {
			dataLen = 0xFFFFFFFF
		}
		if _, err := file.Seek(0, io.SeekStart); err == nil {
			_ = writeWAVHeader(file, activeRate, activeCh, dataLen)
		}
	}

	fmt.Fprintf(stderr, "demod streaming finished: pcm_bytes=%d rate=%d Hz channels=%d\n",
		writtenPCM, activeRate, activeCh)
	return exitCode
}
