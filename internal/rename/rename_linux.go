// SPDX-License-Identifier: GPL-3.0-or-later

package rename

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// NoReplace moves a path without overwriting an existing destination.
func NoReplace(from, to string) error {
	err := unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) {
		return Link(from, to)
	}

	if err != nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}

	return nil
}
