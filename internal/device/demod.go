// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package device

import (
	"context"
	"fmt"
	"strings"
)

// Sentinel values matching ktos_sdk.h.
const (
	DemodFieldDBmInvalid int32  = -32768
	DemodLevelDBFSFloor  int32  = -1200
	DemodNativeRateHz    uint32 = 32000
	DemodPullMaxPayload         = 4000
)

// Demodulator mode identifiers matching enum ktos_demod_mode in ktos_sdk.h.
const (
	DemodModeNone      uint32 = 0
	DemodModeFM        uint32 = 1
	DemodModeAM        uint32 = 2
	DemodModeUSB       uint32 = 3
	DemodModeLSB       uint32 = 4
	DemodModeCW        uint32 = 5
	DemodModeIQ        uint32 = 6
	DemodModeDPMR      uint32 = 7
	DemodModeDMR       uint32 = 8
	DemodModePDT       uint32 = 9
	DemodModeNXDN48    uint32 = 10
	DemodModeNXDN96    uint32 = 11
	DemodModeP25       uint32 = 12
	DemodModeYSF       uint32 = 13
	DemodModeDSTAR     uint32 = 14
	DemodModeTETRA     uint32 = 15
	DemodModeDTMB      uint32 = 18
	DemodModeDRM       uint32 = 19
	DemodModeWEFAX     uint32 = 20
	DemodModeFieldTone uint32 = 255
)

// Audio format identifiers matching enum ktos_demod_format in ktos_sdk.h.
const (
	DemodFmtNone  uint32 = 0
	DemodFmtPCM16 uint32 = 1
)

// Streaming session states matching enum ktos_demod_state in ktos_sdk.h.
const (
	DemodStateIdle      uint32 = 0
	DemodStateWaitingRX uint32 = 1
	DemodStateStreaming uint32 = 2
	DemodStateError     uint32 = 3
)

// Start flags matching enum ktos_demod_start_flags in ktos_sdk.h.
const (
	DemodStartGateSquelch uint32 = 1 << 0
)

// Status flags matching enum ktos_demod_status_flags in ktos_sdk.h.
const (
	DemodStatStreaming    uint32 = 1 << 0
	DemodStatRXRunning    uint32 = 1 << 1
	DemodStatSquelchOpen  uint32 = 1 << 2
	DemodStatStereoActive uint32 = 1 << 3
	DemodStatStereoLocked uint32 = 1 << 4
	DemodStatMuted        uint32 = 1 << 5
	DemodStatOverflowSeen uint32 = 1 << 6
	DemodStatGateSquelch  uint32 = 1 << 7
)

// Pull flags matching enum ktos_demod_pull_flags in ktos_sdk.h.
const (
	DemodPullStreaming     uint32 = 1 << 0
	DemodPullMoreData      uint32 = 1 << 1
	DemodPullSessionEnded  uint32 = 1 << 2
	DemodPullSquelchOpen   uint32 = 1 << 3
	DemodPullStereoActive  uint32 = 1 << 4
	DemodPullStereoLocked  uint32 = 1 << 5
	DemodPullDiscontinuity uint32 = 1 << 6
	DemodPullMuted         uint32 = 1 << 7
)

// DemodStartConfig matches ktos_demod_start_config in ktos_sdk.h (16 bytes).
type DemodStartConfig struct {
	Format       uint32
	Channels     uint32
	SampleRateHz uint32
	Flags        uint32
}

// DemodStatusInfo matches ktos_demod_status_info in ktos_sdk.h (88 bytes).
type DemodStatusInfo struct {
	DemodMode      uint32
	Format         uint32
	State          uint32
	Channels       uint32
	NativeChannels uint32
	SessionID      uint32
	SampleRateHz   uint32
	BandwidthHz    uint32
	Flags          uint32
	StereoBlendPct uint32
	FieldDBmX10    int32
	RMSDBFSX10     int32
	PeakDBFSX10    int32
	LastError      int32
	TunedFreqHz    uint64
	FramesPushed   uint64
	FramesDropped  uint64
	QueuedBytes    uint32
	Reserved       uint32
}

// DemodPullInfo matches ktos_demod_pull_info in ktos_sdk.h (56 bytes).
type DemodPullInfo struct {
	DemodMode        uint32
	Format           uint32
	State            uint32
	Channels         uint32
	SessionID        uint32
	Flags            uint32
	SampleRateHz     uint32
	BandwidthHz      uint32
	StereoBlendPct   uint32
	FieldDBmX10      int32
	TunedFreqHz      uint64
	FramesDropped    uint32
	QueuedBytesAfter uint32
}

