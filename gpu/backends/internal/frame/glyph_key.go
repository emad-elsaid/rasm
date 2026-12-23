// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// GlyphKey identifies one rasterized glyph: the font request, the rune and
// the pen's 1/64 px phase (which changes the coverage mask).
type GlyphKey struct {
	Family string
	Flags  int
	Size   float32
	R      rune
	Phase  int
}
