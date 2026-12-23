// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Rect uses screen coordinates with y increasing downward and exclusive maximum edges.
type Rect struct {
	Xmin, Ymin, Xmax, Ymax int
}

// R returns the rectangle from (x, y) up to but excluding (x+w, y+h).
func R(x, y, w, h int) Rect {
	return Rect{x, y, x + w, y + h}
}

// NewRect orders the endpoints independently on each axis.
func NewRect(xmin, ymin, xmax, ymax int) Rect {
	r := Rect{Xmin: xmin, Ymin: ymin, Xmax: xmax, Ymax: ymax}
	r.Sanitize()

	return r
}

// NewRct constructs a rectangle from the x range followed by the y range.
func NewRct(xmin, xmax, ymin, ymax int) Rect {
	return NewRect(xmin, ymin, xmax, ymax)
}

// W returns the width in pixels.
func (r Rect) W() int {
	return r.Xmax - r.Xmin
}

// H returns the height in pixels.
func (r Rect) H() int {
	return r.Ymax - r.Ymin
}

// Inside reports whether the point lies within the rectangle, excluding the maximum edges.
func (r Rect) Inside(x, y int) bool {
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
func (r Rect) IsectPt(x, y int) bool {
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
func (r Rect) SizeX() int {
	return r.W()
}

// SizeY returns the vertical extent, equivalent to H.
func (r Rect) SizeY() int {
	return r.H()
}

// Translate shifts both corners by the given offsets.
func (r *Rect) Translate(x, y int) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

// CentX returns the horizontal midpoint truncated toward zero.
func (r Rect) CentX() int {
	return (r.Xmin + r.Xmax) / 2
}

// CentY returns the vertical midpoint truncated toward zero.
func (r Rect) CentY() int {
	return (r.Ymin + r.Ymax) / 2
}

// Resize sets width x and height y around the current integer center.
func (r *Rect) Resize(x, y int) {
	r.Xmin = r.CentX() - x/2
	r.Ymin = r.CentY() - y/2
	r.Xmax = r.Xmin + x
	r.Ymax = r.Ymin + y
}

// rectOverlap excludes rectangles that only touch at their edges.
func rectOverlap(a, b Rect) bool {
	return a.Xmin < b.Xmax && b.Xmin < a.Xmax && a.Ymin < b.Ymax && b.Ymin < a.Ymax
}

func rectUnion(a, b Rect) Rect {
	if b.Xmin < a.Xmin {
		a.Xmin = b.Xmin
	}

	if b.Ymin < a.Ymin {
		a.Ymin = b.Ymin
	}

	if b.Xmax > a.Xmax {
		a.Xmax = b.Xmax
	}

	if b.Ymax > a.Ymax {
		a.Ymax = b.Ymax
	}

	return a
}
