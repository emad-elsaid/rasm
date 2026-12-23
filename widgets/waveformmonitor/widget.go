// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveformmonitor displays video levels by horizontal picture position.
package waveformmonitor

import (
	"image"
	"math"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// WaveformMonitor shows Rec. 709 luma or an RGB parade on a percentage scale.
type WaveformMonitor struct {
	rasm.Base
	traces []Trace
}

// New analyzes a frame or displays an empty graticule for nil.
func New(frame image.Image, o Opt) *WaveformMonitor {
	channels := 1
	if o.Parade {
		channels = 3
	}

	w := &WaveformMonitor{traces: make([]Trace, channels)}
	rasm.InitBase(w)
	o.Apply(w)
	w.SetImage(frame)

	return w
}

// WidgetInfo exposes the monitor as a read-only image.
func (*WaveformMonitor) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "waveformmonitor", A11yRole: rasm.RoleImage}
}

// SetImage replaces the level distribution without retaining the source.
func (w *WaveformMonitor) SetImage(frame image.Image) {
	for i := range w.traces {
		w.traces[i].Reset()
	}

	Scan(frame, func(x, r, g, b float64) {
		if len(w.traces) == 1 {
			w.traces[0].Add(x, 1-Luma(r, g, b))

			return
		}

		w.traces[0].Add(x, 1-r)
		w.traces[1].Add(x, 1-g)
		w.traces[2].Add(x, 1-b)
	})
	w.Invalidate()
}

// Measure reserves sixteen by nine layout units.
func (*WaveformMonitor) Measure(rd *rasm.Renderer) (float32, float32) {
	return 16 * rd.LayoutUnit(), 9 * rd.LayoutUnit()
}

// Draw overlays the traces on a full-range graticule from black to white.
func (w *WaveformMonitor) Draw(rd *rasm.Renderer) {
	if w.W <= 0 || w.H <= 0 {
		return
	}

	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), [4]uint8{13, 20, 28, 255})

	plot := w.graticule(rd)

	n := len(w.traces)
	for i := range w.traces {
		left, right := plot.Min.X+plot.Dx()*i/n, plot.Min.X+plot.Dx()*(i+1)/n
		tint := [3]uint8{138, 255, 201}

		if n == 3 {
			tint = [3][3]uint8{{255, 105, 110}, {88, 255, 147}, {110, 164, 255}}[i]
		}

		for j := range 4 {
			x := left + (right-left)*j/4
			alpha := uint8(36)

			if j == 0 {
				alpha = 95
			}

			rd.Fill(float32(x), float32(plot.Min.Y), 1, float32(plot.Dy()), [4]uint8{181, 208, 224, alpha})
		}

		w.traces[i].Draw(rd, rasm.Pixels(left, plot.Min.Y, right-left, plot.Dy()), tint)
	}
}

func (w *WaveformMonitor) graticule(rd *rasm.Renderer) image.Rectangle {
	u := rd.Unit()
	margin, pad := 0, 0

	if w.W >= 6*u && w.H >= 5*u {
		margin, pad = 2*u, u/2
	}

	area := rasm.Pixels(w.X+margin, w.Y+pad, w.W-margin, w.H-2*pad)
	for i := range 11 {
		y := area.Min.Y + (area.Dy()-1)*i/10
		col := [4]uint8{53, 69, 81, 255}

		if i%5 == 0 {
			col = [4]uint8{97, 119, 130, 255}
		}

		rd.Fill(float32(area.Min.X), float32(y), float32(area.Dx()), 1, col)

		if margin > 0 && (i%2 == 0 || area.Dy() >= 10*u) {
			label := rasm.Pixels(w.X, y-u/2, margin, u)
			rd.TextIn(label, strconv.Itoa(100-10*i), [4]uint8{170, 192, 203, 255}, rasm.AlignCenter, false)
		}
	}

	return area
}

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
