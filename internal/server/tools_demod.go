// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mfweb/ktos-mcp/internal/device"
	"github.com/mfweb/ktos-mcp/internal/transfer"
)

const (
	demodDefaultDurationMs = 1000
	demodMinDurationMs     = 100
	demodMaxDurationMs     = 30000
	demodMaxInlineWAVBytes = 2 * 1024 * 1024
)

type DemodCaptureArgs struct {
	DurationMs    uint32 `json:"duration_ms,omitempty" jsonschema:"Capture duration in milliseconds (100..30000, default 1000)"`
	SampleRateHz  uint32 `json:"sample_rate_hz,omitempty" jsonschema:"Output PCM sample rate in Hz: 32000 (default), 16000, or 8000"`
	Channels      string `json:"channels,omitempty" jsonschema:"Output channels: auto (default), mono, or stereo"`
	GateSquelch   bool   `json:"gate_squelch,omitempty" jsonschema:"Zero PCM audio while receiver squelch is closed"`
	LocalPath     string `json:"local_path,omitempty" jsonschema:"Optional new .wav output file path on the MCP host; existing files are never overwritten"`
	IncludeBase64 bool   `json:"include_base64,omitempty" jsonschema:"Include exact WAV bytes as base64 in JSON (requires WAV <= 2 MiB)"`
	IncludeAudio  bool   `json:"include_audio,omitempty" jsonschema:"Attach playable audio/wav MCP AudioContent block (requires WAV <= 2 MiB)"`
}

type demodStatusPayload struct {
	OK             bool     `json:"ok"`
	State          uint32   `json:"state"`
	StateName      string   `json:"state_name"`
	DemodMode      uint32   `json:"demod_mode"`
	DemodModeName  string   `json:"demod_mode_name"`
	Format         uint32   `json:"format"`
	TunedFreqHz    uint64   `json:"tuned_freq_hz"`
	BandwidthHz    uint32   `json:"bandwidth_hz"`
	SampleRateHz   uint32   `json:"sample_rate_hz"`
	Channels       uint32   `json:"channels"`
	NativeChannels uint32   `json:"native_channels"`
	FieldDBm       *float64 `json:"field_dbm"`
	RMSDBFS        float64  `json:"rms_dbfs"`
	PeakDBFS       float64  `json:"peak_dbfs"`
	StereoBlendPct uint32   `json:"stereo_blend_pct"`
	Streaming      bool     `json:"streaming"`
	RXRunning      bool     `json:"rx_running"`
	SquelchOpen    bool     `json:"squelch_open"`
	StereoActive   bool     `json:"stereo_active"`
	StereoLocked   bool     `json:"stereo_locked"`
	Muted          bool     `json:"muted"`
	GateSquelch    bool     `json:"gate_squelch"`
	OverflowSeen   bool     `json:"overflow_seen"`
	SessionID      uint32   `json:"session_id"`
	FramesPushed   uint64   `json:"frames_pushed"`
	FramesDropped  uint64   `json:"frames_dropped"`
	QueuedBytes    uint32   `json:"queued_bytes"`
	LastError      int32    `json:"last_error"`
}

type demodCaptureMetrics struct {
	RMSDBFS           float64  `json:"rms_dbfs"`
	PeakDBFS          float64  `json:"peak_dbfs"`
	DCOffset          float64  `json:"dc_offset"`
	ClippingSamples   int      `json:"clipping_samples"`
	DominantFreqHz    float64  `json:"dominant_freq_hz"`
	DominantToneSNRDB float64  `json:"dominant_tone_snr_db"`
	SquelchOpenRatio  float64  `json:"squelch_open_ratio"`
	StereoLockedRatio float64  `json:"stereo_locked_ratio"`
	FieldDBmAvg       *float64 `json:"field_dbm_avg"`
	FieldDBmMin       *float64 `json:"field_dbm_min"`
	FieldDBmMax       *float64 `json:"field_dbm_max"`
}

type demodCapturePayload struct {
	OK               bool                `json:"ok"`
	DemodMode        uint32              `json:"demod_mode"`
	DemodModeName    string              `json:"demod_mode_name"`
	TunedFreqHz      uint64              `json:"tuned_freq_hz"`
	BandwidthHz      uint32              `json:"bandwidth_hz"`
	SampleRateHz     uint32              `json:"sample_rate_hz"`
	Channels         uint32              `json:"channels"`
	StereoBlendPct   uint32              `json:"stereo_blend_pct"`
	Muted            bool                `json:"muted"`
	GateSquelch      bool                `json:"gate_squelch"`
	DurationActualMs uint32              `json:"duration_actual_ms"`
	FramesCaptured   uint64              `json:"frames_captured"`
	FramesDropped    uint32              `json:"frames_dropped"`
	Discontinuities  uint32              `json:"discontinuities"`
	PCMBytes         int                 `json:"pcm_bytes"`
	WAVBytes         int                 `json:"wav_bytes"`
	SHA256           string              `json:"sha256"`
	LocalPath        string              `json:"local_path,omitempty"`
	WAVBase64        string              `json:"wav_base64,omitempty"`
	Metrics          demodCaptureMetrics `json:"metrics"`
}

