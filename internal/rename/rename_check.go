// SPDX-License-Identifier: GPL-3.0-or-later

// Package rename moves files with platform-specific replacement policies.
package rename

import (
	"errors"
	"os"
	"syscall"
)

// Link is the fallback without renameat2: link is atomic and never replaces, directories are refused.
func Link(from, to string) error {
	st, err := os.Lstat(from)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}

	if st.IsDir() {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.ENOTSUP}
	}

	if err := os.Link(from, to); err != nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: unwrapErr(err)}
	}

	if err := os.Remove(from); err != nil {
		_ = os.Remove(to)

		return err
	}

	return nil
}

func unwrapErr(err error) error {
	if le, ok := errors.AsType[*os.LinkError](err); ok {
		return le.Err
	}

	return err
}
