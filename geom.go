// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// Geom stores a widget's requested size and clipping rectangle.
type Geom struct {
	Reqw, Reqh float32
	HasClip    bool
	Clip       image.Rectangle
}

func (g *Geom) clip(r image.Rectangle) image.Rectangle {
	if g != nil && g.HasClip {
		return r.Intersect(g.Clip)
	}

	return r
}