func formatDemodStatus(st device.DemodStatusInfo) demodStatusPayload {
	var field *float64
	if st.FieldDBmX10 != device.DemodFieldDBmInvalid {
		v := math.Round(float64(st.FieldDBmX10)) / 10.0
		field = &v
	}
	return demodStatusPayload{
		OK:             true,
		State:          st.State,
		StateName:      device.DemodStateName(st.State),
		DemodMode:      st.DemodMode,
		DemodModeName:  device.DemodModeName(st.DemodMode),
		Format:         st.Format,
		TunedFreqHz:    st.TunedFreqHz,
		BandwidthHz:    st.BandwidthHz,
		SampleRateHz:   st.SampleRateHz,
		Channels:       st.Channels,
		NativeChannels: st.NativeChannels,
		FieldDBm:       field,
		RMSDBFS:        float64(st.RMSDBFSX10) / 10.0,
		PeakDBFS:       float64(st.PeakDBFSX10) / 10.0,
		StereoBlendPct: st.StereoBlendPct,
		Streaming:      st.Flags&device.DemodStatStreaming != 0,
		RXRunning:      st.Flags&device.DemodStatRXRunning != 0,
		SquelchOpen:    st.Flags&device.DemodStatSquelchOpen != 0,
		StereoActive:   st.Flags&device.DemodStatStereoActive != 0,
		StereoLocked:   st.Flags&device.DemodStatStereoLocked != 0,
		Muted:          st.Flags&device.DemodStatMuted != 0,
		GateSquelch:    st.Flags&device.DemodStatGateSquelch != 0,
		OverflowSeen:   st.Flags&device.DemodStatOverflowSeen != 0,
		SessionID:      st.SessionID,
		FramesPushed:   st.FramesPushed,
		FramesDropped:  st.FramesDropped,
		QueuedBytes:    st.QueuedBytes,
		LastError:      st.LastError,
	}
}

// BuildPCM16WAV wraps raw signed 16-bit LE PCM bytes in a standard 44-byte RIFF/WAVE header.
func BuildPCM16WAV(pcm []byte, sampleRateHz, channels uint32) []byte {
	if channels != 2 {
		channels = 1
	}
	if sampleRateHz == 0 {
		sampleRateHz = device.DemodNativeRateHz
	}
	dataBytes := uint32(len(pcm))
	out := make([]byte, 44+len(pcm))
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], 36+dataBytes)
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(out[24:28], sampleRateHz)
	blockAlign := uint16(channels * 2)
	binary.LittleEndian.PutUint32(out[28:32], sampleRateHz*uint32(blockAlign))
	binary.LittleEndian.PutUint16(out[32:34], blockAlign)
	binary.LittleEndian.PutUint16(out[34:36], 16)
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], dataBytes)
	copy(out[44:], pcm)
	return out
}

func fftRadix2(buf []complex128) {
	n := len(buf)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			buf[i], buf[j] = buf[j], buf[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size >> 1
		ang := -2.0 * math.Pi / float64(size)
		wStep := complex(math.Cos(ang), math.Sin(ang))
		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := 0; k < half; k++ {
				u := buf[start+k]
				v := buf[start+k+half] * w
				buf[start+k] = u + v
				buf[start+k+half] = u - v
				w *= wStep
			}
		}
	}
}

func round1(v float64) float64 {
	return math.Round(v*10.0) / 10.0
}

func round4(v float64) float64 {
	return math.Round(v*10000.0) / 10000.0
}

