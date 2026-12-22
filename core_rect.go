// SPDX-License-Identifier: GPL-3.0-or-later

// Rect geometry helpers.

package rasm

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
