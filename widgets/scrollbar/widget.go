// SPDX-License-Identifier: GPL-3.0-or-later

// Package scrollbar controls a fractional scroll range.
package scrollbar

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Scrollbar controls a fractional range along a horizontal or vertical track.
type Scrollbar struct {
	rasm.Base
	rasm.Scalar

	rasm.FactorValue
	Vertical  bool
	DragStart float64
}

// New creates a standalone scrollbar with a fractional range.
func New(o Opt) *Scrollbar {
	n := &Scrollbar{}
	rasm.InitBase(n, &n.Scalar, &n.FactorValue)

	n.Vertical = true
	n.Factor = 1
	o.Apply(n)

	if o.Horizontal {
		n.SetVertical(false)
	}

	if o.First != 0 {
		n.SetFirst(o.First)
	}

	if o.Last != 0 {
		n.SetLast(o.Last)
	}

	return n
}

// WidgetInfo returns the scrollbar widget's class metadata.
func (*Scrollbar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "scrollbar", A11yRole: rasm.RoleScrollBar, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Measure requests a two-unit track along the scrolling axis.
func (n *Scrollbar) Measure(rd *rasm.Renderer) (int, int) {
	thick := max(8, core.IRound(0.5*float32(rd.Unit())))
	if n.Vertical {
		return thick, 2 * rd.Unit()
	}

	return 2 * rd.Unit(), thick
}

// Press starts a drag and centers the thumb on track clicks.
func (n *Scrollbar) Press(e *rasm.InputEvent) int {
	track, thumb, length := n.rects()
	pos, base, lo, hi := e.X, track.Xmin, thumb.Xmin, thumb.Xmax

	if n.Vertical {
		pos, base, lo, hi = e.Y, track.Ymin, thumb.Ymin, thumb.Ymax
	}

	n.DragStart = n.Value
	if pos < lo || pos >= hi {
		span := n.Factor - n.Value

		n.DragStart = core.ClampD(float64(pos-base)/float64(length)-span/2, 0, 1-span)
		n.moveTo(n.DragStart)
	}

	return 1
}

// Drag converts pointer travel to a fraction of the track length.
func (n *Scrollbar) Drag(e *rasm.InputEvent) int {
	_, _, length := n.rects()
	d := e.Dx

	if n.Vertical {
		d = e.Dy
	}

	n.moveTo(n.DragStart + float64(d)/float64(length))

	return 1
}

// Wheel emits a scroll event with the requested step count.
func (n *Scrollbar) Wheel(e *rasm.InputEvent) int {
	rasm.Emit(n, rasm.EvScroll, nil, 1, float64(-e.Delta))

	return 1
}

// Draw paints the track and hides the thumb when the full range is visible.
func (n *Scrollbar) Draw(rd *rasm.Renderer) {
	track, thumb, _ := n.rects()
	if n.Value <= 0 && n.Factor >= 1 {
		thumb = rasm.Rect{}
	}

	DrawTrack(rd, &n.Base, track, thumb)
}

// SetFirst sets the first visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetFirst(first float64) {
	w.Stale()

	first = core.ClampD(first, 0, 1)
	if w.Value != first {
		w.Value = first
		rasm.Invalidate(w)
	}
}

// SetLast sets the last visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetLast(last float64) {
	w.Stale()

	last = core.ClampD(last, 0, 1)
	if w.Factor != last {
		w.Factor = last
		rasm.Invalidate(w)
	}
}

// SetVertical switches the scrollbar axis.
func (w *Scrollbar) SetVertical(on bool) {
	w.UpdateStyle(&w.Vertical, on, true)
}

// rects returns the track, the thumb and the track length along the axis.
func (n *Scrollbar) rects() (track, thumb rasm.Rect, length int) {
	v := n.Vertical
	thick := n.H

	if v {
		thick = n.W
	}

	inset := max(1, thick/5)
	if v {
		track = rasm.R(n.X+inset, n.Y+1, n.W-2*inset, n.H-2)
	} else {
		track = rasm.R(n.X+1, n.Y+inset, n.W-2, n.H-2*inset)
	}

	length = track.W()
	if v {
		length = track.H()
	}

	minThumb := min(length, core.IRound(0.6*float32(rasm.RendererOf(n).Unit())))
	a := int(n.Value * float64(length))
	b := int(n.Factor * float64(length))

	if b-a < minThumb { // keep a grabbable thumb, centered on the view
		mid := (a + b) / 2

		a = core.ClampI(mid-minThumb/2, 0, length-minThumb)
		b = a + minThumb
	}

	if v {
		thumb = rasm.R(track.Xmin, track.Ymin+a, track.W(), b-a)
	} else {
		thumb = rasm.R(track.Xmin+a, track.Ymin, b-a, track.H())
	}

	return track, thumb, max(1, length)
}

func (n *Scrollbar) moveTo(first float64) {
	span := n.Factor - n.Value
	rasm.Emit(n, rasm.EvScroll, nil, 0, core.ClampD(first, 0, 1-span))
}

// DrawTrack paints a track and thumb with the owner's interaction state.
func DrawTrack(rd *rasm.Renderer, n *rasm.Base, track, thumb rasm.Rect) {
	color := rd.WidgetState(&rd.Theme.Scroll, rasm.StateOf(n))
	rd.WidgetScroll(&color, track, thumb, n.Pressed())
}
