// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mfweb/ktos-mcp/internal/device"
)

type extcapOptions struct {
	interfaces  bool
	dlts        bool
	config      bool
	capture     bool
	iface       string
	fifo        string
	outFile     string
	useStdout   bool
	channel     uint32
	bandRegion  uint32
	lockChannel bool
	stopOnExit  bool
	durationSec uint32
	maxBytes    uint64
}

func (o extcapOptions) active() bool {
	return o.interfaces || o.dlts || o.config || o.capture
}

func (o extcapOptions) outputPath() string {
	if o.fifo != "" {
		return o.fifo
	}
	return o.outFile
}

func extcapInterfaceToProtocol(iface string) (uint32, bool) {
	switch iface {
	case "", "kc908-auto":
		return device.PcapProtoAuto, true
	case "kc908-wifi":
		return device.PcapProtoWiFi, true
	case "kc908-lora":
		return device.PcapProtoLoRa, true
	case "kc908-bt":
		return device.PcapProtoBT, true
	case "kc908-zigbee":
		return device.PcapProtoZigbee, true
	default:
		return 0, false
	}
}

func runExtcap(ctx context.Context, dev device.PcapDevice, opt extcapOptions, stdout, stderr io.Writer) int {
	ignorePipeSignal()

	if opt.interfaces {
		printExtcapInterfaces(stdout)
		return 0
	}
	if opt.dlts {
		return printExtcapDLTs(ctx, dev, opt.iface, stdout, stderr)
	}
	if opt.config {
		return printExtcapConfig(opt.iface, stdout, stderr)
	}
	if opt.capture {
		return runExtcapCapture(ctx, dev, opt, stdout, stderr)
	}
	return 1
}

func printExtcapInterfaces(w io.Writer) {
	fmt.Fprintf(w, "extcap {version=%s}{help=https://kntai.com/ktos}\n", version)
	fmt.Fprintln(w, "interface {value=kc908-auto}{display=KC908 Protocol Analyzer (Active / Auto)}")
	fmt.Fprintln(w, "interface {value=kc908-wifi}{display=KC908 Wi-Fi 802.11 Analyzer (Radiotap)}")
	fmt.Fprintln(w, "interface {value=kc908-bt}{display=KC908 Bluetooth BR/EDR & BLE Analyzer (PCAPNG)}")
	fmt.Fprintln(w, "interface {value=kc908-zigbee}{display=KC908 Zigbee / IEEE 802.15.4 Analyzer (PCAPNG)}")
	fmt.Fprintln(w, "interface {value=kc908-lora}{display=KC908 LoRa / LoRaWAN Analyzer (LoRaTap)}")
}

