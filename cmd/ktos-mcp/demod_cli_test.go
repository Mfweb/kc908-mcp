// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mfweb/ktos-mcp/internal/device"
)

type fakeCLIDemodDev struct {
	sessionID uint32
	channels  uint32
	rateHz    uint32
	pullsLeft int
	stopped   bool
}

func (f *fakeCLIDemodDev) DemodStatus(_ context.Context) (device.DemodStatusInfo, error) {
	return device.DemodStatusInfo{
		DemodMode:    device.DemodModeFM,
		Format:       device.DemodFmtPCM16,
		State:        device.DemodStateStreaming,
		Channels:     f.channels,
		SampleRateHz: f.rateHz,
		SessionID:    f.sessionID,
		TunedFreqHz:  99100000,
	}, nil
}

func (f *fakeCLIDemodDev) DemodStart(_ context.Context, cfg device.DemodStartConfig) (device.DemodStatusInfo, error) {
	f.sessionID = 5
	f.channels = cfg.Channels
	if f.channels == 0 {
		f.channels = 2
	}
	f.rateHz = cfg.SampleRateHz
	if f.rateHz == 0 {
		f.rateHz = 32000
	}
	return f.DemodStatus(context.Background())
}

func (f *fakeCLIDemodDev) DemodStop(_ context.Context, _ uint32) (device.DemodStatusInfo, error) {
	f.stopped = true
	return device.DemodStatusInfo{State: device.DemodStateIdle}, nil
}

func (f *fakeCLIDemodDev) DemodPull(_ context.Context, _ uint32, buf []byte) (int, device.DemodPullInfo, error) {
	if f.pullsLeft <= 0 {
		return 0, device.DemodPullInfo{Flags: device.DemodPullSessionEnded}, nil
	}
	f.pullsLeft--
	n := 320 * int(f.channels) * 2
	if n > len(buf) {
		n = len(buf)
	}
	for i := 0; i < n; i += 2 {
		binary.LittleEndian.PutUint16(buf[i:], uint16(int16(1234)))
	}
	fl := device.DemodPullStreaming | device.DemodPullSquelchOpen
	if f.pullsLeft > 0 {
		fl |= device.DemodPullMoreData
	}
	return n, device.DemodPullInfo{
		DemodMode:    device.DemodModeFM,
		Format:       device.DemodFmtPCM16,
		State:        device.DemodStateStreaming,
		Channels:     f.channels,
		SessionID:    f.sessionID,
		Flags:        fl,
		SampleRateHz: f.rateHz,
		TunedFreqHz:  99100000,
	}, nil
}

func (*fakeCLIDemodDev) Close() {}

func TestRunDemodCLIFileWAV(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	outPath := filepath.Join(t.TempDir(), "out.wav")
	dev := &fakeCLIDemodDev{pullsLeft: 4}
	var stdout, stderr bytes.Buffer

	rc := runDemodCLI(ctx, dev, demodCLIOptions{
		capture:    true,
		outFile:    outPath,
		sampleRate: 16000,
		channels:   "mono",
	}, &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("rc = %d, stderr = %s", rc, stderr.String())
	}
	if !dev.stopped {
		t.Fatal("expected DemodStop on exit")
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	wantPCM := uint32(4 * 320 * 2)
	if uint32(len(data)) != 44+wantPCM {
		t.Fatalf("wav len = %d, want %d", len(data), 44+wantPCM)
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		t.Fatalf("bad RIFF/WAVE header")
	}
	if got := binary.LittleEndian.Uint32(data[40:44]); got != wantPCM {
		t.Fatalf("WAV data size = %d, want %d", got, wantPCM)
	}
	if got := binary.LittleEndian.Uint32(data[24:28]); got != 16000 {
		t.Fatalf("WAV sample rate = %d, want 16000", got)
	}
	if got := binary.LittleEndian.Uint16(data[22:24]); got != 1 {
		t.Fatalf("WAV channels = %d, want 1", got)
	}
}

func TestRunDemodCLIStdoutPCM(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dev := &fakeCLIDemodDev{pullsLeft: 3}
	var stdout, stderr bytes.Buffer

	rc := runDemodCLI(ctx, dev, demodCLIOptions{
		capture:    true,
		useStdout:  true,
		sampleRate: 32000,
		channels:   "stereo",
		maxBytes:   1600,
	}, &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("rc = %d, stderr = %s", rc, stderr.String())
	}
	if stdout.Len() != 1600 {
		t.Fatalf("stdout len = %d, want 1600", stdout.Len())
	}
}

func TestDemodLiveNativeSDK(t *testing.T) {
	sdkPath := os.Getenv("KTOS_TEST_SDK")
	if sdkPath == "" {
		t.Skip("set KTOS_TEST_SDK to built tests/kcsdr.dll or tests/libkcsdr.so to run live native demod tests")
	}

	t.Setenv("KTOS_TEST_MODE", "2")
	t.Setenv("KTOS_TEST_FAILURE", "")

	dev := device.NewLocked(sdkPath, 0)
	defer dev.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	outPath := filepath.Join(t.TempDir(), "native_fm.wav")
	var stdout, stderr bytes.Buffer
	rc := runDemodCLI(ctx, dev, demodCLIOptions{
		capture:    true,
		outFile:    outPath,
		sampleRate: 16000,
		channels:   "stereo",
		maxBytes:   8000,
	}, &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("native demod CLI rc=%d stderr=%s", rc, stderr.String())
	}

	wav, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(wav) != 44+8000 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		t.Fatalf("unexpected native WAV len=%d", len(wav))
	}
	// Sample 4 of fake_demod_emu 1 kHz sine @ 16 kHz peaks at +16384 on L channel.
	peakL := int16(binary.LittleEndian.Uint16(wav[44+4*4:]))
	if peakL != 16384 {
		t.Fatalf("native WAV sample[4].L = %d, want 16384", peakL)
	}
}
