// Rect geometry helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Rect geometry, filling what Rect used to provide so the kit has
// one rectangle vocabulary.
func (r *Rect) Sanitize() {
	if r.Xmin > r.Xmax {
		r.Xmin, r.Xmax = r.Xmax, r.Xmin
	}
	if r.Ymin > r.Ymax {
		r.Ymin, r.Ymax = r.Ymax, r.Ymin
	}
}

func (r Rect) IsValid() bool {
	return r.Xmin <= r.Xmax && r.Ymin <= r.Ymax
}

func (r Rect) IsEmpty() bool {
	return r.Xmax <= r.Xmin || r.Ymax <= r.Ymin
}

// Isect is the intersection; ok is false when they do not overlap.
func (r Rect) Isect(other Rect) (Rect, bool) {
	out := Rect{Xmin: max(r.Xmin, other.Xmin), Ymin: max(r.Ymin, other.Ymin),
		Xmax: min(r.Xmax, other.Xmax), Ymax: min(r.Ymax, other.Ymax)}
	if out.Xmax < out.Xmin || out.Ymax < out.Ymin {
		return Rect{}, false
	}
	return out, true
}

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

// NewRect sanitizes its input, as BLI_rcti_init did.
func NewRect(xmin, ymin, xmax, ymax int) Rect {
	r := Rect{Xmin: xmin, Ymin: ymin, Xmax: xmax, Ymax: ymax}
	r.Sanitize()
	return r
}

func (r Rect) SizeX() int {
	return r.W()
}

func (r Rect) SizeY() int {
	return r.H()
}

func (r *Rect) Translate(x, y int) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

func (r Rect) CentX() int {
	return (r.Xmin + r.Xmax) / 2
}

func (r Rect) CentY() int {
	return (r.Ymin + r.Ymax) / 2
}

// Resize re-centers r around (x, y) as BLI_rcti_resize.
func (r *Rect) Resize(x, y int) {
	r.Xmin = r.CentX() - x/2
	r.Ymin = r.CentY() - y/2
	r.Xmax = r.Xmin + x
	r.Ymax = r.Ymin + y
}

// NewRct adapts the old NewRct(xmin, xmax, ymin, ymax) call shape.
func NewRct(xmin, xmax, ymin, ymax int) Rect {
	return NewRect(xmin, ymin, xmax, ymax)
}
