// SPDX-License-Identifier: GPL-3.0-or-later

package frame

// Draw is one operation in frame order.
type Draw struct {
	Kind    DrawKind
	First   int        // first vertex or DrawRounded instance
	Count   int        // vertices or DrawRounded instances
	Texture int        // texture slot, or BlankTexture
	Rounded int        // one-based GLES2 style for non-instanced quads
	Scissor [4]int     // x, y, w, h; w/h <= 0 means no clip
	Color   [4]float32 // Premultiplied clear color or straight LCD ink.
}
