// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

//go:build linux && cgo

package device

/*
#cgo linux LDFLAGS: -ldl

#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>

typedef int (*ktos_open_fn)(uint32_t, void **);
typedef void (*ktos_close_fn)(void *);
typedef int (*ktos_error_fn)(void *, char *, uint32_t);
typedef int (*ktos_rpc_fn)(void *, const char *, char *, uint32_t, uint32_t *);
typedef int (*ktos_image_request_fn)(void *, const void *, uint32_t, void *, uint32_t, uint32_t *);

typedef struct {
	uint32_t protocol;
	uint32_t flags;
	uint32_t channel;
	uint32_t band_region;
} ktos_pcap_start_config_c;

typedef struct {
	uint32_t protocol;
	uint32_t format;
	uint32_t state;
	uint32_t linktype;
	uint32_t session_id;
	uint32_t available_mask;
	uint32_t current_channel;
	uint32_t flags;
	uint64_t frames_pushed;
	uint64_t frames_dropped;
	uint32_t queued_bytes;
	int32_t  last_error;
} ktos_pcap_status_info_c;

typedef struct {
	uint32_t protocol;
	uint32_t format;
	uint32_t state;
	uint32_t session_id;
	uint32_t flags;
	uint32_t frames_dropped;
	uint32_t queued_bytes_after;
} ktos_pcap_pull_info_c;

typedef int (*ktos_pcap_status_fn)(void *, ktos_pcap_status_info_c *);
typedef int (*ktos_pcap_start_fn)(void *, const ktos_pcap_start_config_c *, ktos_pcap_status_info_c *);
typedef int (*ktos_pcap_stop_fn)(void *, uint32_t, uint32_t, ktos_pcap_status_info_c *);
typedef int (*ktos_pcap_set_channel_fn)(void *, uint32_t, uint32_t, uint32_t, ktos_pcap_status_info_c *);
typedef int (*ktos_pcap_pull_fn)(void *, uint32_t, void *, uint32_t, uint32_t *, ktos_pcap_pull_info_c *);

typedef struct {
	uint32_t format;
	uint32_t channels;
	uint32_t sample_rate_hz;
	uint32_t flags;
} ktos_demod_start_config_c;

typedef struct {
	uint32_t demod_mode;
	uint32_t format;
	uint32_t state;
	uint32_t channels;
	uint32_t native_channels;
	uint32_t session_id;
	uint32_t sample_rate_hz;
	uint32_t bandwidth_hz;
	uint32_t flags;
	uint32_t stereo_blend_pct;
	int32_t  field_dbm_x10;
	int32_t  rms_dbfs_x10;
	int32_t  peak_dbfs_x10;
	int32_t  last_error;
	uint64_t tuned_freq_hz;
	uint64_t frames_pushed;
	uint64_t frames_dropped;
	uint32_t queued_bytes;
	uint32_t reserved;
} ktos_demod_status_info_c;

typedef struct {
	uint32_t demod_mode;
	uint32_t format;
	uint32_t state;
	uint32_t channels;
	uint32_t session_id;
	uint32_t flags;
	uint32_t sample_rate_hz;
	uint32_t bandwidth_hz;
	uint32_t stereo_blend_pct;
	int32_t  field_dbm_x10;
	uint64_t tuned_freq_hz;
	uint32_t frames_dropped;
	uint32_t queued_bytes_after;
} ktos_demod_pull_info_c;

typedef int (*ktos_demod_status_fn)(void *, ktos_demod_status_info_c *);
typedef int (*ktos_demod_start_fn)(void *, const ktos_demod_start_config_c *, ktos_demod_status_info_c *);
typedef int (*ktos_demod_stop_fn)(void *, uint32_t, ktos_demod_status_info_c *);
typedef int (*ktos_demod_pull_fn)(void *, uint32_t, void *, uint32_t, uint32_t *, ktos_demod_pull_info_c *);

typedef struct {
	void                    *lib;
	ktos_open_fn             open_fn;
	ktos_close_fn            close_fn;
	ktos_error_fn            error_fn;
	ktos_rpc_fn              rpc_fn;
	ktos_image_request_fn    image_fn;
	ktos_pcap_status_fn      pcap_status_fn;
	ktos_pcap_start_fn       pcap_start_fn;
	ktos_pcap_stop_fn        pcap_stop_fn;
	ktos_pcap_set_channel_fn pcap_set_channel_fn;
	ktos_pcap_pull_fn        pcap_pull_fn;
	ktos_demod_status_fn     demod_status_fn;
	ktos_demod_start_fn      demod_start_fn;
	ktos_demod_stop_fn       demod_stop_fn;
	ktos_demod_pull_fn       demod_pull_fn;
} ktos_linux_api;

static const char *ktos_linux_load(const char *path, ktos_linux_api *api) {
	dlerror();
	api->lib = dlopen(path, RTLD_NOW | RTLD_LOCAL);
	if (!api->lib) {
		const char *err = dlerror();
		return err ? err : "dlopen failed";
	}
	api->open_fn             = (ktos_open_fn)dlsym(api->lib, "ktos_open");
	api->close_fn            = (ktos_close_fn)dlsym(api->lib, "ktos_close");
	api->error_fn            = (ktos_error_fn)dlsym(api->lib, "ktos_error");
	api->rpc_fn              = (ktos_rpc_fn)dlsym(api->lib, "ktos_rpc");
	api->image_fn            = (ktos_image_request_fn)dlsym(api->lib, "ktos_image_request");
	api->pcap_status_fn      = (ktos_pcap_status_fn)dlsym(api->lib, "ktos_pcap_status");
	api->pcap_start_fn       = (ktos_pcap_start_fn)dlsym(api->lib, "ktos_pcap_start");
	api->pcap_stop_fn        = (ktos_pcap_stop_fn)dlsym(api->lib, "ktos_pcap_stop");
	api->pcap_set_channel_fn = (ktos_pcap_set_channel_fn)dlsym(api->lib, "ktos_pcap_set_channel");
	api->pcap_pull_fn        = (ktos_pcap_pull_fn)dlsym(api->lib, "ktos_pcap_pull");
	api->demod_status_fn     = (ktos_demod_status_fn)dlsym(api->lib, "ktos_demod_status");
	api->demod_start_fn      = (ktos_demod_start_fn)dlsym(api->lib, "ktos_demod_start");
	api->demod_stop_fn       = (ktos_demod_stop_fn)dlsym(api->lib, "ktos_demod_stop");
	api->demod_pull_fn       = (ktos_demod_pull_fn)dlsym(api->lib, "ktos_demod_pull");
	if (!api->open_fn || !api->close_fn || !api->error_fn || !api->rpc_fn) {
		dlclose(api->lib);
		api->lib = NULL;
		return "missing required KTOS SDK symbols";
	}
	return NULL;
}

static int ktos_linux_open(const ktos_linux_api *api, uint32_t index, uintptr_t *out,
                           char *err_buf, uint32_t err_cap) {
	void *dev  = NULL;
	int   code = api->open_fn(index, &dev);
	if (code != 0) {
		if (err_buf && err_cap > 0) {
			err_buf[0] = '\0';
			api->error_fn(NULL, err_buf, err_cap);
		}
		*out = 0;
		return code;
	}
	*out = (uintptr_t)dev;
	return 0;
}

static void ktos_linux_close(const ktos_linux_api *api, uintptr_t handle) {
	if (api && api->close_fn && handle) {
		api->close_fn((void *)handle);
	}
}

static int ktos_linux_error(const ktos_linux_api *api, uintptr_t handle, char *buf, uint32_t cap) {
	if (buf && cap > 0) {
		buf[0] = '\0';
	}
	return api->error_fn((void *)handle, buf, cap);
}

static int ktos_linux_rpc(const ktos_linux_api *api, uintptr_t handle, const char *cmd,
                          char *buf, uint32_t cap, uint32_t *needed) {
	return api->rpc_fn((void *)handle, cmd, buf, cap, needed);
}

static int ktos_linux_has_image(const ktos_linux_api *api) {
	return api && api->image_fn != NULL;
}

static int ktos_linux_image(const ktos_linux_api *api, uintptr_t handle, const void *req,
                            uint32_t req_len, void *resp, uint32_t resp_cap, uint32_t *actual) {
	return api->image_fn((void *)handle, req, req_len, resp, resp_cap, actual);
}

static int ktos_linux_has_pcap(const ktos_linux_api *api) {
	return api && api->pcap_status_fn && api->pcap_start_fn && api->pcap_stop_fn &&
	       api->pcap_set_channel_fn && api->pcap_pull_fn;
}

static int ktos_linux_pcap_status(const ktos_linux_api *api, uintptr_t handle,
                                  ktos_pcap_status_info_c *out) {
	return api->pcap_status_fn((void *)handle, out);
}

static int ktos_linux_pcap_start(const ktos_linux_api *api, uintptr_t handle,
                                 const ktos_pcap_start_config_c *cfg,
                                 ktos_pcap_status_info_c *out) {
	return api->pcap_start_fn((void *)handle, cfg, out);
}

static int ktos_linux_pcap_stop(const ktos_linux_api *api, uintptr_t handle, uint32_t session_id,
                                uint32_t stop_flags, ktos_pcap_status_info_c *out) {
	return api->pcap_stop_fn((void *)handle, session_id, stop_flags, out);
}

static int ktos_linux_pcap_set_channel(const ktos_linux_api *api, uintptr_t handle,
                                       uint32_t channel, uint32_t band_region,
                                       uint32_t lock_channel, ktos_pcap_status_info_c *out) {
	return api->pcap_set_channel_fn((void *)handle, channel, band_region, lock_channel, out);
}

static int ktos_linux_pcap_pull(const ktos_linux_api *api, uintptr_t handle, uint32_t session_id,
                                void *buf, uint32_t cap, uint32_t *actual,
                                ktos_pcap_pull_info_c *info) {
	return api->pcap_pull_fn((void *)handle, session_id, buf, cap, actual, info);
}

static int ktos_linux_has_demod(const ktos_linux_api *api) {
	return api && api->demod_status_fn && api->demod_start_fn && api->demod_stop_fn &&
	       api->demod_pull_fn;
}

static int ktos_linux_demod_status(const ktos_linux_api *api, uintptr_t handle,
                                   ktos_demod_status_info_c *out) {
	return api->demod_status_fn((void *)handle, out);
}

static int ktos_linux_demod_start(const ktos_linux_api *api, uintptr_t handle,
                                  const ktos_demod_start_config_c *cfg,
                                  ktos_demod_status_info_c *out) {
	return api->demod_start_fn((void *)handle, cfg, out);
}

static int ktos_linux_demod_stop(const ktos_linux_api *api, uintptr_t handle, uint32_t session_id,
                                 ktos_demod_status_info_c *out) {
	return api->demod_stop_fn((void *)handle, session_id, out);
}

static int ktos_linux_demod_pull(const ktos_linux_api *api, uintptr_t handle, uint32_t session_id,
                                 void *buf, uint32_t cap, uint32_t *actual,
                                 ktos_demod_pull_info_c *info) {
	return api->demod_pull_fn((void *)handle, session_id, buf, cap, actual, info);
}
*/
import "C"

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"unsafe"
)

