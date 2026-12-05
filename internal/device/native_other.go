// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

//go:build (!windows || !amd64) && (!linux || !cgo)

package device

import (
	"encoding/json"
	"fmt"
)

type nativeDevice struct{}

func openNative(string, uint32) (*nativeDevice, error) {
	return nil, fmt.Errorf("USB transport requires Windows amd64 or Linux (built with cgo)")
}

func (*nativeDevice) call(string) (json.RawMessage, error) {
	return nil, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) close() {}

func (*nativeDevice) imageCall([]byte) ([]byte, error) {
	return nil, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) pcapStatus() (PcapStatusInfo, error) {
	return PcapStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) pcapStart(PcapStartConfig) (PcapStatusInfo, error) {
	return PcapStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) pcapStop(uint32, uint32) (PcapStatusInfo, error) {
	return PcapStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) pcapSetChannel(uint32, uint32, uint32) (PcapStatusInfo, error) {
	return PcapStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) pcapPull(uint32, []byte) (int, PcapPullInfo, error) {
	return 0, PcapPullInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) demodStatus() (DemodStatusInfo, error) {
	return DemodStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) demodStart(DemodStartConfig) (DemodStatusInfo, error) {
	return DemodStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) demodStop(uint32) (DemodStatusInfo, error) {
	return DemodStatusInfo{}, fmt.Errorf("USB transport unavailable")
}

func (*nativeDevice) demodPull(uint32, []byte) (int, DemodPullInfo, error) {
	return 0, DemodPullInfo{}, fmt.Errorf("USB transport unavailable")
}
