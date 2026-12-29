// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// Bounds pairs exact window coordinates with the pixel edges used for painting and input.
type Bounds struct {
	LayoutRect     Rect
	X, Y, W, H     int
	Corners, Reach int
}

func snappedBounds(r Rect, corners, reach int) Bounds {
	p := r.Snap()

	return Bounds{r, p.Min.X, p.Min.Y, p.Dx(), p.Dy(), corners, reach}
}

// Pixels returns the snapped rectangle.
func (b Bounds) Pixels() image.Rectangle {
	return Pixels(b.X, b.Y, b.W, b.H)
}

func (b Bounds) translated(dx, dy int) Bounds {
	b.X += dx
	b.Y += dy
	b.LayoutRect.Translate(float32(dx), float32(dy))

	return b
}
