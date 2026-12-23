// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package rename

import "os"

// Replace moves from to the destination, replacing an existing file.
func Replace(from, to string) error {
	return os.Rename(from, to)
}