func printExtcapDLTs(ctx context.Context, dev device.PcapDevice, iface string, stdout, stderr io.Writer) int {
	proto, ok := extcapInterfaceToProtocol(iface)
	if !ok {
		fmt.Fprintf(stderr, "ktos-mcp: unknown extcap interface %q\n", iface)
		return 1
	}

	switch proto {
	case device.PcapProtoAuto:
		dlt := device.PcapDLTIEEE80211Radiotap
		name := "IEEE802_11_RADIO"
		disp := "Active KC908 Protocol Analyzer"
		if dev != nil {
			probeCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			st, err := dev.PcapStatus(probeCtx)
			cancel()
			if err == nil && st.Linktype != 0 {
				dlt = st.Linktype
				switch st.Protocol {
				case device.PcapProtoLoRa:
					name = "LORATAP"
					disp = "LoRaTap (Active)"
				case device.PcapProtoBT:
					name = "BLUETOOTH_LE_LL_WITH_PHDR"
					disp = "Bluetooth LE/Classic (Active)"
				case device.PcapProtoZigbee:
					name = "IEEE802_15_4_TAP"
					disp = "IEEE 802.15.4 TAP (Active)"
				case device.PcapProtoWiFi:
					name = "IEEE802_11_RADIO"
					disp = "IEEE 802.11 Radiotap (Active)"
				}
			}
		}
		fmt.Fprintf(stdout, "dlt {number=%d}{name=%s}{display=%s}\n", dlt, name, disp)
		return 0
	case device.PcapProtoWiFi:
		fmt.Fprintf(stdout, "dlt {number=%d}{name=IEEE802_11_RADIO}{display=IEEE 802.11 plus radiotap header}\n",
			device.PcapDLTIEEE80211Radiotap)
		return 0
	case device.PcapProtoLoRa:
		fmt.Fprintf(stdout, "dlt {number=%d}{name=LORATAP}{display=LoRaTap}\n", device.PcapDLTLoRaTap)
		return 0
	case device.PcapProtoBT:
		fmt.Fprintf(stdout, "dlt {number=%d}{name=BLUETOOTH_LE_LL_WITH_PHDR}{display=Bluetooth LE LL with phdr}\n",
			device.PcapDLTBluetoothLEPHDR)
		return 0
	case device.PcapProtoZigbee:
		fmt.Fprintf(stdout, "dlt {number=%d}{name=IEEE802_15_4_TAP}{display=IEEE 802.15.4 TAP}\n",
			device.PcapDLTIEEE802154TAP)
		return 0
	default:
		return 1
	}
}

