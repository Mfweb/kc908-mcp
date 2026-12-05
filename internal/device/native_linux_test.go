// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

//go:build linux && cgo

package device

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxMissingSDK(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nonexistent-libkcsdr.so")
	dev := NewLocked(missing, 0)
	defer dev.Close()

	_, err := dev.Call(context.Background(), "capabilities")
	if err == nil || !strings.Contains(err.Error(), "load KTOS SDK") {
		t.Fatalf("expected SDK load error, got: %v", err)
	}
}

func TestLinuxNativeSDK(t *testing.T) {
	sdkPath := os.Getenv("KTOS_TEST_SDK")
	if sdkPath == "" {
		t.Skip("set KTOS_TEST_SDK to built tests/libkcsdr.so to run Linux native SDK integration tests")
	}

	t.Setenv("KTOS_TEST_MODE", "2")
	t.Setenv("KTOS_TEST_FAILURE", "")
	t.Setenv("KTOS_TEST_IMAGE", "")

	dev := NewLocked(sdkPath, 0)
	defer dev.Close()

	ctx := context.Background()

	// Basic capability call and large fragmented JSON RPC (16 KiB).
	raw, err := dev.Call(ctx, "capabilities")
	if err != nil || !strings.Contains(string(raw), `"ok":true`) {
		t.Fatalf("capabilities failed: raw=%s err=%v", raw, err)
	}

	fft, err := dev.Call(ctx, "fft")
	if err != nil || len(fft) != 16000 {
		t.Fatalf("fragmented fft failed: len=%d err=%v", len(fft), err)
	}

	// VSA, GPS, and DRM telemetry paths plus device ok=false error mapping.
	vsa, err := dev.Call(ctx, "vsa")
	if err != nil || !strings.Contains(string(vsa), `"16QAM"`) {
		t.Fatalf("vsa failed: raw=%s err=%v", vsa, err)
	}
	drm, err := dev.Call(ctx, "drm")
	if err != nil || !strings.Contains(string(drm), `"DRM Live"`) {
		t.Fatalf("drm failed: raw=%s err=%v", drm, err)
	}
	if _, err := dev.Call(ctx, "action gps_sync_location"); err == nil || !strings.Contains(err.Error(), "device error -11") {
		t.Fatalf("expected device error -11, got: %v", err)
	}

	// Binary KIMG request path (echo mode).
	payload := make([]byte, 256)
	for i := range payload {
		payload[i] = byte(i)
	}
	resp, err := dev.ImageCall(ctx, payload)
	if err != nil || !bytes.Equal(resp, payload) {
		t.Fatalf("ImageCall echo mismatch: len=%d err=%v", len(resp), err)
	}

	// Transport failure must release handle and transparently reopen on next call.
	t.Setenv("KTOS_TEST_FAILURE", "5")
	if _, err := dev.Call(ctx, "capabilities"); err == nil {
		t.Fatal("expected injected control write failure")
	}
	t.Setenv("KTOS_TEST_FAILURE", "")
	if raw, err := dev.Call(ctx, "capabilities"); err != nil || !strings.Contains(string(raw), `"ok":true`) {
		t.Fatalf("recovery after failure failed: raw=%s err=%v", raw, err)
	}

	// Real-time protocol analyzer PCAP/PCAPNG streaming across all 4 protocols.
	cases := []struct {
		name    string
		proto   uint32
		ch      uint32
		fmtWant uint32
		dltWant uint32
		magic   []byte
	}{
		{"wifi", PcapProtoWiFi, 6, PcapFmtPCAP, PcapDLTIEEE80211Radiotap, []byte{0xd4, 0xc3, 0xb2, 0xa1}},
		{"lora", PcapProtoLoRa, 2, PcapFmtPCAP, PcapDLTLoRaTap, []byte{0xd4, 0xc3, 0xb2, 0xa1}},
		{"bt", PcapProtoBT, 37, PcapFmtPCAPNG, PcapDLTBluetoothLEPHDR, []byte{0x0a, 0x0d, 0x0d, 0x0a}},
		{"zigbee", PcapProtoZigbee, 15, PcapFmtPCAPNG, PcapDLTIEEE802154TAP, []byte{0x0a, 0x0d, 0x0d, 0x0a}},
	}

	buf := make([]byte, PcapPullMaxPayload)
	for _, tc := range cases {
		t.Run("pcap_"+tc.name, func(t *testing.T) {
			st, err := dev.PcapStart(ctx, PcapStartConfig{
				Protocol: tc.proto,
				Flags:    PcapStartIncludeHeader | PcapStartAutoLaunch | PcapStartLockChannel,
				Channel:  tc.ch,
			})
			if err != nil {
				t.Fatalf("PcapStart(%s) failed: %v", tc.name, err)
			}
			if st.Protocol != tc.proto || st.Format != tc.fmtWant || st.Linktype != tc.dltWant || st.SessionID == 0 {
				t.Fatalf("PcapStart(%s) unexpected status: %+v", tc.name, st)
			}

			stCh, err := dev.PcapSetChannel(ctx, tc.ch+1, 0, 1)
			if err != nil || stCh.CurrentChannel != tc.ch+1 {
				t.Fatalf("PcapSetChannel(%s) failed: st=%+v err=%v", tc.name, stCh, err)
			}

			cur, err := dev.PcapStatus(ctx)
			if err != nil || cur.SessionID != st.SessionID || cur.State != PcapStateStreaming {
				t.Fatalf("PcapStatus(%s) failed: st=%+v err=%v", tc.name, cur, err)
			}

			n, info, err := dev.PcapPull(ctx, st.SessionID, buf)
			if err != nil || n < 24 || !bytes.Equal(buf[:4], tc.magic) {
				t.Fatalf("PcapPull(%s) failed: n=%d info=%+v err=%v", tc.name, n, info, err)
			}
			if info.Protocol != tc.proto || info.Format != tc.fmtWant {
				t.Fatalf("PcapPull(%s) unexpected info: %+v", tc.name, info)
			}

			stopped, err := dev.PcapStop(ctx, st.SessionID, PcapStopAnalyzerIfAuto)
			if err != nil || stopped.State != PcapStateIdle {
				t.Fatalf("PcapStop(%s) failed: st=%+v err=%v", tc.name, stopped, err)
			}
		})
	}

	// Built-in receiver demodulator PCM & telemetry streaming (KTOS_DEMOD).
	t.Run("demod_fm_stereo", func(t *testing.T) {
		st, err := dev.DemodStatus(ctx)
		if err != nil || st.DemodMode != DemodModeFM || st.TunedFreqHz != 99100000 || st.FieldDBmX10 != -520 {
			t.Fatalf("DemodStatus failed: st=%+v err=%v", st, err)
		}
		started, err := dev.DemodStart(ctx, DemodStartConfig{
			Format:       DemodFmtPCM16,
			Channels:     2,
			SampleRateHz: 16000,
			Flags:        DemodStartGateSquelch,
		})
		if err != nil || started.State != DemodStateStreaming || started.SessionID == 0 || started.SampleRateHz != 16000 {
			t.Fatalf("DemodStart failed: st=%+v err=%v", started, err)
		}
		dbuf := make([]byte, DemodPullMaxPayload)
		n, info, err := dev.DemodPull(ctx, started.SessionID, dbuf)
		if err != nil || n != 4000 || info.Channels != 2 || info.SampleRateHz != 16000 || info.DemodMode != DemodModeFM {
			t.Fatalf("DemodPull failed: n=%d info=%+v err=%v", n, info, err)
		}
		stopped, err := dev.DemodStop(ctx, started.SessionID)
		if err != nil || stopped.State != DemodStateIdle {
			t.Fatalf("DemodStop failed: st=%+v err=%v", stopped, err)
		}
	})
}