const sdkResponseCapacity = 65537

var (
	linuxLibMu sync.Mutex
	linuxLibs  = map[string]*C.ktos_linux_api{}
)

type nativeDevice struct {
	api    *C.ktos_linux_api
	handle C.uintptr_t
}

func loadLinuxSDK(full string) (*C.ktos_linux_api, error) {
	linuxLibMu.Lock()
	defer linuxLibMu.Unlock()

	if api, ok := linuxLibs[full]; ok {
		return api, nil
	}

	api := (*C.ktos_linux_api)(C.calloc(1, C.sizeof_ktos_linux_api))
	if api == nil {
		return nil, fmt.Errorf("load KTOS SDK: out of memory")
	}

	cPath := C.CString(full)
	defer C.free(unsafe.Pointer(cPath))

	if errMsg := C.ktos_linux_load(cPath, api); errMsg != nil {
		msg := C.GoString(errMsg)
		C.free(unsafe.Pointer(api))
		return nil, fmt.Errorf("load KTOS SDK (%s): %s", full, msg)
	}

	linuxLibs[full] = api
	return api, nil
}

func openNative(path string, index uint32) (*nativeDevice, error) {
	full, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	api, err := loadLinuxSDK(full)
	if err != nil {
		return nil, err
	}

	errBuf := make([]byte, 512)
	var handle C.uintptr_t
	code := C.ktos_linux_open(
		api,
		C.uint32_t(index),
		&handle,
		(*C.char)(unsafe.Pointer(&errBuf[0])),
		C.uint32_t(len(errBuf)),
	)
	if int32(code) != 0 {
		msg := cStringFromBytes(errBuf)
		return nil, fmt.Errorf(
			"open device: error %d: %s; enable KTOS remote MCP mode, connect USB3, and check udev permissions for 0403:601f",
			int32(code), msg,
		)
	}

	return &nativeDevice{api: api, handle: handle}, nil
}

