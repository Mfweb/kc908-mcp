// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"
)

const (
	winErrBrokenPipe syscall.Errno = 109
	winErrPipeBusy   syscall.Errno = 231
	winErrNoData     syscall.Errno = 232
)

func openCaptureSink(path string) (io.WriteCloser, error) {
	// Wireshark on Windows passes a named pipe (\\.\pipe\wireshark_extcap_...).
	if strings.HasPrefix(path, `\\.\pipe\`) {
		p, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			return nil, err
		}
		var lastErr error
		for attempt := 0; attempt < 50; attempt++ {
			h, err := syscall.CreateFile(
				p,
				syscall.GENERIC_WRITE,
				0,
				nil,
				syscall.OPEN_EXISTING,
				syscall.FILE_ATTRIBUTE_NORMAL,
				0,
			)
			if err == nil {
				return os.NewFile(uintptr(h), path), nil
			}
			lastErr = err
			if !errors.Is(err, winErrPipeBusy) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		return nil, fmt.Errorf("open named pipe %q: %w", path, lastErr)
	}

	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("open output %q: %w", path, err)
	}
	return f, nil
}

func isBrokenPipeErr(err error) bool {
	return errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, winErrBrokenPipe) ||
		errors.Is(err, winErrNoData)
}