func analyzePCM16(pcm []byte, sampleRateHz, channels uint32) (rmsDBFS, peakDBFS, dcOffset float64, clipping int, domFreqHz, domSNRDB float64) {
	if channels != 2 {
		channels = 1
	}
	frameBytes := int(channels) * 2
	frames := len(pcm) / frameBytes
	if frames == 0 {
		return -120.0, -120.0, 0, 0, 0, 0
	}

	var sqSum, sum float64
	var peak int32
	totalSamples := frames * int(channels)
	for i := 0; i < totalSamples; i++ {
		s := int16(binary.LittleEndian.Uint16(pcm[i*2:]))
		v := int32(s)
		av := v
		if av < 0 {
			av = -av
		}
		if av > peak {
			peak = av
		}
		if av >= 32767 {
			clipping++
		}
		norm := float64(v) / 32768.0
		sum += norm
		sqSum += norm * norm
	}

	dcOffset = round4(sum / float64(totalSamples))
	meanSq := sqSum / float64(totalSamples)
	if meanSq > 1e-12 {
		rmsDBFS = round1(math.Max(-120.0, 10.0*math.Log10(meanSq)))
	} else {
		rmsDBFS = -120.0
	}
	if peak > 0 {
		peakDBFS = round1(math.Max(-120.0, 20.0*math.Log10(float64(peak)/32768.0)))
	} else {
		peakDBFS = -120.0
	}

	// Hann-windowed radix-2 FFT (up to 4096 mono-mix frames) for dominant audio tone.
	nFFT := 1
	for nFFT*2 <= frames && nFFT < 4096 {
		nFFT <<= 1
	}
	if nFFT < 64 || sampleRateHz == 0 {
		return rmsDBFS, peakDBFS, dcOffset, clipping, 0, 0
	}

	startFrame := (frames - nFFT) / 2
	spec := make([]complex128, nFFT)
	for i := 0; i < nFFT; i++ {
		base := (startFrame + i) * frameBytes
		var sample float64
		if channels == 2 {
			l := float64(int16(binary.LittleEndian.Uint16(pcm[base:]))) / 32768.0
			r := float64(int16(binary.LittleEndian.Uint16(pcm[base+2:]))) / 32768.0
			sample = 0.5 * (l + r)
		} else {
			sample = float64(int16(binary.LittleEndian.Uint16(pcm[base:]))) / 32768.0
		}
		w := 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(nFFT-1)))
		spec[i] = complex((sample-dcOffset)*w, 0)
	}
	fftRadix2(spec)

	half := nFFT / 2
	minBin := int(math.Ceil(50.0 * float64(nFFT) / float64(sampleRateHz)))
	if minBin < 2 {
		minBin = 2
	}
	if minBin >= half-1 {
		return rmsDBFS, peakDBFS, dcOffset, clipping, 0, 0
	}

	mags := make([]float64, half)
	powers := make([]float64, 0, half-minBin)
	bestBin := minBin
	bestPow := -1.0
	for k := minBin; k < half; k++ {
		m := cmplx.Abs(spec[k])
		p := m * m
		mags[k] = p
		powers = append(powers, p)
		if p > bestPow {
			bestPow = p
			bestBin = k
		}
	}
	if bestPow <= 1e-18 || len(powers) == 0 {
		return rmsDBFS, peakDBFS, dcOffset, clipping, 0, 0
	}

	// Parabolic interpolation on log-power around the peak bin for sub-Hz tone accuracy.
	fracBin := float64(bestBin)
	if bestBin > minBin && bestBin+1 < half &&
		mags[bestBin-1] > 1e-18 && mags[bestBin+1] > 1e-18 {
		y0 := math.Log(mags[bestBin-1])
		y1 := math.Log(mags[bestBin])
		y2 := math.Log(mags[bestBin+1])
		denom := y0 - 2.0*y1 + y2
		if math.Abs(denom) > 1e-12 {
			delta := 0.5 * (y0 - y2) / denom
			if delta > -0.5 && delta < 0.5 {
				fracBin += delta
			}
		}
	}
	domFreqHz = round1(fracBin * float64(sampleRateHz) / float64(nFFT))

	sort.Float64s(powers)
	medianPow := powers[len(powers)/2]
	if medianPow > 1e-18 {
		domSNRDB = round1(math.Max(0, 10.0*math.Log10(bestPow/medianPow)))
	}
	return rmsDBFS, peakDBFS, dcOffset, clipping, domFreqHz, domSNRDB
}

