// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Rect holds continuous layout bounds with exclusive maximum edges.
type Rect struct {
	Xmin, Ymin, Xmax, Ymax float32
}

// R returns the layout bounds at (x, y) with the given dimensions.
func R(x, y, w, h float32) Rect {
	return Rect{x, y, x + w, y + h}
}

// Pixels returns pixel bounds at (x, y) with the given dimensions.
func Pixels(x, y, w, h int) image.Rectangle {
	return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}
}

// NewRect orders the layout endpoints independently on each axis.
func NewRect(xmin, ymin, xmax, ymax float32) Rect {
	r := Rect{xmin, ymin, xmax, ymax}
	r.Sanitize()

	return r
}

// Snap rounds shared edges once, preserving adjacency.
func (r Rect) Snap() image.Rectangle {
	return image.Rectangle{
		Min: image.Pt(scalar.IRound(r.Xmin), scalar.IRound(r.Ymin)),
		Max: image.Pt(scalar.IRound(r.Xmax), scalar.IRound(r.Ymax)),
	}
}

// W returns the width in pixels.
func (r Rect) W() float32 {
	return r.Xmax - r.Xmin
}

// H returns the height in pixels.
func (r Rect) H() float32 {
	return r.Ymax - r.Ymin
}

// Inside reports whether the point lies within the rectangle, excluding the maximum edges.
func (r Rect) Inside(x, y float32) bool {
	return x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax
}

// Sanitize swaps reversed endpoints independently on each axis.
func (r *Rect) Sanitize() {
	if r.Xmin > r.Xmax {
		r.Xmin, r.Xmax = r.Xmax, r.Xmin
	}

	if r.Ymin > r.Ymax {
		r.Ymin, r.Ymax = r.Ymax, r.Ymin
	}
}

// IsValid reports whether both axes are ordered, allowing zero width or height.
func (r Rect) IsValid() bool {
	return r.Xmin <= r.Xmax && r.Ymin <= r.Ymax
}

// IsEmpty reports whether either dimension is zero or negative.
func (r Rect) IsEmpty() bool {
	return r.Xmax <= r.Xmin || r.Ymax <= r.Ymin
}

// Isect returns the intersection, counting a shared edge or corner as a hit.
func (r Rect) Isect(other Rect) (Rect, bool) {
	out := Rect{
		Xmin: max(r.Xmin, other.Xmin), Ymin: max(r.Ymin, other.Ymin),
		Xmax: min(r.Xmax, other.Xmax), Ymax: min(r.Ymax, other.Ymax),
	}
	if out.Xmax < out.Xmin || out.Ymax < out.Ymin {
		return Rect{}, false
	}

	return out, true
}

// IsectPt includes points on all four edges.
func (r Rect) IsectPt(x, y float32) bool {
	return x >= r.Xmin && x <= r.Xmax && y >= r.Ymin && y <= r.Ymax
}

// Union grows r to include other.
func (r *Rect) Union(other Rect) {
	r.Xmin = min(r.Xmin, other.Xmin)
	r.Ymin = min(r.Ymin, other.Ymin)
	r.Xmax = max(r.Xmax, other.Xmax)
	r.Ymax = max(r.Ymax, other.Ymax)
}

// SizeX returns the horizontal extent, equivalent to W.
func (r Rect) SizeX() float32 {
	return r.W()
}

// SizeY returns the vertical extent, equivalent to H.
func (r Rect) SizeY() float32 {
	return r.H()
}

// Translate shifts both corners by the given offsets.
func (r *Rect) Translate(x, y float32) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

// CentX returns the horizontal midpoint.
func (r Rect) CentX() float32 {
	return (r.Xmin + r.Xmax) / 2
}

// CentY returns the vertical midpoint.
func (r Rect) CentY() float32 {
	return (r.Ymin + r.Ymax) / 2
}

// Resize sets width x and height y around the current center.
func (r *Rect) Resize(x, y float32) {
	r.Xmin = r.CentX() - x/2
	r.Ymin = r.CentY() - y/2
	r.Xmax = r.Xmin + x
	r.Ymax = r.Ymin + y
}
