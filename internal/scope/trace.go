// SPDX-License-Identifier: GPL-3.0-or-later

// Package scope accumulates video samples into density plots.
package scope

import (
	"image"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Luma returns full-range Rec. 709 luma for nonlinear RGB components.
func Luma(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// Scan visits visible pixels with normalized column and straight RGB values.
func Scan(src image.Image, visit func(x, r, g, b float64)) {
	if src == nil {
		return
	}

	bounds := src.Bounds()
	if _, ok := src.(*image.Uniform); ok {
		bounds = image.Rect(0, 0, side, 1)
	}

	rgba, _ := src.(*image.RGBA)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var r, g, b, a uint32

			if rgba != nil {
				r, g, b, a = rgba.RGBAAt(x, y).RGBA()
			} else {
				r, g, b, a = src.At(x, y).RGBA()
			}

			if a == 0 {
				continue
			}

			col := (float64(x-bounds.Min.X) + 0.5) / float64(bounds.Dx())
			scale := 1 / float64(a)
			visit(col, float64(r)*scale, float64(g)*scale, float64(b)*scale)
		}
	}
}

const side = 257

// Trace bins normalized coordinates and caches their logarithmic density image.
type Trace struct {
	hits []uint32
	peak uint32
	plot *gpu.Pixmap
}

// Reset prepares the trace for a replacement frame.
func (t *Trace) Reset() {
	clear(t.hits)

	t.peak = 0
	t.plot = nil
}

// Add counts a point measured from the top left of the plot.
func (t *Trace) Add(x, y float64) {
	if t.hits == nil {
		t.hits = make([]uint32, side*side)
	}

	col := int(max(0, min(1, x))*(side-1) + 0.5)
	row := int(max(0, min(1, y))*(side-1) + 0.5)
	i := row*side + col
	t.hits[i]++

	t.peak = max(t.peak, t.hits[i])
}

// Draw composites the density in the supplied phosphor color.
func (t *Trace) Draw(rd *rasm.Renderer, area image.Rectangle, tint [3]uint8) {
	if t.peak == 0 || area.Empty() {
		return
	}

	if t.plot == nil {
		t.plot = t.raster(tint)
	}

	rd.R.DrawImage(float32(area.Min.X), float32(area.Min.Y), float32(area.Dx()), float32(area.Dy()), t.plot, nil, 1, 0)
}

func (t *Trace) raster(tint [3]uint8) *gpu.Pixmap {
	pixels := make([]uint32, len(t.hits))
	scale := 155 / math.Log1p(float64(t.peak))

	stamp := func(i int, a uint32) {
		r, g, b := uint32(tint[0])*a/255, uint32(tint[1])*a/255, uint32(tint[2])*a/255

		pixels[i] = max(pixels[i], a<<24|r<<16|g<<8|b)
	}
	for i, n := range t.hits {
		if n == 0 {
			continue
		}

		a := uint32(100 + math.Log1p(float64(n))*scale + 0.5)
		stamp(i, a)

		x, y := i%side, i/side
		for row := max(0, y-1); row <= min(side-1, y+1); row++ {
			for col := max(0, x-1); col <= min(side-1, x+1); col++ {
				stamp(row*side+col, a/3)
			}
		}
	}

	return &gpu.Pixmap{W: side, H: side, PX: pixels, Key: gpu.NewPixmapKey()}
}
