// SPDX-License-Identifier: GPL-3.0-or-later

// Package software owns CPU pixel storage and tile damage tracking.
package software

import "slices"

const (
	tileW = 64
	tileH = 32
)

// Frame shares lazy software pixels between a raster and its clipped views.
type Frame struct {
	w, h      int
	pix, prev []uint32
}

// New creates an empty frame, reusing suitably sized buffers from the previous frame.
func New(w, h int, old *Frame) *Frame {
	n := w * h
	if old == nil || cap(old.pix) < n || cap(old.pix) > 2*n {
		return &Frame{w: w, h: h}
	}

	clear(old.pix[:n])

	return &Frame{w: w, h: h, pix: old.pix, prev: old.prev}
}

// Pixels returns packed top-down pixels, allocating on first access.
func (f *Frame) Pixels() []uint32 {
	n := f.w * f.h
	if f.pix == nil {
		f.pix = make([]uint32, n+n/8) // Leave room for drag resizing.
	}

	return f.pix[:n]
}

// Damage updates the previous frame for tiles intersecting the clipped bounds.
func (f *Frame) Damage(dst [][4]int, full bool, x0, y0, x1, y1 int) [][4]int {
	if full || f.prev == nil {
		pixels := f.Pixels()
		if f.prev == nil {
			f.prev = make([]uint32, cap(pixels))
		}

		copy(f.prev, pixels)

		return append(dst, [4]int{0, 0, f.w, f.h})
	}

	for ty := y0 / tileH * tileH; ty < y1; ty += tileH {
		th := min(tileH, f.h-ty)
		runX := -1

		for tx := x0 / tileW * tileW; tx < x1+tileW; tx += tileW {
			dirty := tx < x1 && f.tileChanged(tx, ty, th)
			if dirty && runX < 0 {
				runX = tx
			} else if !dirty && runX >= 0 {
				end := min(tx, f.w)

				dst = merge(dst, runX, ty, end-runX, th)

				for y := ty; y < ty+th; y++ {
					o := y*f.w + runX
					copy(f.prev[o:o+end-runX], f.pix[o:o+end-runX])
				}

				runX = -1
			}
		}
	}

	return dst
}

func (f *Frame) tileChanged(tx, ty, th int) bool {
	tw := min(tileW, f.w-tx)
	for y := ty; y < ty+th; y++ {
		o := y*f.w + tx
		if tw == tileW {
			// Array equality uses the runtime's bulk comparison for complete tile rows.
			if *(*[tileW]uint32)(f.pix[o:]) != *(*[tileW]uint32)(f.prev[o:]) {
				return true
			}
		} else if !slices.Equal(f.pix[o:o+tw], f.prev[o:o+tw]) {
			return true
		}
	}

	return false
}

func merge(dst [][4]int, x, y, w, h int) [][4]int {
	if n := len(dst); n > 0 {
		last := &dst[n-1]
		if last[0] == x && last[2] == w && last[1]+last[3] == y {
			last[3] += h

			return dst
		}
	}

	return append(dst, [4]int{x, y, w, h})
}
