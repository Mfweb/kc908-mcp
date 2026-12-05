// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package device

import (
	"testing"
	"unsafe"
)

func TestDemodABILayouts(t *testing.T) {
	if got := unsafe.Sizeof(DemodStartConfig{}); got != 16 {
		t.Fatalf("DemodStartConfig size = %d, want 16", got)
	}
	if got := unsafe.Sizeof(DemodStatusInfo{}); got != 88 {
		t.Fatalf("DemodStatusInfo size = %d, want 88", got)
	}
	if got := unsafe.Sizeof(DemodPullInfo{}); got != 56 {
		t.Fatalf("DemodPullInfo size = %d, want 56", got)
	}

	var st DemodStatusInfo
	if off := unsafe.Offsetof(st.TunedFreqHz); off != 56 {
		t.Fatalf("DemodStatusInfo.TunedFreqHz offset = %d, want 56", off)
	}
	var pi DemodPullInfo
	if off := unsafe.Offsetof(pi.TunedFreqHz); off != 40 {
		t.Fatalf("DemodPullInfo.TunedFreqHz offset = %d, want 40", off)
	}
}

func TestDemodHelpers(t *testing.T) {
	if got := DemodModeName(DemodModeFM); got != "FM" {
		t.Fatalf("FM name = %q", got)
	}
	if got := DemodModeName(DemodModeAM); got != "AM" {
		t.Fatalf("AM name = %q", got)
	}
	if got := DemodModeName(DemodModeDRM); got != "DRM" {
		t.Fatalf("DRM name = %q", got)
	}
	if got := DemodStateName(DemodStateStreaming); got != "streaming" {
		t.Fatalf("state name = %q", got)
	}
	if ch, err := ParseDemodChannels("stereo"); err != nil || ch != 2 {
		t.Fatalf("stereo = %d, %v", ch, err)
	}
	if _, err := ParseDemodChannels("quad"); err == nil {
		t.Fatal("expected error for invalid channels")
	}
	if r, err := ValidateDemodSampleRate(0); err != nil || r != 32000 {
		t.Fatalf("default rate = %d, %v", r, err)
	}
	if _, err := ValidateDemodSampleRate(44100); err == nil {
		t.Fatal("expected error for 44100 Hz")
	}
}