// DemodDevice exposes the KTOS Host SDK built-in demodulator streaming API.
type DemodDevice interface {
	DemodStatus(ctx context.Context) (DemodStatusInfo, error)
	DemodStart(ctx context.Context, cfg DemodStartConfig) (DemodStatusInfo, error)
	DemodStop(ctx context.Context, sessionID uint32) (DemodStatusInfo, error)
	DemodPull(ctx context.Context, sessionID uint32, buf []byte) (int, DemodPullInfo, error)
	Close()
}

// DemodModeName returns the canonical name for a KTOS demodulator mode ID.
func DemodModeName(mode uint32) string {
	switch mode {
	case DemodModeNone:
		return "none"
	case DemodModeFM:
		return "FM"
	case DemodModeAM:
		return "AM"
	case DemodModeUSB:
		return "USB"
	case DemodModeLSB:
		return "LSB"
	case DemodModeCW:
		return "CW"
	case DemodModeIQ:
		return "IQ"
	case DemodModeDPMR:
		return "dPMR"
	case DemodModeDMR:
		return "DMR"
	case DemodModePDT:
		return "PDT"
	case DemodModeNXDN48:
		return "NXDN48"
	case DemodModeNXDN96:
		return "NXDN96"
	case DemodModeP25:
		return "P25"
	case DemodModeYSF:
		return "YSF"
	case DemodModeDSTAR:
		return "D-STAR"
	case DemodModeTETRA:
		return "TETRA"
	case DemodModeDTMB:
		return "DTMB"
	case DemodModeDRM:
		return "DRM"
	case DemodModeWEFAX:
		return "WEFAX"
	case DemodModeFieldTone:
		return "FIELD_TONE"
	default:
		return fmt.Sprintf("mode_%d", mode)
	}
}

// DemodStateName returns the human-readable state name for a demod stream state.
func DemodStateName(state uint32) string {
	switch state {
	case DemodStateIdle:
		return "idle"
	case DemodStateWaitingRX:
		return "waiting_rx"
	case DemodStateStreaming:
		return "streaming"
	case DemodStateError:
		return "error"
	default:
		return "unknown"
	}
}

// ParseDemodChannels parses "auto", "mono", "stereo" (or empty -> auto).
func ParseDemodChannels(s string) (uint32, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto", "0":
		return 0, nil
	case "mono", "1":
		return 1, nil
	case "stereo", "2":
		return 2, nil
	default:
		return 0, fmt.Errorf("invalid channels %q: expected auto, mono, or stereo", s)
	}
}

// ValidateDemodSampleRate verifies supported demodulator PCM rates (0 -> 32000).
func ValidateDemodSampleRate(rate uint32) (uint32, error) {
	if rate == 0 {
		return DemodNativeRateHz, nil
	}
	if rate != 8000 && rate != 16000 && rate != 32000 {
		return 0, fmt.Errorf("invalid sample_rate_hz %d: expected 8000, 16000, or 32000", rate)
	}
	return rate, nil
}

// DemodStatus queries active receiver demodulator telemetry and stream counters.
func (d *LockedDevice) DemodStatus(ctx context.Context) (DemodStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return DemodStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return DemodStatusInfo{}, err
	}

	st, err := d.native.demodStatus()
	if err != nil {
		d.native.close()
		d.native = nil
		return DemodStatusInfo{}, err
	}
	return st, nil
}

// DemodStart starts built-in demodulator PCM streaming over USB3.
func (d *LockedDevice) DemodStart(ctx context.Context, cfg DemodStartConfig) (DemodStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return DemodStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return DemodStatusInfo{}, err
	}

	st, err := d.native.demodStart(cfg)
	if err != nil {
		d.native.close()
		d.native = nil
		return DemodStatusInfo{}, err
	}
	return st, nil
}

// DemodStop stops built-in demodulator PCM streaming.
func (d *LockedDevice) DemodStop(ctx context.Context, sessionID uint32) (DemodStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return DemodStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return DemodStatusInfo{}, err
	}

	st, err := d.native.demodStop(sessionID)
	if err != nil {
		d.native.close()
		d.native = nil
		return DemodStatusInfo{}, err
	}
	return st, nil
}

// DemodPull pulls the next frame-aligned chunk of signed 16-bit LE PCM bytes into buf.
func (d *LockedDevice) DemodPull(ctx context.Context, sessionID uint32, buf []byte) (int, DemodPullInfo, error) {
	if err := ctx.Err(); err != nil {
		return 0, DemodPullInfo{}, err
	}
	if len(buf) == 0 {
		return 0, DemodPullInfo{}, fmt.Errorf("demod pull buffer must be non-empty")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return 0, DemodPullInfo{}, err
	}

	n, info, err := d.native.demodPull(sessionID, buf)
	if err != nil {
		d.native.close()
		d.native = nil
		return 0, DemodPullInfo{}, err
	}
	return n, info, nil
}
