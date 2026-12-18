// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mfweb/ktos-mcp/internal/device"
)

type fakeDemodDevice struct {
	fakeDevice
	active      bool
	sessionID   uint32
	channels    uint32
	rateHz      uint32
	toneHz      float64
	phase       uint64
	stopCalled  bool
	gateSquelch bool
}

func (d *fakeDemodDevice) DemodStatus(_ context.Context) (device.DemodStatusInfo, error) {
	ch := d.channels
	if ch == 0 {
		ch = 2
	}
	rate := d.rateHz
	if rate == 0 {
		rate = 32000
	}
	flags := device.DemodStatRXRunning | device.DemodStatSquelchOpen |
		device.DemodStatStereoActive | device.DemodStatStereoLocked
	state := device.DemodStateIdle
	if d.active {
		flags |= device.DemodStatStreaming
		state = device.DemodStateStreaming
	}
	return device.DemodStatusInfo{
		DemodMode:      device.DemodModeFM,
		Format:         device.DemodFmtPCM16,
		State:          state,
		Channels:       ch,
		NativeChannels: 2,
		SessionID:      d.sessionID,
		SampleRateHz:   rate,
		BandwidthHz:    150000,
		Flags:          flags,
		StereoBlendPct: 100,
		FieldDBmX10:    -495,
		RMSDBFSX10:     -90,
		PeakDBFSX10:    -60,
		TunedFreqHz:    99100000,
	}, nil
}

func (d *fakeDemodDevice) DemodStart(_ context.Context, cfg device.DemodStartConfig) (device.DemodStatusInfo, error) {
	d.active = true
	d.stopCalled = false
	d.sessionID++
	d.channels = cfg.Channels
	if d.channels == 0 {
		d.channels = 2
	}
	d.rateHz = cfg.SampleRateHz
	if d.rateHz == 0 {
		d.rateHz = 32000
	}
	d.gateSquelch = cfg.Flags&device.DemodStartGateSquelch != 0
	d.phase = 0
	return d.DemodStatus(context.Background())
}

func (d *fakeDemodDevice) DemodStop(_ context.Context, _ uint32) (device.DemodStatusInfo, error) {
	d.active = false
	d.stopCalled = true
	return d.DemodStatus(context.Background())
}

func (d *fakeDemodDevice) DemodPull(_ context.Context, sessionID uint32, buf []byte) (int, device.DemodPullInfo, error) {
	if !d.active || (sessionID != 0 && sessionID != d.sessionID) {
		return 0, device.DemodPullInfo{
			Flags: device.DemodPullSessionEnded,
		}, nil
	}
	fb := int(d.channels) * 2
	frames := len(buf) / fb
	if frames > 500 {
		frames = 500
	}
	tone := d.toneHz
	if tone == 0 {
		tone = 1000.0
	}
	pos := 0
	for i := 0; i < frames; i++ {
		t := float64(d.phase) / float64(d.rateHz)
		lv := int16(math.Round(16384.0 * math.Sin(2.0*math.Pi*tone*t)))
		rv := int16(math.Round(8192.0 * math.Cos(2.0*math.Pi*tone*t)))
		d.phase++
		binary.LittleEndian.PutUint16(buf[pos:], uint16(lv))
		pos += 2
		if d.channels == 2 {
			binary.LittleEndian.PutUint16(buf[pos:], uint16(rv))
			pos += 2
		}
	}
	return pos, device.DemodPullInfo{
		DemodMode:      device.DemodModeFM,
		Format:         device.DemodFmtPCM16,
		State:          device.DemodStateStreaming,
		Channels:       d.channels,
		SessionID:      d.sessionID,
		Flags:          device.DemodPullStreaming | device.DemodPullMoreData | device.DemodPullSquelchOpen | device.DemodPullStereoActive | device.DemodPullStereoLocked,
		SampleRateHz:   d.rateHz,
		BandwidthHz:    150000,
		StereoBlendPct: 100,
		FieldDBmX10:    -495,
		TunedFreqHz:    99100000,
	}, nil
}

