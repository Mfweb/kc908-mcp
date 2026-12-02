// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package device

import (
	"testing"
	"unsafe"
)

// TestPcapStructLayouts verifies Go structs match the C ABI in ktos_sdk.h exactly
// (used directly by Windows syscall.Proc.Call without cgo).
func TestPcapStructLayouts(t *testing.T) {
	if got := unsafe.Sizeof(PcapStartConfig{}); got != 16 {
		t.Fatalf("PcapStartConfig size = %d, want 16", got)
	}
	if got := unsafe.Sizeof(PcapStatusInfo{}); got != 56 {
		t.Fatalf("PcapStatusInfo size = %d, want 56", got)
	}
	if got := unsafe.Sizeof(PcapPullInfo{}); got != 28 {
		t.Fatalf("PcapPullInfo size = %d, want 28", got)
	}
	var st PcapStatusInfo
	if got := unsafe.Offsetof(st.FramesPushed); got != 32 {
		t.Fatalf("PcapStatusInfo.FramesPushed offset = %d, want 32", got)
	}
	if got := unsafe.Offsetof(st.QueuedBytes); got != 48 {
		t.Fatalf("PcapStatusInfo.QueuedBytes offset = %d, want 48", got)
	}
	if got := unsafe.Offsetof(st.LastError); got != 52 {
		t.Fatalf("PcapStatusInfo.LastError offset = %d, want 52", got)
	}
}
