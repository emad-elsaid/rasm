// File browser: rename fallback without an atomic no-replace primitive.
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux

package filebrowser

func fbRenameNoReplace(from, to string) error {
	return fbRenameCheck(from, to)
}
