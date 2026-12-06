// Package core is Blender's blenlib: the subset the kit uses.
// Faithful port of upstream core/include/BLI_rect.h, core/intern/rct.c
// and the rect types from DNA_vec_types.h.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import "math"

// Rcti is an int rectangle, Blender's rcti.
type Rcti struct {
	Xmin, Xmax, Ymin, Ymax int
}

// Rctf is a float rectangle, Blender's rctf.
type Rctf struct {
	Xmin, Xmax, Ymin, Ymax float32
}

// NewRcti is BLI_rcti_init: it sanitizes its input.
func NewRcti(xmin, xmax, ymin, ymax int) Rcti {
	r := Rcti{xmin, xmax, ymin, ymax}
	r.Sanitize()
	return r
}

// NewRctf is BLI_rctf_init: it sanitizes its input.
func NewRctf(xmin, xmax, ymin, ymax float32) Rctf {
	r := Rctf{xmin, xmax, ymin, ymax}
	r.Sanitize()
	return r
}

// InitMinmaxRcti is BLI_rcti_init_minmax: an empty rect that grows.
func InitMinmaxRcti() Rcti {
	return Rcti{Xmin: math.MaxInt32, Ymin: math.MaxInt32, Xmax: math.MinInt32, Ymax: math.MinInt32}
}

// InitMinmaxRctf is BLI_rctf_init_minmax.
func InitMinmaxRctf() Rctf {
	return Rctf{Xmin: math.MaxFloat32, Ymin: math.MaxFloat32, Xmax: -math.MaxFloat32, Ymax: -math.MaxFloat32}
}

// IsValid reports xmin <= xmax and ymin <= ymax (BLI_rcti_is_valid).
func (r Rcti) IsValid() bool { return r.Xmin <= r.Xmax && r.Ymin <= r.Ymax }

// IsValid reports xmin <= xmax and ymin <= ymax (BLI_rctf_is_valid).
func (r Rctf) IsValid() bool { return r.Xmin <= r.Xmax && r.Ymin <= r.Ymax }

// IsEmpty reports a zero or negative width or height (BLI_rcti_is_empty).
func (r Rcti) IsEmpty() bool { return r.Xmax <= r.Xmin || r.Ymax <= r.Ymin }

// IsEmpty reports a zero or negative width or height (BLI_rctf_is_empty).
func (r Rctf) IsEmpty() bool { return r.Xmax <= r.Xmin || r.Ymax <= r.Ymin }

// Sanitize swaps inverted bounds (BLI_rcti_sanitize).
func (r *Rcti) Sanitize() {
	if r.Xmin > r.Xmax {
		r.Xmin, r.Xmax = r.Xmax, r.Xmin
	}
	if r.Ymin > r.Ymax {
		r.Ymin, r.Ymax = r.Ymax, r.Ymin
	}
}

// Sanitize swaps inverted bounds (BLI_rctf_sanitize).
func (r *Rctf) Sanitize() {
	if r.Xmin > r.Xmax {
		r.Xmin, r.Xmax = r.Xmax, r.Xmin
	}
	if r.Ymin > r.Ymax {
		r.Ymin, r.Ymax = r.Ymax, r.Ymin
	}
}

// SizeX is the rect's width (BLI_rcti_size_x).
func (r Rcti) SizeX() int { return r.Xmax - r.Xmin }

// SizeY is the rect's height (BLI_rcti_size_y).
func (r Rcti) SizeY() int { return r.Ymax - r.Ymin }

// SizeX is the rect's width (BLI_rctf_size_x).
func (r Rctf) SizeX() float32 { return r.Xmax - r.Xmin }

// SizeY is the rect's height (BLI_rctf_size_y).
func (r Rctf) SizeY() float32 { return r.Ymax - r.Ymin }

// CentX is the int center (BLI_rcti_cent_x).
func (r Rcti) CentX() int { return (r.Xmin + r.Xmax) / 2 }

// CentY is the int center (BLI_rcti_cent_y).
func (r Rcti) CentY() int { return (r.Ymin + r.Ymax) / 2 }

// CentXFl is the float center (BLI_rcti_cent_x_fl).
func (r Rcti) CentXFl() float32 { return float32(r.Xmin+r.Xmax) / 2 }

// CentYFl is the float center (BLI_rcti_cent_y_fl).
func (r Rcti) CentYFl() float32 { return float32(r.Ymin+r.Ymax) / 2 }

// IsectX reports x within [xmin, xmax] (BLI_rcti_isect_x).
func (r Rcti) IsectX(x int) bool { return x >= r.Xmin && x <= r.Xmax }

// IsectY reports y within [ymin, ymax] (BLI_rcti_isect_y).
func (r Rcti) IsectY(y int) bool { return y >= r.Ymin && y <= r.Ymax }

// IsectPt reports the point inside (BLI_rcti_isect_pt).
func (r Rcti) IsectPt(x, y int) bool { return r.IsectX(x) && r.IsectY(y) }

