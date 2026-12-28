// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// GlyphKey identifies a simple rune, positioned font glyph or joined mask.
type GlyphKey struct {
	Family string
	Flags  int
	Size   float32
	R      rune
	Phase  int
	Face   *byte
	ID     uint16
	PhaseY uint8
	Joined string
	Width  int
}
