//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// The livelock package: serializes live-window tests across test binaries.

package livelock

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Acquire blocks until no other live-window test binary runs; call the result to release.
func Acquire() func() {
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "bui-live-windows.lock"), os.O_CREATE|os.O_RDWR, 0o666)
	if err != nil {
		return func() {}
	}
	if unix.Flock(int(f.Fd()), unix.LOCK_EX) != nil {
		_ = f.Close()
		return func() {}
	}
	return func() { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN); _ = f.Close() }
}