func TestDemodMCPTools(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dev := &fakeDemodDevice{toneHz: 1000.0}
	cs, cleanup := connectTestClient(t, ctx, dev)
	defer cleanup()

	// 1. demod_status returns live telemetry.
	r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "demod_status"})
	if err != nil || r.IsError {
		t.Fatalf("demod_status failed: err=%v res=%+v", err, r)
	}
	var st demodStatusPayload
	if err := json.Unmarshal([]byte(r.Content[0].(*mcp.TextContent).Text), &st); err != nil {
		t.Fatal(err)
	}
	if !st.OK || st.DemodModeName != "FM" || st.TunedFreqHz != 99100000 || st.FieldDBm == nil || *st.FieldDBm != -49.5 {
		t.Fatalf("unexpected demod_status payload: %+v", st)
	}

	// 2. demod_capture saves valid WAV, computes 1000 Hz tone + AudioContent + Base64, and stops session.
	wavPath := filepath.Join(t.TempDir(), "fm_capture.wav")
	r, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "demod_capture",
		Arguments: DemodCaptureArgs{
			DurationMs:    250,
			SampleRateHz:  16000,
			Channels:      "stereo",
			GateSquelch:   true,
			LocalPath:     wavPath,
			IncludeBase64: true,
			IncludeAudio:  true,
		},
	})
	if err != nil || r.IsError {
		t.Fatalf("demod_capture failed: err=%v res=%+v", err, r)
	}
	if !dev.stopCalled {
		t.Fatal("expected DemodStop to be called on capture exit")
	}
	if len(r.Content) != 2 {
		t.Fatalf("expected text + audio content, got %d blocks", len(r.Content))
	}
	audioBlock, ok := r.Content[1].(*mcp.AudioContent)
	if !ok || audioBlock.MIMEType != "audio/wav" || len(audioBlock.Data) < 44 {
		t.Fatalf("unexpected audio content: %T len=%d", r.Content[1], len(audioBlock.Data))
	}

	var cap demodCapturePayload
	if err := json.Unmarshal([]byte(r.Content[0].(*mcp.TextContent).Text), &cap); err != nil {
		t.Fatal(err)
	}
	if !cap.OK || cap.SampleRateHz != 16000 || cap.Channels != 2 || cap.FramesCaptured != 4000 {
		t.Fatalf("unexpected capture metadata: %+v", cap)
	}
	if math.Abs(cap.Metrics.DominantFreqHz-1000.0) > 10.0 {
		t.Fatalf("dominant_freq_hz = %.1f, want ~1000.0", cap.Metrics.DominantFreqHz)
	}
	if cap.Metrics.DominantToneSNRDB < 20.0 {
		t.Fatalf("dominant_tone_snr_db = %.1f, want >20 dB", cap.Metrics.DominantToneSNRDB)
	}

	diskWAV, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(diskWAV[0:4]) != "RIFF" || string(diskWAV[8:12]) != "WAVE" || len(diskWAV) != 44+4000*4 {
		t.Fatalf("invalid saved WAV header/size: len=%d", len(diskWAV))
	}
	decodedB64, err := base64.StdEncoding.DecodeString(cap.WAVBase64)
	if err != nil || len(decodedB64) != len(diskWAV) {
		t.Fatalf("base64 mismatch: err=%v len=%d vs %d", err, len(decodedB64), len(diskWAV))
	}

	// 3. Refuses to overwrite an existing local_path.
	r, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "demod_capture",
		Arguments: DemodCaptureArgs{
			DurationMs: 100,
			LocalPath:  wavPath,
		},
	})
	if err != nil || !r.IsError {
		t.Fatalf("expected overwrite rejection, got err=%v isError=%v", err, r.IsError)
	}

	// 4. Rejects invalid duration_ms and sample_rate_hz.
	r, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "demod_capture",
		Arguments: DemodCaptureArgs{DurationMs: 50},
	})
	if err != nil || !r.IsError {
		t.Fatalf("expected duration error")
	}
	r, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "demod_capture",
		Arguments: DemodCaptureArgs{DurationMs: 200, SampleRateHz: 48000},
	})
	if err != nil || !r.IsError {
		t.Fatalf("expected sample_rate error")
	}
}

type blockingDemodDevice struct {
	mu sync.Mutex
	fakeDemodDevice
	starts      int
	pullHit     atomic.Bool
	pullEntered chan struct{}
	releasePull chan struct{}
}

func (d *blockingDemodDevice) DemodStatus(ctx context.Context) (device.DemodStatusInfo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.fakeDemodDevice.DemodStatus(ctx)
}

func (d *blockingDemodDevice) DemodStart(ctx context.Context, cfg device.DemodStartConfig) (device.DemodStatusInfo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.starts++
	return d.fakeDemodDevice.DemodStart(ctx, cfg)
}

func (d *blockingDemodDevice) DemodStop(ctx context.Context, sessionID uint32) (device.DemodStatusInfo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.fakeDemodDevice.DemodStop(ctx, sessionID)
}

func (d *blockingDemodDevice) DemodPull(ctx context.Context, sessionID uint32, buf []byte) (int, device.DemodPullInfo, error) {
	if d.pullHit.CompareAndSwap(false, true) {
		close(d.pullEntered)
		<-d.releasePull
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.fakeDemodDevice.DemodPull(ctx, sessionID, buf)
}

func TestDemodCaptureRejectsConcurrentSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dev := &blockingDemodDevice{
		fakeDemodDevice: fakeDemodDevice{toneHz: 1000.0},
		pullEntered:     make(chan struct{}),
		releasePull:     make(chan struct{}),
	}
	cs, cleanup := connectTestClient(t, ctx, dev)
	defer cleanup()

	type callOutcome struct {
		res *mcp.CallToolResult
		err error
	}
	firstDone := make(chan callOutcome, 1)
	go func() {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name:      "demod_capture",
			Arguments: DemodCaptureArgs{DurationMs: 100, SampleRateHz: 16000, Channels: "mono"},
		})
		firstDone <- callOutcome{res: res, err: err}
	}()

	select {
	case <-dev.pullEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("first demod_capture did not reach DemodPull")
	}

	// Second concurrent demod_capture must fail fast without calling DemodStart.
	secondRes, secondErr := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "demod_capture",
		Arguments: DemodCaptureArgs{DurationMs: 100, SampleRateHz: 16000, Channels: "mono"},
	})
	close(dev.releasePull)

	first := <-firstDone
	if secondErr != nil || !secondRes.IsError {
		t.Fatalf("expected concurrent demod_capture to be rejected as busy, got err=%v res=%+v", secondErr, secondRes)
	}
	if first.err != nil || first.res.IsError {
		t.Fatalf("first demod_capture should succeed cleanly, got err=%v res=%+v", first.err, first.res)
	}

	dev.mu.Lock()
	starts := dev.starts
	stopped := dev.stopCalled
	dev.mu.Unlock()
	if starts != 1 || !stopped {
		t.Fatalf("expected exactly 1 DemodStart and clean DemodStop, got starts=%d stopped=%v", starts, stopped)
	}
}