func printExtcapConfig(iface string, stdout, stderr io.Writer) int {
	proto, ok := extcapInterfaceToProtocol(iface)
	if !ok {
		fmt.Fprintf(stderr, "ktos-mcp: unknown extcap interface %q\n", iface)
		return 1
	}

	fmt.Fprintln(stdout, "arg {number=0}{call=--device-index}{display=FT601 Device Index}{type=integer}{default=0}{range=0,15}{tooltip=USB3 FT601 device index}")

	switch proto {
	case device.PcapProtoWiFi:
		fmt.Fprintln(stdout, "arg {number=1}{call=--channel}{display=Wi-Fi Channel}{type=integer}{default=0}{range=0,165}{tooltip=0 = sweep/keep current; 1-14 (2.4G) or 36-165 (5G)}")
		fmt.Fprintln(stdout, "arg {number=2}{call=--band-region}{display=Wi-Fi Band}{type=selector}{default=0}")
		fmt.Fprintln(stdout, "value {arg=2}{value=0}{display=2.4 GHz}{default=true}")
		fmt.Fprintln(stdout, "value {arg=2}{value=1}{display=5 GHz}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=2}{display=Dual Band (2.4 + 5 GHz)}{default=false}")
		fmt.Fprintln(stdout, "arg {number=3}{call=--lock-channel}{display=Lock Single Channel}{type=boolflag}{default=false}")
	case device.PcapProtoLoRa:
		fmt.Fprintln(stdout, "arg {number=1}{call=--channel}{display=LoRa Bank Index}{type=integer}{default=0}{range=0,7}{tooltip=8-channel bank index (0..7)}")
		fmt.Fprintln(stdout, "arg {number=2}{call=--band-region}{display=LoRa Region}{type=selector}{default=0}")
		fmt.Fprintln(stdout, "value {arg=2}{value=0}{display=CN470}{default=true}")
		fmt.Fprintln(stdout, "value {arg=2}{value=1}{display=EU868}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=2}{display=US915}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=3}{display=AS923}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=4}{display=AU915}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=5}{display=EU433}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=6}{display=ISM2400 (2.4 GHz)}{default=false}")
	case device.PcapProtoBT:
		fmt.Fprintln(stdout, "arg {number=1}{call=--channel}{display=RF Channel (0..78)}{type=integer}{default=0}{range=0,78}{tooltip=2402 + ch MHz (BLE Adv: 0=ch37, 24=ch38, 78=ch39)}")
		fmt.Fprintln(stdout, "arg {number=2}{call=--band-region}{display=Bluetooth Scan Mode}{type=selector}{default=1}")
		fmt.Fprintln(stdout, "value {arg=2}{value=0}{display=Dual Sweep (BLE + Classic)}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=1}{display=BLE Advertising (37/38/39)}{default=true}")
		fmt.Fprintln(stdout, "value {arg=2}{value=2}{display=BLE Connection Follow}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=3}{display=Classic BR/EDR Sweep}{default=false}")
		fmt.Fprintln(stdout, "arg {number=3}{call=--lock-channel}{display=Lock Single RF Channel}{type=boolflag}{default=false}")
	case device.PcapProtoZigbee:
		fmt.Fprintln(stdout, "arg {number=1}{call=--channel}{display=IEEE 802.15.4 Channel}{type=integer}{default=15}{range=11,26}{tooltip=2.4 GHz channel 11..26}")
		fmt.Fprintln(stdout, "arg {number=2}{call=--band-region}{display=Zigbee Scan Mode}{type=selector}{default=0}")
		fmt.Fprintln(stdout, "value {arg=2}{value=0}{display=Sweep All 16 Channels}{default=true}")
		fmt.Fprintln(stdout, "value {arg=2}{value=1}{display=3-Channel Cluster}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=2}{display=Lock Single Channel}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=3}{display=High-OSR Single Channel}{default=false}")
		fmt.Fprintln(stdout, "value {arg=2}{value=4}{display=Smart Popular Channels (11/15/20/25/26)}{default=false}")
		fmt.Fprintln(stdout, "arg {number=3}{call=--lock-channel}{display=Lock Single Channel}{type=boolflag}{default=false}")
	}

	fmt.Fprintln(stdout, "arg {number=4}{call=--stop-on-exit}{display=Stop Device Analyzer on Exit}{type=boolflag}{default=true}{tooltip=Restore normal radio mode if this plugin launched the analyzer}")
	return 0
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func startPcapWithRetry(ctx context.Context, dev device.PcapDevice, cfg device.PcapStartConfig, timeout time.Duration) (device.PcapStatusInfo, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for ctx.Err() == nil {
		st, err := dev.PcapStart(ctx, cfg)
		if err == nil {
			return st, nil
		}
		lastErr = err
		// Retry transient USB3 open failures (e.g. while FT601 finishes enumerating).
		if !strings.Contains(err.Error(), "open device:") || time.Now().After(deadline) {
			break
		}
		if !sleepContext(ctx, 100*time.Millisecond) {
			break
		}
	}
	if lastErr == nil {
		lastErr = ctx.Err()
	}
	return device.PcapStatusInfo{}, lastErr
}

func reconnectPcapStatus(ctx context.Context, dev device.PcapDevice, timeout time.Duration) (device.PcapStatusInfo, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for ctx.Err() == nil {
		st, err := dev.PcapStatus(ctx)
		if err == nil {
			return st, nil
		}
		lastErr = err
		if time.Now().After(deadline) {
			break
		}
		if !sleepContext(ctx, 100*time.Millisecond) {
			break
		}
	}
	if lastErr == nil {
		lastErr = ctx.Err()
	}
	return device.PcapStatusInfo{}, lastErr
}

func writeAll(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func runExtcapCapture(ctx context.Context, dev device.PcapDevice, opt extcapOptions, stdout, stderr io.Writer) int {
	proto, ok := extcapInterfaceToProtocol(opt.iface)
	if !ok {
		fmt.Fprintf(stderr, "ktos-mcp: unknown extcap interface %q\n", opt.iface)
		return 1
	}

	outPath := opt.outputPath()
	if !opt.useStdout && outPath == "" {
		fmt.Fprintln(stderr, "ktos-mcp: --fifo, --out, or --stdout is required for --capture")
		return 1
	}

	flags := device.PcapStartIncludeHeader
	if proto != device.PcapProtoAuto {
		flags |= device.PcapStartAutoLaunch
	}
	if opt.lockChannel {
		flags |= device.PcapStartLockChannel
	}

	cfg := device.PcapStartConfig{
		Protocol:   proto,
		Flags:      flags,
		Channel:    opt.channel,
		BandRegion: opt.bandRegion,
	}

	st, err := startPcapWithRetry(ctx, dev, cfg, 3*time.Second)
	if err != nil {
		fmt.Fprintf(stderr, "ktos-mcp: failed to start PCAP capture: %v\n", err)
		return 1
	}

	sessionID := st.SessionID
	stopFlags := uint32(0)
	if opt.stopOnExit {
		stopFlags = device.PcapStopAnalyzerIfAuto
	}

	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = dev.PcapStop(stopCtx, sessionID, stopFlags)
	}()

	// When PcapStart auto-launched a dedicated protocol FPGA bitstream, wait via
	// idempotent PcapStatus polling until the analyzer enters STREAMING so an
	// early PcapPull cannot time out across the FPGA swap and consume the PCAP
	// global header on an abandoned USB3 reply.
	if st.State == device.PcapStateStarting {
		waitDeadline := time.Now().Add(12 * time.Second)
		if !sleepContext(ctx, 300*time.Millisecond) {
			return 0
		}
		for ctx.Err() == nil && time.Now().Before(waitDeadline) {
			cur, serr := dev.PcapStatus(ctx)
			if serr == nil {
				if cur.SessionID != 0 {
					sessionID = cur.SessionID
				}
				if cur.State == device.PcapStateStreaming {
					break
				}
				if cur.State == device.PcapStateIdle || cur.State == device.PcapStateError {
					fmt.Fprintf(stderr, "ktos-mcp: analyzer failed to start (state=%d err=%d)\n",
						cur.State, cur.LastError)
					return 1
				}
			}
			if !sleepContext(ctx, 200*time.Millisecond) {
				return 0
			}
		}
	}

	var sink io.Writer
	var sinkCloser io.Closer
	if opt.useStdout {
		sink = stdout
	} else {
		wc, err := openCaptureSink(outPath)
		if err != nil {
			fmt.Fprintf(stderr, "ktos-mcp: %v\n", err)
			return 1
		}
		sink = wc
		sinkCloser = wc
		defer sinkCloser.Close()
	}

	buf := make([]byte, device.PcapPullMaxPayload)
	startTime := time.Now()
	var totalWritten uint64
	reconnectAttempts := 0

	for ctx.Err() == nil {
		if opt.durationSec > 0 && time.Since(startTime) >= time.Duration(opt.durationSec)*time.Second {
			break
		}
		if opt.maxBytes > 0 && totalWritten >= opt.maxBytes {
			break
		}

		n, pinfo, err := dev.PcapPull(ctx, sessionID, buf)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			// FPGA PCAP profile switch can briefly reset FT601; attempt seamless reconnect.
			reconnectAttempts++
			if reconnectAttempts > 15 {
				fmt.Fprintf(stderr, "ktos-mcp: USB3 link lost: %v\n", err)
				break
			}
			if !sleepContext(ctx, 250*time.Millisecond) {
				break
			}
			cur, rerr := reconnectPcapStatus(ctx, dev, 4*time.Second)
			if rerr == nil && cur.SessionID != 0 {
				sessionID = cur.SessionID
				reconnectAttempts = 0
			}
			continue
		}
		reconnectAttempts = 0

		if n > 0 {
			if err := writeAll(sink, buf[:n]); err != nil {
				if !isBrokenPipeErr(err) {
					fmt.Fprintf(stderr, "ktos-mcp: write error: %v\n", err)
				}
				break
			}
			totalWritten += uint64(n)
		}

		if (pinfo.Flags & device.PcapPullSessionEnded) != 0 {
			break
		}
		if n == 0 || (pinfo.Flags&device.PcapPullMoreData) == 0 {
			if !sleepContext(ctx, 4*time.Millisecond) {
				break
			}
		}
	}

	return 0
}
