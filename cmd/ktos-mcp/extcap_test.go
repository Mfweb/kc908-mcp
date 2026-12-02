// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mfweb/ktos-mcp/internal/device"
)

type fakePcapDevice struct {
	status    device.PcapStatusInfo
	startCfg  device.PcapStartConfig
	stopCount int
	stopFlags uint32
	chunks    [][]byte
	pullIndex int
	pullErrAt int
}

func (f *fakePcapDevice) PcapStatus(context.Context) (device.PcapStatusInfo, error) {
	return f.status, nil
}

func (f *fakePcapDevice) PcapStart(_ context.Context, cfg device.PcapStartConfig) (device.PcapStatusInfo, error) {
	f.startCfg = cfg
	f.status.Protocol = cfg.Protocol
	if f.status.SessionID == 0 {
		f.status.SessionID = 42
	}
	f.status.State = device.PcapStateStreaming
	return f.status, nil
}

func (f *fakePcapDevice) PcapStop(_ context.Context, _ uint32, stopFlags uint32) (device.PcapStatusInfo, error) {
	f.stopCount++
	f.stopFlags = stopFlags
	f.status.State = device.PcapStateIdle
	return f.status, nil
}

func (f *fakePcapDevice) PcapSetChannel(_ context.Context, ch, _, _ uint32) (device.PcapStatusInfo, error) {
	f.status.CurrentChannel = ch
	return f.status, nil
}

func (f *fakePcapDevice) PcapPull(_ context.Context, _ uint32, buf []byte) (int, device.PcapPullInfo, error) {
	if f.pullErrAt > 0 && f.pullIndex == f.pullErrAt {
		f.pullErrAt = 0
		return 0, device.PcapPullInfo{}, errors.New("transient USB3 reset")
	}
	if f.pullIndex >= len(f.chunks) {
		return 0, device.PcapPullInfo{
			Protocol:  f.status.Protocol,
			SessionID: f.status.SessionID,
			Flags:     device.PcapPullSessionEnded,
		}, nil
	}
	chunk := f.chunks[f.pullIndex]
	f.pullIndex++
	n := copy(buf, chunk)
	flags := device.PcapPullStreaming
	if f.pullIndex < len(f.chunks) {
		flags |= device.PcapPullMoreData
	} else {
		flags |= device.PcapPullSessionEnded
	}
	return n, device.PcapPullInfo{
		Protocol:  f.status.Protocol,
		SessionID: f.status.SessionID,
		Flags:     flags,
	}, nil
}

func (f *fakePcapDevice) Close() {}

func TestExtcapDiscovery(t *testing.T) {
	var out, errBuf bytes.Buffer
	rc := runExtcap(context.Background(), nil, extcapOptions{interfaces: true}, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("interfaces rc=%d stderr=%s", rc, errBuf.String())
	}
	for _, want := range []string{"kc908-auto", "kc908-wifi", "kc908-bt", "kc908-zigbee", "kc908-lora"} {
		if !strings.Contains(out.String(), "value="+want) {
			t.Fatalf("missing interface %q in:\n%s", want, out.String())
		}
	}

	dltCases := map[string]string{
		"kc908-wifi":   "number=127",
		"kc908-lora":   "number=270",
		"kc908-bt":     "number=256",
		"kc908-zigbee": "number=283",
	}
	for iface, want := range dltCases {
		out.Reset()
		errBuf.Reset()
		rc = runExtcap(context.Background(), nil, extcapOptions{dlts: true, iface: iface}, &out, &errBuf)
		if rc != 0 || !strings.Contains(out.String(), want) {
			t.Fatalf("dlts(%s) rc=%d out=%q err=%q", iface, rc, out.String(), errBuf.String())
		}

		out.Reset()
		errBuf.Reset()
		rc = runExtcap(context.Background(), nil, extcapOptions{config: true, iface: iface}, &out, &errBuf)
		if rc != 0 || !strings.Contains(out.String(), "--channel") || !strings.Contains(out.String(), "--stop-on-exit") {
			t.Fatalf("config(%s) rc=%d out=%q err=%q", iface, rc, out.String(), errBuf.String())
		}
	}

	// kc908-auto probes the live device when connected.
	fake := &fakePcapDevice{status: device.PcapStatusInfo{
		Protocol: device.PcapProtoZigbee,
		Linktype: device.PcapDLTIEEE802154TAP,
	}}
	out.Reset()
	errBuf.Reset()
	rc = runExtcap(context.Background(), fake, extcapOptions{dlts: true, iface: "kc908-auto"}, &out, &errBuf)
	if rc != 0 || !strings.Contains(out.String(), "number=283") {
		t.Fatalf("dlts(kc908-auto) rc=%d out=%q err=%q", rc, out.String(), errBuf.String())
	}
}

