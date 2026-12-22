// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux

package rename

// NoReplace moves a path without overwriting an existing destination.
func NoReplace(from, to string) error {
	return Link(from, to)
}
