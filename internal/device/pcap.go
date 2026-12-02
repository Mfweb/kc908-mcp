// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

package device

import (
	"context"
	"fmt"
)

// Protocol identifiers matching enum ktos_pcap_protocol in ktos_sdk.h.
const (
	PcapProtoAuto   uint32 = 0
	PcapProtoWiFi   uint32 = 1
	PcapProtoLoRa   uint32 = 2
	PcapProtoBT     uint32 = 3
	PcapProtoZigbee uint32 = 4
)

// Capture format identifiers matching enum ktos_pcap_format in ktos_sdk.h.
const (
	PcapFmtNone   uint32 = 0
	PcapFmtPCAP   uint32 = 1
	PcapFmtPCAPNG uint32 = 2
)

// Streaming session states matching enum ktos_pcap_state in ktos_sdk.h.
const (
	PcapStateIdle      uint32 = 0
	PcapStateStarting  uint32 = 1
	PcapStateStreaming uint32 = 2
	PcapStateStopping  uint32 = 3
	PcapStateError     uint32 = 4
)

// Start flags matching enum ktos_pcap_start_flags in ktos_sdk.h.
const (
	PcapStartIncludeHeader uint32 = 1 << 0
	PcapStartAutoLaunch    uint32 = 1 << 1
	PcapStartLockChannel   uint32 = 1 << 2
)

// Stop flags matching enum ktos_pcap_stop_flags in ktos_sdk.h.
const (
	PcapStopAnalyzerIfAuto uint32 = 1 << 0
	PcapStopAnalyzerForce  uint32 = 1 << 1
)

// Pull flags matching enum ktos_pcap_pull_flags in ktos_sdk.h.
const (
	PcapPullStreaming      uint32 = 1 << 0
	PcapPullMoreData       uint32 = 1 << 1
	PcapPullHeaderIncluded uint32 = 1 << 2
	PcapPullSessionEnded   uint32 = 1 << 3
)

// Standard Wireshark / libpcap LinkType (DLT) values matching pcap_usb_protocol.h.
const (
	PcapDLTIEEE80211Radiotap uint32 = 127
	PcapDLTBluetoothBREDRBB  uint32 = 255
	PcapDLTBluetoothLEPHDR   uint32 = 256
	PcapDLTLoRaTap           uint32 = 270
	PcapDLTIEEE802154TAP     uint32 = 283
)

// PcapPullMaxPayload is the maximum payload returned by a single ktos_pcap_pull call.
const PcapPullMaxPayload = 4020

// PcapStartConfig matches ktos_pcap_start_config in ktos_sdk.h (16 bytes).
type PcapStartConfig struct {
	Protocol   uint32
	Flags      uint32
	Channel    uint32
	BandRegion uint32
}

// PcapStatusInfo matches ktos_pcap_status_info in ktos_sdk.h (56 bytes).
type PcapStatusInfo struct {
	Protocol       uint32
	Format         uint32
	State          uint32
	Linktype       uint32
	SessionID      uint32
	AvailableMask  uint32
	CurrentChannel uint32
	Flags          uint32
	FramesPushed   uint64
	FramesDropped  uint64
	QueuedBytes    uint32
	LastError      int32
}

// PcapPullInfo matches ktos_pcap_pull_info in ktos_sdk.h (28 bytes).
type PcapPullInfo struct {
	Protocol         uint32
	Format           uint32
	State            uint32
	SessionID        uint32
	Flags            uint32
	FramesDropped    uint32
	QueuedBytesAfter uint32
}

// PcapDevice exposes the KTOS Host SDK real-time protocol analyzer PCAP/PCAPNG API.
type PcapDevice interface {
	PcapStatus(ctx context.Context) (PcapStatusInfo, error)
	PcapStart(ctx context.Context, cfg PcapStartConfig) (PcapStatusInfo, error)
	PcapStop(ctx context.Context, sessionID uint32, stopFlags uint32) (PcapStatusInfo, error)
	PcapSetChannel(ctx context.Context, channel, bandRegion, lockChannel uint32) (PcapStatusInfo, error)
	PcapPull(ctx context.Context, sessionID uint32, buf []byte) (int, PcapPullInfo, error)
	Close()
}

// PcapStatus queries active protocol analyzer status and USB3 PCAP streaming counters.
func (d *LockedDevice) PcapStatus(ctx context.Context) (PcapStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return PcapStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return PcapStatusInfo{}, err
	}

	st, err := d.native.pcapStatus()
	if err != nil {
		d.native.close()
		d.native = nil
		return PcapStatusInfo{}, err
	}
	return st, nil
}

// PcapStart starts live PCAP/PCAPNG streaming over USB3 for the active or requested analyzer.
func (d *LockedDevice) PcapStart(ctx context.Context, cfg PcapStartConfig) (PcapStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return PcapStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return PcapStatusInfo{}, err
	}

	st, err := d.native.pcapStart(cfg)
	if err != nil {
		d.native.close()
		d.native = nil
		return PcapStatusInfo{}, err
	}
	return st, nil
}

// PcapStop stops live PCAP/PCAPNG streaming and optionally stops the device protocol analyzer.
func (d *LockedDevice) PcapStop(ctx context.Context, sessionID uint32, stopFlags uint32) (PcapStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return PcapStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return PcapStatusInfo{}, err
	}

	st, err := d.native.pcapStop(sessionID, stopFlags)
	if err != nil {
		d.native.close()
		d.native = nil
		return PcapStatusInfo{}, err
	}
	return st, nil
}

// PcapSetChannel retunes channel, band/region, and lock mode of the active analyzer while capturing.
func (d *LockedDevice) PcapSetChannel(ctx context.Context, channel, bandRegion, lockChannel uint32) (PcapStatusInfo, error) {
	if err := ctx.Err(); err != nil {
		return PcapStatusInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return PcapStatusInfo{}, err
	}

	st, err := d.native.pcapSetChannel(channel, bandRegion, lockChannel)
	if err != nil {
		d.native.close()
		d.native = nil
		return PcapStatusInfo{}, err
	}
	return st, nil
}

// PcapPull pulls the next framed chunk of raw PCAP or PCAPNG bytes into buf.
func (d *LockedDevice) PcapPull(ctx context.Context, sessionID uint32, buf []byte) (int, PcapPullInfo, error) {
	if err := ctx.Err(); err != nil {
		return 0, PcapPullInfo{}, err
	}
	if len(buf) == 0 {
		return 0, PcapPullInfo{}, fmt.Errorf("pcap pull buffer must be non-empty")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.ensureOpenLocked(); err != nil {
		return 0, PcapPullInfo{}, err
	}

	n, info, err := d.native.pcapPull(sessionID, buf)
	if err != nil {
		d.native.close()
		d.native = nil
		return 0, PcapPullInfo{}, err
	}
	return n, info, nil
}
