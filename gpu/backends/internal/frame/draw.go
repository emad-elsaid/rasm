// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// Draw is one GL operation.
type Draw struct {
	Kind    DrawKind
	First   int        // first vertex of the range
	Count   int        // vertices in the range, a multiple of 3
	Texture int        // texture slot, or BlankTexture
	Rounded int        // one-based rounded box style, zero for ordinary vertices
	Scissor [4]int     // x, y, w, h; w/h <= 0 means no clip
	Color   [4]float32 // Premultiplied clear color or straight LCD ink.
}
