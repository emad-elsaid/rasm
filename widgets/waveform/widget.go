// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveform displays seekable audio sample envelopes.
package waveform

import (
	"cmp"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Waveform displays one audio channel with an optional playhead.
type Waveform struct {
	rasm.Base

	Samples []float32 // Init copies and clears this input. Use SetSamples to replace the channel.
	Color   colors.Color
	OnSeek  func(float64)

	channel      []float32
	cursor       float64
	peaks        [][2]float32
	width, first int
	lastX        int
}

// Init binds the waveform at its final address.
func (w *Waveform) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)

	w.cursor = math.NaN()
	w.SetSamples(w.Samples)

	w.Samples = nil
}

// WidgetInfo enables captured scrubbing across the full clip.
func (*Waveform) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "waveform", A11yRole: a11y.RoleSlider, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// LayoutWidget reserves sixteen by four layout units.
func (w *Waveform) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(w)

		return 0, 0
	}

	return 16 * rd.LayoutUnit(), 4 * rd.LayoutUnit()
}

// SetSamples copies the channel, clipping to [-1,1] and replacing NaN with silence.
func (w *Waveform) SetSamples(samples []float32) {
	w.channel = make([]float32, len(samples))
	for i, v := range samples {
		if math.IsNaN(float64(v)) {
			v = 0
		}

		w.channel[i] = scalar.Clamp(v, -1, 1)
	}

	w.width = 0
	w.Invalidate()
}

// SetCursor moves the playhead without firing OnSeek; NaN hides it.
func (w *Waveform) SetCursor(fraction float64) {
	w.cursor = max(0, min(1, fraction))
	w.Invalidate()
}

// Cursor returns the normalized position or NaN when hidden.
func (w *Waveform) Cursor() float64 {
	return w.cursor
}

// Press seeks immediately to the pointer.
func (w *Waveform) Press(e *input.Event) int {
	return w.Drag(e)
}

// Drag maps the full clip width to [0,1], reaching 1 at or beyond the right edge.
func (w *Waveform) Drag(e *input.Event) int {
	w.lastX = e.X
	w.SetCursor(float64(float32(e.X)-w.LayoutRect.Xmin) / float64(max(1, w.LayoutRect.W())))

	if w.OnSeek != nil {
		w.OnSeek(w.cursor)
	}

	return 1
}

// Release includes any final pointer displacement in the seek.
func (w *Waveform) Release(e *input.Event) int {
	if e.X != w.lastX {
		return w.Drag(e)
	}

	return 1
}

// Draw plots visible peaks, a zero line and the playhead.
func (w *Waveform) Draw(rd *rasm.Renderer) {
	if w.W <= 0 || w.H <= 0 {
		return
	}

	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	x, y, width, height := float32(w.X), float32(w.Y), float32(w.W), float32(w.H)
	rd.Fill(x, y, width, height, [4]uint8{16, 26, 37, 255})
	rd.Fill(x, y+float32(w.H/2), width, 1, [4]uint8{61, 82, 96, 255})

	if w.H >= 32 {
		for _, i := range []int{1, 3} {
			rd.Fill(x, y+float32(w.H*i/4), width, 1, [4]uint8{31, 47, 60, 255})
		}
	}

	if len(w.channel) > 0 {
		w.trace(rd)
	}

	if !math.IsNaN(w.cursor) {
		pos := w.LayoutRect.Xmin + float32(w.cursor*float64(w.LayoutRect.W()))
		at := float32(min(w.X+w.W-1, scalar.IRound(pos)))
		rd.Fill(x, y, at-x, height, [4]uint8{104, 195, 250, 25})
		rd.Fill(at, y, 1, height, [4]uint8{255, 200, 99, 255})
	}
}

func (w *Waveform) trace(rd *rasm.Renderer) {
	first, last := max(0, rd.Clip.Min.X-w.X-1), min(w.W, rd.Clip.Max.X-w.X)
	if first >= last {
		return
	}

	if w.width != w.W || w.first != first || len(w.peaks) != last-first {
		w.envelope(first, last)
	}

	row := func(v float32) float32 {
		return float32(w.Y + int((1-v)*float32(w.H-1)/2+0.5))
	}

	tint := cmp.Or(w.Color, colors.ARGB(0xff51d0ca))

	var prev float32

	for i, p := range w.peaks {
		x := float32(w.X + first + i)
		top, bottom := row(p[1]), row(p[0])
		rd.FillF(x, top, 1, bottom-top+1, tint)

		if i > 0 && len(w.channel) <= w.W && prev != top {
			rd.R.Line(x-0.5, prev+0.5, x+0.5, top+0.5, 1, tint)
		}

		prev = bottom
	}
}

func (w *Waveform) envelope(first, last int) {
	w.first, w.width = first, w.W
	w.peaks = slices.Grow(w.peaks[:0], last-first)[:last-first]

	index := func(x int) int {
		return int(int64(x) * int64(len(w.channel)) / int64(w.W))
	}

	for i := range w.peaks {
		if len(w.channel) < w.W {
			at := float64(first+i) * float64(len(w.channel)-1) / float64(w.W-1)
			j := int(at)
			a, b := w.channel[j], w.channel[min(j+1, len(w.channel)-1)]
			v := a + (b-a)*float32(at-float64(j))

			w.peaks[i] = [2]float32{v, v}

			continue
		}

		start, end := index(first+i), index(first+i+1)

		lo, hi := w.channel[start], w.channel[start]
		for _, v := range w.channel[start+1 : end] {
			lo, hi = min(lo, v), max(hi, v)
		}

		w.peaks[i] = [2]float32{lo, hi}
	}
}