// IsectPt reports the point inside (BLI_rctf_isect_pt).
func (r Rctf) IsectPt(x, y float32) bool {
	return x >= r.Xmin && x <= r.Xmax && y >= r.Ymin && y <= r.Ymax
}

// Isect intersects two rects; ok is false when they do not touch
// (BLI_rcti_isect).
func (r Rcti) Isect(other Rcti) (dest Rcti, ok bool) {
	xmin, xmax := max(r.Xmin, other.Xmin), min(r.Xmax, other.Xmax)
	ymin, ymax := max(r.Ymin, other.Ymin), min(r.Ymax, other.Ymax)
	if xmax >= xmin && ymax >= ymin {
		return Rcti{xmin, xmax, ymin, ymax}, true
	}
	return Rcti{}, false
}

// Isect intersects two rects; ok is false when they do not touch
// (BLI_rctf_isect).
func (r Rctf) Isect(other Rctf) (dest Rctf, ok bool) {
	xmin, xmax := fmax(r.Xmin, other.Xmin), fmin(r.Xmax, other.Xmax)
	ymin, ymax := fmax(r.Ymin, other.Ymin), fmin(r.Ymax, other.Ymax)
	if xmax >= xmin && ymax >= ymin {
		return Rctf{xmin, xmax, ymin, ymax}, true
	}
	return Rctf{}, false
}

// Translate moves the rect (BLI_rcti_translate).
func (r *Rcti) Translate(x, y int) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

// Translate moves the rect (BLI_rctf_translate).
func (r *Rctf) Translate(x, y float32) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

// Resize changes width and height around the center (BLI_rcti_resize).
func (r *Rcti) Resize(x, y int) {
	r.Xmin = r.CentX() - x/2
	r.Ymin = r.CentY() - y/2
	r.Xmax = r.Xmin + x
	r.Ymax = r.Ymin + y
}

// DoMinmax grows the rect to include a point (BLI_rcti_do_minmax_v).
func (r *Rcti) DoMinmax(x, y int) {
	r.Xmin = min(r.Xmin, x)
	r.Xmax = max(r.Xmax, x)
	r.Ymin = min(r.Ymin, y)
	r.Ymax = max(r.Ymax, y)
}

// Union grows the rect to include another (BLI_rcti_union).
func (r *Rcti) Union(other Rcti) {
	r.Xmin = min(r.Xmin, other.Xmin)
	r.Xmax = max(r.Xmax, other.Xmax)
	r.Ymin = min(r.Ymin, other.Ymin)
	r.Ymax = max(r.Ymax, other.Ymax)
}

// Union grows the rect to include another (BLI_rctf_union).
func (r *Rctf) Union(other Rctf) {
	// if-forms as the C: a NaN bound keeps the first operand
	if r.Xmin > other.Xmin {
		r.Xmin = other.Xmin
	}
	if r.Xmax < other.Xmax {
		r.Xmax = other.Xmax
	}
	if r.Ymin > other.Ymin {
		r.Ymin = other.Ymin
	}
	if r.Ymax < other.Ymax {
		r.Ymax = other.Ymax
	}
}

// isectSegmentsFl reports whether two segments share a point; co-linear
// counts as intersecting, as upstream (rct.c).
func isectSegmentsFl(v1, v2, v3, v4 [2]float32) bool {
	div := float64((v2[0]-v1[0])*(v4[1]-v3[1]) - (v2[1]-v1[1])*(v4[0]-v3[0]))
	if div == 0 {
		return true
	}
	lambda := float64((v1[1]-v3[1])*(v4[0]-v3[0])-(v1[0]-v3[0])*(v4[1]-v3[1])) / div
	mu := float64((v1[1]-v3[1])*(v2[0]-v1[0])-(v1[0]-v3[0])*(v2[1]-v1[1])) / div
	return lambda >= 0 && lambda <= 1 && mu >= 0 && mu <= 1
}

// IsectSegment reports whether the segment crosses the rect
// (BLI_rctf_isect_segment).
func (r Rctf) IsectSegment(s1, s2 [2]float32) bool {
	// both points on one outside edge: cannot intersect
	if s1[0] < r.Xmin && s2[0] < r.Xmin {
		return false
	}
	if s1[0] > r.Xmax && s2[0] > r.Xmax {
		return false
	}
	if s1[1] < r.Ymin && s2[1] < r.Ymin {
		return false
	}
	if s1[1] > r.Ymax && s2[1] > r.Ymax {
		return false
	}
	// either point inside: definitely intersects
	if r.IsectPt(s1[0], s1[1]) || r.IsectPt(s2[0], s2[1]) {
		return true
	}
	// both outside but the segment may cross a diagonal
	if isectSegmentsFl(s1, s2, [2]float32{r.Xmin, r.Ymin}, [2]float32{r.Xmax, r.Ymax}) {
		return true
	}
	return isectSegmentsFl(s1, s2, [2]float32{r.Xmin, r.Ymax}, [2]float32{r.Xmax, r.Ymin})
}

func fmax(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func fmin(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
