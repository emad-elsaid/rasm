// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import "image/color"

// WCol defines widget colors, shading and border styles.
type WCol struct {
	Outline, OutlineSel, Inner, InnerSel, Item, Text, TextSel color.NRGBA
	Shaded                                                    uint8
	Shadetop                                                  int16
	Shadedown                                                 int16
	Roundness                                                 float32

	BorderExtra   float32 // the outline is 1 + this wide; <= -1: no outline
	SquareCorners uint8   // Corners that remain square regardless of layout.
	NoEmboss      uint8   // nonzero: no emboss line under the widget
}

// Corner masks select which corners of a WCol stay square.
const (
	CornerTopLeft = 1 << iota
	CornerTopRight
	CornerBottomRight
	CornerBottomLeft
)
