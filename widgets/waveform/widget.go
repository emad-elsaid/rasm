// SPDX-License-Identifier: GPL-3.0-or-later

// Package waveform displays seekable audio sample envelopes.
package waveform

import (
	"cmp"
	"image/color"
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
	Color   color.NRGBA
	OnSeek  func(float64)

	source *envelope
	cursor float64
	lastX  int
}

type envelope struct {
	channel      []float32
	width, first int
	peaks        [][2]float32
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

// Metadata enables captured scrubbing across the full clip.
func (*Waveform) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "waveform", A11yRole: a11y.RoleSlider, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Layout reserves sixteen by four layout units.
func (w *Waveform) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 16 * rd.LayoutUnit(), 4 * rd.LayoutUnit()
}

// SetSamples copies the channel, clipping to [-1,1] and replacing NaN with silence.
func (w *Waveform) SetSamples(samples []float32) {
	w.source = &envelope{channel: make([]float32, len(samples))}
	for i, v := range samples {
		if math.IsNaN(float64(v)) {
			v = 0
		}

		w.source.channel[i] = scalar.Clamp(v, -1, 1)
	}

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
	w.SetCursor(float64(float32(e.X)-w.Box().LayoutRect.Xmin) / float64(max(1, w.Box().LayoutRect.W())))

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
	if rd.Bounds.W <= 0 || rd.Bounds.H <= 0 {
		return
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)

	defer rd.ClipPop()

	x, y, width, height := float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H)
	rd.Fill(x, y, width, height, color.NRGBA{16, 26, 37, 255})
	rd.Fill(x, y+float32(rd.Bounds.H/2), width, 1, color.NRGBA{61, 82, 96, 255})

	if rd.Bounds.H >= 32 {
		for _, i := range []int{1, 3} {
			rd.Fill(x, y+float32(rd.Bounds.H*i/4), width, 1, color.NRGBA{31, 47, 60, 255})
		}
	}

	if len(w.source.channel) > 0 {
		w.trace(rd)
	}

	if !math.IsNaN(w.cursor) {
		pos := rd.Bounds.LayoutRect.Xmin + float32(w.cursor*float64(rd.Bounds.LayoutRect.W()))
		at := float32(min(rd.Bounds.X+rd.Bounds.W-1, scalar.IRound(pos)))
		rd.Fill(x, y, at-x, height, color.NRGBA{104, 195, 250, 25})
		rd.Fill(at, y, 1, height, color.NRGBA{255, 200, 99, 255})
	}
}

func (w *Waveform) trace(rd *rasm.Renderer) {
	b := rd.Bounds
	first, last := max(0, rd.Clip.Min.X-b.X-1), min(b.W, rd.Clip.Max.X-b.X)

	if first >= last {
		return
	}

	e := w.source
	if e.width != b.W || e.first != first || len(e.peaks) != last-first {
		e.sample(b.W, first, last)
	}

	row := func(v float32) float32 {
		return float32(b.Y + int((1-v)*float32(b.H-1)/2+0.5))
	}

	tint := colors.RGBA(cmp.Or(w.Color, colors.ARGB(0xff51d0ca)))

	var prev float32

	for i, p := range e.peaks {
		x := float32(b.X + first + i)
		top, bottom := row(p[1]), row(p[0])
		rd.FillF(x, top, 1, bottom-top+1, tint)

		if i > 0 && len(e.channel) <= b.W && prev != top {
			rd.R.Line(x-0.5, prev+0.5, x+0.5, top+0.5, 1, tint)
		}

		prev = bottom
	}
}

func (e *envelope) sample(width, first, last int) {
	channel := e.channel

	e.first, e.width = first, width
	e.peaks = slices.Grow(e.peaks[:0], last-first)[:last-first]

	index := func(x int) int {
		return int(int64(x) * int64(len(channel)) / int64(width))
	}

	for i := range e.peaks {
		if len(channel) < width {
			at := float64(first+i) * float64(len(channel)-1) / float64(width-1)
			j := int(at)
			a, b := channel[j], channel[min(j+1, len(channel)-1)]
			v := a + (b-a)*float32(at-float64(j))

			e.peaks[i] = [2]float32{v, v}

			continue
		}

		start, end := index(first+i), index(first+i+1)

		lo, hi := channel[start], channel[start]
		for _, v := range channel[start+1 : end] {
			lo, hi = min(lo, v), max(hi, v)
		}

		e.peaks[i] = [2]float32{lo, hi}
	}
}
