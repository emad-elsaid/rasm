// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

// ImageInfo describes an image header without storing decoded pixels.
type ImageInfo struct {
	Format int
	Width  int
	Height int
	Frames int
	Flags  int
}
