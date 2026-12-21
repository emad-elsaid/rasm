//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// The livelock package: serializes live-window tests across test binaries.

package livelock

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Acquire blocks until no other live-window test binary runs; call the result to release.
// When the lock cannot be taken it warns on stderr and runs unserialized.
func Acquire() func() {
	name := fmt.Sprintf("rasm-live-windows-%d.lock", os.Getuid())

	return acquireIn(os.TempDir(), name, os.Stderr)
}

func acquireIn(dir, name string, warn io.Writer) func() {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		_, _ = fmt.Fprintf(warn, "livelock: live tests are not serialized: %v\n", err)

		return func() {}
	}

	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		_ = f.Close()
		_, _ = fmt.Fprintf(warn, "livelock: live tests are not serialized: %v\n", err)

		return func() {}
	}

	return func() {
		_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
		_ = f.Close()
	}
}