func cStringFromBytes(buf []byte) string {
	if n := bytes.IndexByte(buf, 0); n >= 0 {
		buf = buf[:n]
	}
	return string(buf)
}

func readNativeError(api *C.ktos_linux_api, handle C.uintptr_t) string {
	buf := make([]byte, 512)
	C.ktos_linux_error(api, handle, (*C.char)(unsafe.Pointer(&buf[0])), C.uint32_t(len(buf)))
	return cStringFromBytes(buf)
}

func (d *nativeDevice) call(command string) (json.RawMessage, error) {
	cCmd := C.CString(command)
	defer C.free(unsafe.Pointer(cCmd))

	buffer := make([]byte, sdkResponseCapacity)
	var needed C.uint32_t

	code := C.ktos_linux_rpc(
		d.api,
		d.handle,
		cCmd,
		(*C.char)(unsafe.Pointer(&buffer[0])),
		C.uint32_t(len(buffer)),
		&needed,
	)
	if int32(code) != 0 {
		return nil, fmt.Errorf("SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	if uint32(needed) < 2 || uint32(needed) > uint32(len(buffer)) {
		return nil, fmt.Errorf("invalid SDK response size %d", uint32(needed))
	}
	return json.RawMessage(buffer[:uint32(needed)-1]), nil
}

func (d *nativeDevice) close() {
	if d.handle != 0 {
		C.ktos_linux_close(d.api, d.handle)
		d.handle = 0
	}
	// Keep the loaded shared library cached until process exit.
}

func (d *nativeDevice) imageCall(request []byte) ([]byte, error) {
	if len(request) < 16 || len(request) > 4090 {
		return nil, fmt.Errorf("invalid binary image request")
	}
	if C.ktos_linux_has_image(d.api) == 0 {
		return nil, fmt.Errorf("image transfer requires SDK 1.0.2 or later")
	}

	response := make([]byte, sdkResponseCapacity)
	var actual C.uint32_t

	code := C.ktos_linux_image(
		d.api,
		d.handle,
		unsafe.Pointer(&request[0]),
		C.uint32_t(len(request)),
		unsafe.Pointer(&response[0]),
		C.uint32_t(len(response)),
		&actual,
	)
	if int32(code) != 0 {
		msg := readNativeError(d.api, d.handle)
		if msg != "" {
			return nil, fmt.Errorf("image transport SDK %d (%s); requires System 1.0.9 or later", int32(code), msg)
		}
		return nil, fmt.Errorf("image transport SDK %d; requires System 1.0.9 or later", int32(code))
	}
	if uint32(actual) > 65536 {
		return nil, fmt.Errorf("invalid image response length")
	}
	return response[:uint32(actual)], nil
}

func pcapStatusFromC(c C.ktos_pcap_status_info_c) PcapStatusInfo {
	return PcapStatusInfo{
		Protocol:       uint32(c.protocol),
		Format:         uint32(c.format),
		State:          uint32(c.state),
		Linktype:       uint32(c.linktype),
		SessionID:      uint32(c.session_id),
		AvailableMask:  uint32(c.available_mask),
		CurrentChannel: uint32(c.current_channel),
		Flags:          uint32(c.flags),
		FramesPushed:   uint64(c.frames_pushed),
		FramesDropped:  uint64(c.frames_dropped),
		QueuedBytes:    uint32(c.queued_bytes),
		LastError:      int32(c.last_error),
	}
}

func (d *nativeDevice) pcapStatus() (PcapStatusInfo, error) {
	if C.ktos_linux_has_pcap(d.api) == 0 {
		return PcapStatusInfo{}, fmt.Errorf("PCAP streaming requires SDK 1.1.0 or later")
	}
	var out C.ktos_pcap_status_info_c
	code := C.ktos_linux_pcap_status(d.api, d.handle, &out)
	if int32(code) != 0 {
		return PcapStatusInfo{}, fmt.Errorf("pcap status SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return pcapStatusFromC(out), nil
}

func (d *nativeDevice) pcapStart(cfg PcapStartConfig) (PcapStatusInfo, error) {
	if C.ktos_linux_has_pcap(d.api) == 0 {
		return PcapStatusInfo{}, fmt.Errorf("PCAP streaming requires SDK 1.1.0 or later")
	}
	cCfg := C.ktos_pcap_start_config_c{
		protocol:    C.uint32_t(cfg.Protocol),
		flags:       C.uint32_t(cfg.Flags),
		channel:     C.uint32_t(cfg.Channel),
		band_region: C.uint32_t(cfg.BandRegion),
	}
	var out C.ktos_pcap_status_info_c
	code := C.ktos_linux_pcap_start(d.api, d.handle, &cCfg, &out)
	if int32(code) != 0 {
		return PcapStatusInfo{}, fmt.Errorf("pcap start SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return pcapStatusFromC(out), nil
}

func (d *nativeDevice) pcapStop(sessionID uint32, stopFlags uint32) (PcapStatusInfo, error) {
	if C.ktos_linux_has_pcap(d.api) == 0 {
		return PcapStatusInfo{}, fmt.Errorf("PCAP streaming requires SDK 1.1.0 or later")
	}
	var out C.ktos_pcap_status_info_c
	code := C.ktos_linux_pcap_stop(d.api, d.handle, C.uint32_t(sessionID), C.uint32_t(stopFlags), &out)
	if int32(code) != 0 {
		return PcapStatusInfo{}, fmt.Errorf("pcap stop SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return pcapStatusFromC(out), nil
}

func (d *nativeDevice) pcapSetChannel(channel, bandRegion, lockChannel uint32) (PcapStatusInfo, error) {
	if C.ktos_linux_has_pcap(d.api) == 0 {
		return PcapStatusInfo{}, fmt.Errorf("PCAP streaming requires SDK 1.1.0 or later")
	}
	var out C.ktos_pcap_status_info_c
	code := C.ktos_linux_pcap_set_channel(
		d.api,
		d.handle,
		C.uint32_t(channel),
		C.uint32_t(bandRegion),
		C.uint32_t(lockChannel),
		&out,
	)
	if int32(code) != 0 {
		return PcapStatusInfo{}, fmt.Errorf("pcap set channel SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return pcapStatusFromC(out), nil
}

func (d *nativeDevice) pcapPull(sessionID uint32, buf []byte) (int, PcapPullInfo, error) {
	if C.ktos_linux_has_pcap(d.api) == 0 {
		return 0, PcapPullInfo{}, fmt.Errorf("PCAP streaming requires SDK 1.1.0 or later")
	}
	var actual C.uint32_t
	var cInfo C.ktos_pcap_pull_info_c
	code := C.ktos_linux_pcap_pull(
		d.api,
		d.handle,
		C.uint32_t(sessionID),
		unsafe.Pointer(&buf[0]),
		C.uint32_t(len(buf)),
		&actual,
		&cInfo,
	)
	if int32(code) != 0 {
		return 0, PcapPullInfo{}, fmt.Errorf("pcap pull SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	if int(actual) > len(buf) {
		return 0, PcapPullInfo{}, fmt.Errorf("invalid pcap pull size %d", uint32(actual))
	}
	info := PcapPullInfo{
		Protocol:         uint32(cInfo.protocol),
		Format:           uint32(cInfo.format),
		State:            uint32(cInfo.state),
		SessionID:        uint32(cInfo.session_id),
		Flags:            uint32(cInfo.flags),
		FramesDropped:    uint32(cInfo.frames_dropped),
		QueuedBytesAfter: uint32(cInfo.queued_bytes_after),
	}
	return int(actual), info, nil
}

func demodStatusFromC(c C.ktos_demod_status_info_c) DemodStatusInfo {
	return DemodStatusInfo{
		DemodMode:      uint32(c.demod_mode),
		Format:         uint32(c.format),
		State:          uint32(c.state),
		Channels:       uint32(c.channels),
		NativeChannels: uint32(c.native_channels),
		SessionID:      uint32(c.session_id),
		SampleRateHz:   uint32(c.sample_rate_hz),
		BandwidthHz:    uint32(c.bandwidth_hz),
		Flags:          uint32(c.flags),
		StereoBlendPct: uint32(c.stereo_blend_pct),
		FieldDBmX10:    int32(c.field_dbm_x10),
		RMSDBFSX10:     int32(c.rms_dbfs_x10),
		PeakDBFSX10:    int32(c.peak_dbfs_x10),
		LastError:      int32(c.last_error),
		TunedFreqHz:    uint64(c.tuned_freq_hz),
		FramesPushed:   uint64(c.frames_pushed),
		FramesDropped:  uint64(c.frames_dropped),
		QueuedBytes:    uint32(c.queued_bytes),
		Reserved:       uint32(c.reserved),
	}
}

func (d *nativeDevice) demodStatus() (DemodStatusInfo, error) {
	if C.ktos_linux_has_demod(d.api) == 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod streaming requires SDK 1.1.0 or later")
	}
	var out C.ktos_demod_status_info_c
	code := C.ktos_linux_demod_status(d.api, d.handle, &out)
	if int32(code) != 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod status SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return demodStatusFromC(out), nil
}

func (d *nativeDevice) demodStart(cfg DemodStartConfig) (DemodStatusInfo, error) {
	if C.ktos_linux_has_demod(d.api) == 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod streaming requires SDK 1.1.0 or later")
	}
	cCfg := C.ktos_demod_start_config_c{
		format:         C.uint32_t(cfg.Format),
		channels:       C.uint32_t(cfg.Channels),
		sample_rate_hz: C.uint32_t(cfg.SampleRateHz),
		flags:          C.uint32_t(cfg.Flags),
	}
	var out C.ktos_demod_status_info_c
	code := C.ktos_linux_demod_start(d.api, d.handle, &cCfg, &out)
	if int32(code) != 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod start SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return demodStatusFromC(out), nil
}

func (d *nativeDevice) demodStop(sessionID uint32) (DemodStatusInfo, error) {
	if C.ktos_linux_has_demod(d.api) == 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod streaming requires SDK 1.1.0 or later")
	}
	var out C.ktos_demod_status_info_c
	code := C.ktos_linux_demod_stop(d.api, d.handle, C.uint32_t(sessionID), &out)
	if int32(code) != 0 {
		return DemodStatusInfo{}, fmt.Errorf("demod stop SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	return demodStatusFromC(out), nil
}

func (d *nativeDevice) demodPull(sessionID uint32, buf []byte) (int, DemodPullInfo, error) {
	if C.ktos_linux_has_demod(d.api) == 0 {
		return 0, DemodPullInfo{}, fmt.Errorf("demod streaming requires SDK 1.1.0 or later")
	}
	var actual C.uint32_t
	var cInfo C.ktos_demod_pull_info_c
	code := C.ktos_linux_demod_pull(
		d.api,
		d.handle,
		C.uint32_t(sessionID),
		unsafe.Pointer(&buf[0]),
		C.uint32_t(len(buf)),
		&actual,
		&cInfo,
	)
	if int32(code) != 0 {
		return 0, DemodPullInfo{}, fmt.Errorf("demod pull SDK %d: %s", int32(code), readNativeError(d.api, d.handle))
	}
	if int(actual) > len(buf) {
		return 0, DemodPullInfo{}, fmt.Errorf("invalid demod pull size %d", uint32(actual))
	}
	info := DemodPullInfo{
		DemodMode:        uint32(cInfo.demod_mode),
		Format:           uint32(cInfo.format),
		State:            uint32(cInfo.state),
		Channels:         uint32(cInfo.channels),
		SessionID:        uint32(cInfo.session_id),
		Flags:            uint32(cInfo.flags),
		SampleRateHz:     uint32(cInfo.sample_rate_hz),
		BandwidthHz:      uint32(cInfo.bandwidth_hz),
		StereoBlendPct:   uint32(cInfo.stereo_blend_pct),
		FieldDBmX10:      int32(cInfo.field_dbm_x10),
		TunedFreqHz:      uint64(cInfo.tuned_freq_hz),
		FramesDropped:    uint32(cInfo.frames_dropped),
		QueuedBytesAfter: uint32(cInfo.queued_bytes_after),
	}
	return int(actual), info, nil
}
