// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

// Command ktos-mcp runs the stdio Model Context Protocol (MCP) server for the
// KC908 KTOS firmware, provides one-shot diagnostic and KCApp CLI sub-modes,
// and implements the Wireshark extcap real-time protocol capture bridge over USB 3.0.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mfweb/ktos-mcp/internal/device"
	"github.com/mfweb/ktos-mcp/internal/server"
	"github.com/mfweb/ktos-mcp/internal/transfer"
)

func main() {
	os.Exit(run())
}

func resolveDefaultSDKPath() string {
	exe, err := os.Executable()
	if err != nil {
		return device.DefaultSDKName()
	}
	sdkName := device.DefaultSDKName()
	candidate := filepath.Join(filepath.Dir(exe), sdkName)
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		resolvedCandidate := filepath.Join(filepath.Dir(resolved), sdkName)
		if _, err := os.Stat(resolvedCandidate); err == nil {
			return resolvedCandidate
		}
	}
	return candidate
}

func run() int {
	defaultSDK := resolveDefaultSDKPath()

	sdkPath := flag.String("sdk", defaultSDK, fmt.Sprintf("Path to KTOS SDK (%s)", device.DefaultSDKName()))
	deviceIndex := flag.Uint("device", 0, "FT601 device index")
	extcapDeviceIndex := flag.Uint("device-index", 0, "FT601 device index (Wireshark extcap alias)")
	command := flag.String("command", "", "Execute one SDK command and exit (diagnostic CLI)")
	appUpload := flag.String("app-upload", "", "Upload a local .kcapp module over USB3")
	appName := flag.String("app-name", "", "Target .kcapp filename on SD /apps/ (default: basename of -app-upload)")
	appRun := flag.Bool("app-run", false, "Launch -app-name (or uploaded app) in the device KCApp sandbox")
	appTail := flag.Bool("app-tail", false, "Stream guest KC_CONSOLE debug output until app exits or Ctrl-C")
	appStop := flag.Bool("app-stop", false, "Stop any active foreground KCApp and exit")

	// Wireshark extcap & protocol analyzer capture CLI flags.
	extcapInterfaces := flag.Bool("extcap-interfaces", false, "List KC908 Wireshark extcap capture interfaces")
	extcapDLTs := flag.Bool("extcap-dlts", false, "List Wireshark DLT link-layer types for --extcap-interface")
	extcapConfig := flag.Bool("extcap-config", false, "List Wireshark extcap configuration options for --extcap-interface")
	extcapCapture := flag.Bool("capture", false, "Start live protocol analyzer PCAP/PCAPNG capture over USB3")
	_ = flag.String("extcap-version", "", "Wireshark extcap host version (ignored)")
	_ = flag.String("extcap-capture-filter", "", "Wireshark extcap capture filter (ignored)")
	extcapInterface := flag.String("extcap-interface", "kc908-auto", "Wireshark extcap interface (kc908-auto|kc908-wifi|kc908-bt|kc908-zigbee|kc908-lora)")
	extcapFIFO := flag.String("fifo", "", "Capture output FIFO / Windows named pipe path")
	extcapOut := flag.String("out", "", "Capture output .pcap/.pcapng file path")
	extcapStdout := flag.Bool("stdout", false, "Write raw PCAP/PCAPNG stream to stdout (for piping to tshark)")
	extcapChannel := flag.Uint("channel", 0, "Protocol analyzer channel or LoRa bank index (0 = default)")
	extcapBandRegion := flag.Uint("band-region", 0, "Protocol analyzer band, region, or scan mode")
	extcapLockChannel := flag.Bool("lock-channel", false, "Lock protocol analyzer to a single channel")
	extcapStopOnExit := flag.Bool("stop-on-exit", true, "Stop device protocol analyzer on exit if auto-launched")
	extcapDurationSec := flag.Uint("duration-sec", 0, "Optional capture duration limit in seconds (0 = unlimited)")
	extcapMaxBytes := flag.Uint64("max-bytes", 0, "Optional capture byte limit (0 = unlimited)")

	// Built-in demodulator audio streaming CLI flags.
	demodCapture := flag.Bool("demod-capture", false, "Stream built-in demodulator PCM/WAV audio over USB3")
	demodOut := flag.String("demod-out", "", "Demod audio output file path (.wav or .pcm)")
	demodStdout := flag.Bool("demod-stdout", false, "Write demod PCM/WAV stream to stdout")
	demodFormat := flag.String("demod-format", "", "Demod output format: wav or pcm (default: wav for file, pcm for stdout)")
	demodRate := flag.Uint("demod-rate", 32000, "Demod PCM sample rate in Hz (8000, 16000, or 32000)")
	demodChannels := flag.String("demod-channels", "auto", "Demod channels: auto, mono, or stereo")
	demodGateSquelch := flag.Bool("demod-gate-squelch", false, "Zero demod PCM while receiver squelch is closed")

	flag.Parse()

	idx := *deviceIndex
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "device-index" {
			idx = *extcapDeviceIndex
		}
	})

	dev := device.NewLocked(*sdkPath, uint32(idx))
	defer dev.Close()

	ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer stop()

	extcapOpt := extcapOptions{
		interfaces:  *extcapInterfaces,
		dlts:        *extcapDLTs,
		config:      *extcapConfig,
		capture:     *extcapCapture,
		iface:       *extcapInterface,
		fifo:        *extcapFIFO,
		outFile:     *extcapOut,
		useStdout:   *extcapStdout,
		channel:     uint32(*extcapChannel),
		bandRegion:  uint32(*extcapBandRegion),
		lockChannel: *extcapLockChannel,
		stopOnExit:  *extcapStopOnExit,
		durationSec: uint32(*extcapDurationSec),
		maxBytes:    *extcapMaxBytes,
	}
	if extcapOpt.active() {
		return runExtcap(ctx, dev, extcapOpt, os.Stdout, os.Stderr)
	}

	demodOpt := demodCLIOptions{
		capture:     *demodCapture,
		outFile:     *demodOut,
		useStdout:   *demodStdout,
		format:      *demodFormat,
		sampleRate:  uint32(*demodRate),
		channels:    *demodChannels,
		gateSquelch: *demodGateSquelch,
		durationSec: uint32(*extcapDurationSec),
		maxBytes:    *extcapMaxBytes,
	}
	if demodOpt.active() {
		return runDemodCLI(ctx, dev, demodOpt, os.Stdout, os.Stderr)
	}

	if *appStop {
		resp, err := dev.Call(ctx, "app_stop")
		if err != nil {
			log.Print(err)
			return 1
		}
		fmt.Println(string(resp))
		return 0
	}

	if *appUpload != "" || *appRun || *appTail {
		return runAppCLI(ctx, dev, *appUpload, *appName, *appRun, *appTail)
	}

	if *command != "" {
		resp, err := dev.Call(ctx, *command)
		if err != nil {
			log.Print(err)
			return 1
		}
		fmt.Println(string(resp))
		return 0
	}

	srv, cleanup := server.NewWithCleanup(dev, version)
	defer cleanup()

	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && ctx.Err() == nil {
		log.Print(err)
		return 1
	}
	return 0
}