func TestExtcapCaptureMockAndReconnect(t *testing.T) {
	pcapHdr := make([]byte, 24)
	binary.LittleEndian.PutUint32(pcapHdr[0:4], 0xa1b2c3d4)
	binary.LittleEndian.PutUint16(pcapHdr[4:6], 2)
	binary.LittleEndian.PutUint16(pcapHdr[6:8], 4)
	binary.LittleEndian.PutUint32(pcapHdr[16:20], 65535)
	binary.LittleEndian.PutUint32(pcapHdr[20:24], device.PcapDLTIEEE80211Radiotap)

	pkt := []byte{0x01, 0x02, 0x03, 0x04, 0xaa, 0xbb}
	fake := &fakePcapDevice{
		chunks:    [][]byte{pcapHdr, pkt},
		pullErrAt: 1, // Simulate FT601 reset right after header
	}

	outFile := filepath.Join(t.TempDir(), "wifi.pcap")
	var out, errBuf bytes.Buffer
	rc := runExtcap(context.Background(), fake, extcapOptions{
		capture:     true,
		iface:       "kc908-wifi",
		outFile:     outFile,
		channel:     6,
		lockChannel: true,
		stopOnExit:  true,
	}, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("capture rc=%d stderr=%s", rc, errBuf.String())
	}
	if fake.startCfg.Protocol != device.PcapProtoWiFi || fake.startCfg.Channel != 6 {
		t.Fatalf("unexpected start config: %+v", fake.startCfg)
	}
	if (fake.startCfg.Flags & (device.PcapStartIncludeHeader | device.PcapStartAutoLaunch | device.PcapStartLockChannel)) == 0 {
		t.Fatalf("unexpected start flags: %#x", fake.startCfg.Flags)
	}
	if fake.stopCount != 1 || fake.stopFlags != device.PcapStopAnalyzerIfAuto {
		t.Fatalf("expected clean PcapStop, got count=%d flags=%#x", fake.stopCount, fake.stopFlags)
	}

	got, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read output pcap: %v", err)
	}
	want := append(append([]byte{}, pcapHdr...), pkt...)
	if !bytes.Equal(got, want) {
		t.Fatalf("captured bytes mismatch: got %d bytes, want %d bytes", len(got), len(want))
	}
}

func TestExtcapLiveNativeSDK(t *testing.T) {
	sdkPath := os.Getenv("KTOS_TEST_SDK")
	if sdkPath == "" {
		t.Skip("set KTOS_TEST_SDK to built tests/libkcsdr.so to run native extcap capture tests")
	}

	t.Setenv("KTOS_TEST_MODE", "2")
	t.Setenv("KTOS_TEST_FAILURE", "")

	cases := []struct {
		iface string
		ch    uint32
		magic []byte
		dlt   uint32
	}{
		{"kc908-wifi", 6, []byte{0xd4, 0xc3, 0xb2, 0xa1}, device.PcapDLTIEEE80211Radiotap},
		{"kc908-lora", 2, []byte{0xd4, 0xc3, 0xb2, 0xa1}, device.PcapDLTLoRaTap},
		{"kc908-bt", 37, []byte{0x0a, 0x0d, 0x0d, 0x0a}, 0},
		{"kc908-zigbee", 15, []byte{0x0a, 0x0d, 0x0d, 0x0a}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.iface, func(t *testing.T) {
			dev := device.NewLocked(sdkPath, 0)
			defer dev.Close()

			outFile := filepath.Join(t.TempDir(), tc.iface+".cap")
			var stdout, stderr bytes.Buffer
			rc := runExtcap(context.Background(), dev, extcapOptions{
				capture:     true,
				iface:       tc.iface,
				outFile:     outFile,
				channel:     tc.ch,
				lockChannel: true,
				stopOnExit:  true,
				maxBytes:    40,
			}, &stdout, &stderr)
			if rc != 0 {
				t.Fatalf("extcap capture(%s) rc=%d stderr=%s", tc.iface, rc, stderr.String())
			}

			raw, err := os.ReadFile(outFile)
			if err != nil {
				t.Fatalf("read %s: %v", outFile, err)
			}
			if len(raw) < 40 || !bytes.Equal(raw[:4], tc.magic) {
				t.Fatalf("%s invalid capture header: len=%d prefix=%x", tc.iface, len(raw), raw[:min(8, len(raw))])
			}
			if tc.dlt != 0 {
				gotDLT := binary.LittleEndian.Uint32(raw[20:24])
				if gotDLT != tc.dlt {
					t.Fatalf("%s DLT = %d, want %d", tc.iface, gotDLT, tc.dlt)
				}
			}
		})
	}
}
