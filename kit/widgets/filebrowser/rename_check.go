// File browser: check-then-rename fallback.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"syscall"
)

// fbRenameCheck refuses an existing target unless it is the same file (case-only rename).
func fbRenameCheck(from, to string) error {
	if fbPathExists(to) && !fbSameFile(from, to) {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EEXIST}
	}
	return os.Rename(from, to)
}