func runAppCLI(ctx context.Context, dev *device.LockedDevice, uploadPath, targetName string, launch, tail bool) int {
	transfers := transfer.NewClient(dev)
	target := targetName

	if uploadPath != "" {
		data, filename, err := transfer.ReadAppBytes(transfer.AppInput{
			Filename:  target,
			LocalPath: uploadPath,
		})
		if err != nil {
			log.Print(err)
			return 1
		}
		target = filename

		res, err := transfers.UploadApp(ctx, filename, data)
		if err != nil {
			log.Print(err)
			return 1
		}
		fmt.Fprintf(os.Stderr, "Uploaded %s (%d bytes, sha256=%s)\n", res.DevicePath, res.Bytes, res.SHA256)
	}

	if launch {
		if !transfer.ValidKCAppName(target) {
			log.Print("provide -app-name or -app-upload with a valid .kcapp filename")
			return 1
		}
		if _, err := dev.Call(ctx, "app_launch "+target); err != nil {
			log.Print(err)
			return 1
		}
		fmt.Fprintf(os.Stderr, "Launched %s\n", target)
	}

	if tail {
		if err := tailAppConsole(ctx, dev); err != nil {
			log.Print(err)
			return 1
		}
	}
	return 0
}

func tailAppConsole(ctx context.Context, dev device.Device) error {
	var cursor uint64
	sawActive := false

	for ctx.Err() == nil {
		raw, err := dev.Call(ctx, fmt.Sprintf("app_console %d", cursor))
		if err != nil {
			return err
		}

		var page struct {
			State   string `json:"state"`
			Next    uint64 `json:"next"`
			Dropped uint64 `json:"dropped"`
			Text    string `json:"text"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return err
		}

		if page.Dropped > 0 {
			fmt.Fprintf(os.Stderr, "[... %d console bytes dropped ...]\n", page.Dropped)
		}
		if page.Text != "" {
			fmt.Print(page.Text)
		}

		cursor = page.Next
		if page.State != "idle" {
			sawActive = true
		} else if sawActive {
			break
		}

		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil
}
