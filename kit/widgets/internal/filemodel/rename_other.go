// File browser: rename fallback without an atomic no-replace primitive.
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux

package filemodel

func fbRenameNoReplace(from, to string) error {
	return RenameCheck(from, to)
}
