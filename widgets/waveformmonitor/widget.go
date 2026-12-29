// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveformmonitor displays video levels by horizontal picture position.
package waveformmonitor

import (
	"image"
	"image/color"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scope"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// WaveformMonitor shows Rec. 709 luma or an RGB parade on a percentage scale.
type WaveformMonitor struct {
	rasm.Base

	Parade bool        // SetImage analyzes RGB instead of luma.
	Input  image.Image // Init samples and releases this frame.

	caption text.Text
	traces  []scope.Trace
}

// Init binds the monitor at its final address.
func (w *WaveformMonitor) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()
	w.SetImage(w.Input)

	w.Input = nil
}

// ChildCount reports the number of inline controls.
func (*WaveformMonitor) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *WaveformMonitor) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// Metadata exposes the monitor as a read-only image.
func (*WaveformMonitor) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "waveformmonitor", A11yRole: a11y.RoleImage}
}

// SetImage replaces the level distribution without retaining the source.
func (w *WaveformMonitor) SetImage(frame image.Image) {
	channels := 1
	if w.Parade {
		channels = 3
	}

	if len(w.traces) != channels {
		w.traces = make([]scope.Trace, channels)
	}

	for i := range w.traces {
		w.traces[i].Reset()
	}

	scope.Scan(frame, func(x, r, g, b float64) {
		if channels == 1 {
			w.traces[0].Add(x, 1-scope.Luma(r, g, b))

			return
		}

		w.traces[0].Add(x, 1-r)
		w.traces[1].Add(x, 1-g)
		w.traces[2].Add(x, 1-b)
	})
	w.Invalidate()
}

// Layout reserves sixteen by nine layout units.
func (w *WaveformMonitor) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 16 * rd.LayoutUnit(), 9 * rd.LayoutUnit()
}

// DrawTree overlays the traces on a full-range graticule from black to white.
func (w *WaveformMonitor) DrawTree(rd *rasm.Renderer) {
	if rd.Bounds.W <= 0 || rd.Bounds.H <= 0 {
		return
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)

	defer rd.ClipPop()

	rd.Fill(
		float32(rd.Bounds.X),
		float32(rd.Bounds.Y),
		float32(rd.Bounds.W),
		float32(rd.Bounds.H),
		color.NRGBA{13, 20, 28, 255},
	)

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

			rd.Fill(float32(x), float32(plot.Min.Y), 1, float32(plot.Dy()), color.NRGBA{181, 208, 224, alpha})
		}

		w.traces[i].Draw(rd, rasm.Pixels(left, plot.Min.Y, right-left, plot.Dy()), tint)
	}
}

func (w *WaveformMonitor) graticule(rd *rasm.Renderer) image.Rectangle {
	u := rd.Unit()
	margin, pad := 0, 0

	if rd.Bounds.W >= 6*u && rd.Bounds.H >= 5*u {
		margin, pad = 2*u, u/2
	}

	area := rasm.Pixels(rd.Bounds.X+margin, rd.Bounds.Y+pad, rd.Bounds.W-margin, rd.Bounds.H-2*pad)
	for i := range 11 {
		y := area.Min.Y + (area.Dy()-1)*i/10
		col := color.NRGBA{53, 69, 81, 255}

		if i%5 == 0 {
			col = color.NRGBA{97, 119, 130, 255}
		}

		rd.Fill(float32(area.Min.X), float32(y), float32(area.Dx()), 1, col)

		if margin > 0 && (i%2 == 0 || area.Dy() >= 10*u) {
			label := rasm.Pixels(rd.Bounds.X, y-u/2, margin, u)
			w.caption.Paint(
				rd,
				label,
				strconv.Itoa(100-10*i),
				color.NRGBA{170, 192, 203, 255},
				rasm.AlignCenter,
				rd.Pad(),
			)
		}
	}

	return area
}
