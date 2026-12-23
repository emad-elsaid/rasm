// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// AtlasEntry is a glyph's rectangle in a page.
type AtlasEntry struct {
	Page int
	X, Y int
	W, H int
}
