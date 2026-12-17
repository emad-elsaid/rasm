// File browser: rename that never replaces an existing target (Go addition).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func fbRenameNoReplace(from, to string) error {
	err := unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) {
		return fbRenameCheck(from, to)
	}
	if err != nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}

	return nil
}