func addDemodTools(s *mcp.Server, dev device.Device) {
	demodDev, _ := dev.(device.DemodDevice)
	var captureMu sync.Mutex

	mcp.AddTool(s, &mcp.Tool{
		Name:        "demod_status",
		Description: "Read live built-in receiver demodulator telemetry (active mode FM/AM/USB/LSB/CW/digital/DRM/WEFAX/DTMB, tuned frequency, bandwidth, calibrated field strength, squelch, FM stereo lock/blend, and audio RMS/peak levels) and USB3 demod stream counters.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ Empty) (*mcp.CallToolResult, any, error) {
		if demodDev == nil {
			return toolResult(nil, fmt.Errorf("demod streaming unavailable on this device transport"))
		}
		st, err := demodDev.DemodStatus(ctx)
		if err != nil {
			return toolResult(nil, err)
		}
		raw, _ := json.Marshal(formatDemodStatus(st))
		return toolResult(raw, nil)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "demod_capture",
		Description: "Capture real-time PCM16LE audio from the active built-in receiver demodulator (FM/AM/SSB/CW/digital/DRM/WEFAX/DTMB, works even when the speaker is muted) over USB3. Returns decoded audio metrics (RMS/peak dBFS, dominant audio tone Hz & SNR, squelch/stereo/field stats), optionally saves a .wav file to local_path (never overwrites) or attaches playable audio/wav content.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, a DemodCaptureArgs) (*mcp.CallToolResult, any, error) {
		if demodDev == nil {
			return toolResult(nil, fmt.Errorf("demod streaming unavailable on this device transport"))
		}
		durMs := a.DurationMs
		if durMs == 0 {
			durMs = demodDefaultDurationMs
		}
		if durMs < demodMinDurationMs || durMs > demodMaxDurationMs {
			return toolResult(nil, fmt.Errorf("duration_ms must be in %d..%d", demodMinDurationMs, demodMaxDurationMs))
		}
		rateHz, err := device.ValidateDemodSampleRate(a.SampleRateHz)
		if err != nil {
			return toolResult(nil, err)
		}
		reqCh, err := device.ParseDemodChannels(a.Channels)
		if err != nil {
			return toolResult(nil, err)
		}

		// Firmware only supports one active demod capture session at a time;
		// reject overlapping callers instead of clobbering the live stream.
		if !captureMu.TryLock() {
			return toolResult(nil, fmt.Errorf("demod capture busy; retry after active capture finishes"))
		}
		defer captureMu.Unlock()

		var startFlags uint32
		if a.GateSquelch {
			startFlags |= device.DemodStartGateSquelch
		}
		st, err := demodDev.DemodStart(ctx, device.DemodStartConfig{
			Format:       device.DemodFmtPCM16,
			Channels:     reqCh,
			SampleRateHz: rateHz,
			Flags:        startFlags,
		})
		if err != nil {
			return toolResult(nil, err)
		}
		sessionID := st.SessionID
		defer func() {
			stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, _ = demodDev.DemodStop(stopCtx, sessionID)
		}()

		activeCh := st.Channels
		if activeCh != 1 && activeCh != 2 {
			activeCh = 1
		}
		activeRate := st.SampleRateHz
		if activeRate == 0 {
			activeRate = rateHz
		}

		calcTargetBytes := func(rate, ch uint32) int {
			frames := (uint64(rate) * uint64(durMs)) / 1000
			if frames == 0 {
				frames = 1
			}
			return int(frames) * int(ch) * 2
		}
		targetBytes := calcTargetBytes(activeRate, activeCh)
		pcm := make([]byte, 0, targetBytes)
		chunkBuf := make([]byte, device.DemodPullMaxPayload)

		var (
			lastMode     = st.DemodMode
			lastFreq     = st.TunedFreqHz
			lastBW       = st.BandwidthHz
			lastBlend    = st.StereoBlendPct
			lastMuted    = st.Flags&device.DemodStatMuted != 0
			lastDropped  uint32
			discont      uint32
			pullSamples  int
			squelchOpens int
			stereoLocks  int
			fieldSamples int
			fieldSum     float64
			fieldMin     float64
			fieldMax     float64
		)

		deadline := time.Now().Add(time.Duration(durMs)*time.Millisecond + 3*time.Second)
		for len(pcm) < targetBytes {
			if ctx.Err() != nil {
				return toolResult(nil, ctx.Err())
			}
			if time.Now().After(deadline) {
				break
			}

			n, info, pullErr := demodDev.DemodPull(ctx, sessionID, chunkBuf)
			if pullErr != nil {
				return toolResult(nil, pullErr)
			}
			if info.Flags&device.DemodPullSessionEnded != 0 {
				break
			}
			if info.DemodMode != 0 {
				lastMode = info.DemodMode
			}
			if info.TunedFreqHz != 0 {
				lastFreq = info.TunedFreqHz
			}
			if info.BandwidthHz != 0 {
				lastBW = info.BandwidthHz
			}
			lastBlend = info.StereoBlendPct
			lastMuted = info.Flags&device.DemodPullMuted != 0
			lastDropped = info.FramesDropped
			if info.Flags&device.DemodPullDiscontinuity != 0 {
				discont++
			}

			if n > 0 {
				if info.Channels == 1 || info.Channels == 2 {
					if info.Channels != activeCh {
						// Auto channel switch mid-capture: keep uniform layout for WAV integrity.
						activeCh = info.Channels
						targetBytes = calcTargetBytes(activeRate, activeCh)
						pcm = pcm[:0]
					}
				}
				if info.SampleRateHz != 0 {
					activeRate = info.SampleRateHz
				}
				pullSamples++
				if info.Flags&device.DemodPullSquelchOpen != 0 {
					squelchOpens++
				}
				if info.Flags&device.DemodPullStereoLocked != 0 {
					stereoLocks++
				}
				if info.FieldDBmX10 != device.DemodFieldDBmInvalid {
					f := float64(info.FieldDBmX10) / 10.0
					if fieldSamples == 0 {
						fieldMin, fieldMax = f, f
					} else {
						if f < fieldMin {
							fieldMin = f
						}
						if f > fieldMax {
							fieldMax = f
						}
					}
					fieldSum += f
					fieldSamples++
				}

				need := targetBytes - len(pcm)
				if n > need {
					frameBytes := int(activeCh) * 2
					need -= need % frameBytes
					n = need
				}
				pcm = append(pcm, chunkBuf[:n]...)
			}

			if info.Flags&device.DemodPullMoreData != 0 && len(pcm) < targetBytes {
				continue
			}
			if len(pcm) < targetBytes {
				select {
				case <-ctx.Done():
					return toolResult(nil, ctx.Err())
				case <-time.After(10 * time.Millisecond):
				}
			}
		}

		if len(pcm) == 0 {
			return toolResult(nil, fmt.Errorf("no demodulator audio received within timeout (ensure KC908 receiver is running)"))
		}

		wav := BuildPCM16WAV(pcm, activeRate, activeCh)
		if (a.IncludeBase64 || a.IncludeAudio) && len(wav) > demodMaxInlineWAVBytes {
			return toolResult(nil, fmt.Errorf("captured WAV (%d bytes) exceeds inline 2 MiB limit; reduce duration_ms/sample_rate_hz or use local_path", len(wav)))
		}

		var savedPath string
		if a.LocalPath != "" {
			if err := transfer.SaveDownload(a.LocalPath, wav); err != nil {
				return toolResult(nil, err)
			}
			savedPath, _ = filepath.Abs(a.LocalPath)
		}

		rmsDB, peakDB, dcOff, clips, domHz, domSNR := analyzePCM16(pcm, activeRate, activeCh)
		frameBytes := uint64(activeCh) * 2
		framesCaptured := uint64(len(pcm)) / frameBytes
		durActualMs := uint32((framesCaptured * 1000) / uint64(activeRate))

		metrics := demodCaptureMetrics{
			RMSDBFS:           rmsDB,
			PeakDBFS:          peakDB,
			DCOffset:          dcOff,
			ClippingSamples:   clips,
			DominantFreqHz:    domHz,
			DominantToneSNRDB: domSNR,
		}
		if pullSamples > 0 {
			metrics.SquelchOpenRatio = round4(float64(squelchOpens) / float64(pullSamples))
			metrics.StereoLockedRatio = round4(float64(stereoLocks) / float64(pullSamples))
		}
		if fieldSamples > 0 {
			avg := round1(fieldSum / float64(fieldSamples))
			mn := round1(fieldMin)
			mx := round1(fieldMax)
			metrics.FieldDBmAvg = &avg
			metrics.FieldDBmMin = &mn
			metrics.FieldDBmMax = &mx
		}

		sum := sha256.Sum256(wav)
		payload := demodCapturePayload{
			OK:               true,
			DemodMode:        lastMode,
			DemodModeName:    device.DemodModeName(lastMode),
			TunedFreqHz:      lastFreq,
			BandwidthHz:      lastBW,
			SampleRateHz:     activeRate,
			Channels:         activeCh,
			StereoBlendPct:   lastBlend,
			Muted:            lastMuted,
			GateSquelch:      a.GateSquelch,
			DurationActualMs: durActualMs,
			FramesCaptured:   framesCaptured,
			FramesDropped:    lastDropped,
			Discontinuities:  discont,
			PCMBytes:         len(pcm),
			WAVBytes:         len(wav),
			SHA256:           hex.EncodeToString(sum[:]),
			LocalPath:        savedPath,
			Metrics:          metrics,
		}
		if a.IncludeBase64 {
			payload.WAVBase64 = base64.StdEncoding.EncodeToString(wav)
		}

		raw, _ := json.Marshal(payload)
		res, val, resErr := toolResult(raw, nil)
		if resErr == nil && a.IncludeAudio {
			res.Content = append(res.Content, &mcp.AudioContent{
				Data:     wav,
				MIMEType: "audio/wav",
			})
		}
		return res, val, resErr
	})
}
