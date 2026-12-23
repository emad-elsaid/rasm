// SPDX-License-Identifier: GPL-3.0-or-later

package recording

import (
	"github.com/emad-elsaid/rasm/gpu"
)

// Op is one recorded gpu.Sink call. Only the fields documented for its
// Kind carry meaning; the rest stay zero.
type Op struct {
	Kind Kind

	W, H int // BeginFrame: viewport

	Rect  [4]int     // Scissor, ClearRect: x, y, w, h
	Box   [4]float32 // Image: x, y, w, h
	Pos   [2]float32 // Text: baseline x, y
	Color [4]float32 // ClearRect, Text

	Coords [][2]float32 // Triangles, Lines, Points: positions
	Colors [][4]float32 // Triangles, Lines, Points: per-position RGBA

	Size   float32     // Points radius size, Text font size
	Family string      // Font: CSS family list
	Flags  int         // Font flags, Image flags, Mesh flags
	Alpha  float32     // Image: opacity
	Src    *[4]float32 // Image: source rect, copied
	Pixmap gpu.Pixmap  // Image: pixmap snapshot, copied
	Text   string      // Text: the string

	MeshVerts   []gpu.MeshVertex
	MeshIndices []uint32
	MeshTexture *gpu.Texture // borrowed, unlike pixmap snapshots
	MeshOffset  [2]float32
}
