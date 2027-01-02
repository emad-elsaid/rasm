// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveformmonitor displays video levels by horizontal picture position.
package waveformmonitor

import (
	"image"
	"image/color"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/scalar"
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
			w.traces[0].Add(x, 1-colors.Luma(r, g, b))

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
	if w.W <= 0 || w.H <= 0 {
		return
	}

	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), color.NRGBA{13, 20, 28, 255})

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

	if w.W >= 6*u && w.H >= 5*u {
		margin, pad = 2*u, u/2
	}

	labelHeight := u
	labelsFit := true

	if margin > 0 {
		restore := w.caption.UseScale(rd)

		labelHeight = max(u, int(scalar.Ceil(rd.FontSize())))

		width := int(scalar.Ceil(w.caption.Width(rd, "100")))

		restore()

		labelsFit = width <= w.W-u && labelHeight <= w.H-2*u

		if labelsFit {
			margin = max(margin, width)
			pad = max(pad, (labelHeight+1)/2)
		}
	}

	area := rasm.Pixels(w.X+margin, w.Y+pad, w.W-margin, w.H-2*pad)
	lastLabel := w.Y - labelHeight

	for i := range 11 {
		y := area.Min.Y + (area.Dy()-1)*i/10
		col := color.NRGBA{53, 69, 81, 255}

		if i%5 == 0 {
			col = color.NRGBA{97, 119, 130, 255}
		}

		rd.Fill(float32(area.Min.X), float32(y), float32(area.Dx()), 1, col)

		labelY := y - labelHeight/2
		fits := labelsFit && labelY >= lastLabel+labelHeight && labelY >= w.Y && labelY+labelHeight <= w.Y+w.H

		if margin > 0 && (i%2 == 0 || area.Dy() >= 10*u) && fits {
			label := rasm.Pixels(w.X, labelY, margin, labelHeight)
			w.caption.Paint(
				rd,
				label,
				strconv.Itoa(100-10*i),
				color.NRGBA{170, 192, 203, 255},
				rasm.AlignCenter,
				0,
			)

			lastLabel = labelY
		}
	}

	return area
}
