// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveformmonitor displays video levels by horizontal picture position.
package waveformmonitor

import (
	"image"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/colorplot"
)

// WaveformMonitor shows Rec. 709 luma or an RGB parade on a percentage scale.
type WaveformMonitor struct {
	rasm.Base
	traces []colorplot.Trace
}

// New analyzes a frame or displays an empty graticule for nil.
func New(frame image.Image, o Opt) *WaveformMonitor {
	channels := 1
	if o.Parade {
		channels = 3
	}

	w := &WaveformMonitor{traces: make([]colorplot.Trace, channels)}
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

	colorplot.Scan(frame, func(x, r, g, b float64) {
		if len(w.traces) == 1 {
			w.traces[0].Add(x, 1-colorplot.Luma(r, g, b))

			return
		}

		w.traces[0].Add(x, 1-r)
		w.traces[1].Add(x, 1-g)
		w.traces[2].Add(x, 1-b)
	})
	w.Invalidate()
}

// Measure reserves sixteen by nine layout units.
func (*WaveformMonitor) Measure(rd *rasm.Renderer) (int, int) {
	return 16 * rd.Unit(), 9 * rd.Unit()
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
		left, right := plot.Xmin+plot.W()*i/n, plot.Xmin+plot.W()*(i+1)/n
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

			rd.Fill(float32(x), float32(plot.Ymin), 1, float32(plot.H()), [4]uint8{181, 208, 224, alpha})
		}

		w.traces[i].Draw(rd, rasm.R(left, plot.Ymin, right-left, plot.H()), tint)
	}
}

func (w *WaveformMonitor) graticule(rd *rasm.Renderer) rasm.Rect {
	u := rd.Unit()
	margin, pad := 0, 0

	if w.W >= 6*u && w.H >= 5*u {
		margin, pad = 2*u, u/2
	}

	area := rasm.R(w.X+margin, w.Y+pad, w.W-margin, w.H-2*pad)
	for i := range 11 {
		y := area.Ymin + (area.H()-1)*i/10
		col := [4]uint8{53, 69, 81, 255}

		if i%5 == 0 {
			col = [4]uint8{97, 119, 130, 255}
		}

		rd.Fill(float32(area.Xmin), float32(y), float32(area.W()), 1, col)

		if margin > 0 && (i%2 == 0 || area.H() >= 10*u) {
			label := rasm.R(w.X, y-u/2, margin, u)
			rd.TextIn(label, strconv.Itoa(100-10*i), [4]uint8{170, 192, 203, 255}, rasm.AlignCenter, false)
		}
	}

	return area
}
