// Copyright (c) 2026 Mfweb
// SPDX-License-Identifier: MIT

//go:build !windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

func openCaptureSink(path string) (io.WriteCloser, error) {
	if fi, err := os.Stat(path); err == nil && (fi.Mode()&os.ModeNamedPipe) != 0 {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return nil, fmt.Errorf("open FIFO %q: %w", path, err)
		}
		return f, nil
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open output %q: %w", path, err)
	}
	return f, nil
}

func isBrokenPipeErr(err error) bool {
	return errors.Is(err, syscall.EPIPE)
}
