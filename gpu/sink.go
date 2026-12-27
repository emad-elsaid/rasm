// SPDX-License-Identifier: GPL-3.0-or-later

// Sink coordinates use model space and colors use straight RGBA components in [0, 1].

package gpu

import "github.com/emad-elsaid/rasm/text"

// Sink receives the toolkit's immediate-mode primitives.
type Sink interface {
	BeginFrame(viewportW, viewportH int)
	Scissor(x, y, w, h int)
	ClearRect(x, y, w, h int, rgba [4]float32)
	Triangles(coords [][2]float32, colors [][4]float32)
	Lines(coords [][2]float32, colors [][4]float32)
	Points(coords [][2]float32, colors [][4]float32, size float32)
	Font(family string, flags int)
	MeasureText(family string, flags int, size float32, s string) (float32, bool)
	Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int)
	Text(x, y float32, s string, size float32, rgba [4]float32)
	Mesh(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32)
	EndFrame() error
}

type alphaSink interface {
	SetAlpha(on bool)
}

type textResourceSink interface {
	SetTextResources(resources *text.Resources)
}

var _ Sink = (*FuncSink)(nil)
