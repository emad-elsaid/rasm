// SPDX-License-Identifier: GPL-3.0-or-later

// Package scrollbar controls a fractional scroll range.
package scrollbar

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Scrollbar controls a fractional range along a horizontal or vertical track.
type Scrollbar struct {
	rasm.Base
	tooltip.Support
	rasm.ChangeHook
	Value, Factor float64
	NoUndo        bool
	Vertical      bool
	DragStart     float64
}

// New creates a standalone scrollbar with a fractional range.
func New(o Opt) *Scrollbar {
	n := &Scrollbar{}
	rasm.InitBase(n)

	n.Vertical = true
	n.Factor = 1
	o.Apply(n)
	n.SetTooltip(o.Tooltip)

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

// ScalarValue returns the first visible fraction.
func (w *Scrollbar) ScalarValue() float64 {
	return w.Value
}

// SetValueSilent updates the first fraction without notifying listeners.
func (w *Scrollbar) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, value, false, w.NoUndo)
}

// SetValue notifies listeners when the first fraction changes.
func (w *Scrollbar) SetValue(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, value, true, w.NoUndo)
}

// FactorAmount returns the last visible fraction.
func (w *Scrollbar) FactorAmount() float64 {
	return w.Factor
}

// SetFactor updates the last visible fraction and requests layout.
func (w *Scrollbar) SetFactor(value float64) {
	w.Factor = value
	w.Relayout()
	w.Invalidate()
}

// WidgetInfo returns the scrollbar widget's class metadata.
func (*Scrollbar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "scrollbar", A11yRole: a11y.RoleScrollBar, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Measure requests a two-unit track along the scrolling axis.
func (n *Scrollbar) Measure(rd *rasm.Renderer) (float32, float32) {
	thick := max(8, 0.5*rd.LayoutUnit())
	if n.Vertical {
		return thick, 2 * rd.LayoutUnit()
	}

	return 2 * rd.LayoutUnit(), thick
}

// Press starts a drag and centers the thumb on track clicks.
func (n *Scrollbar) Press(e *input.Event) int {
	track, thumb, length := n.rects()
	pos, base, lo, hi := e.X, track.Min.X, thumb.Min.X, thumb.Max.X

	if n.Vertical {
		pos, base, lo, hi = e.Y, track.Min.Y, thumb.Min.Y, thumb.Max.Y
	}

	n.DragStart = n.Value
	if pos < lo || pos >= hi {
		span := n.Factor - n.Value

		n.DragStart = scalar.Clamp(float64(pos-base)/float64(length)-span/2, 0, 1-span)
		n.moveTo(n.DragStart)
	}

	return 1
}

// Drag converts pointer travel to a fraction of the track length.
func (n *Scrollbar) Drag(e *input.Event) int {
	_, _, length := n.rects()
	d := e.Dx

	if n.Vertical {
		d = e.Dy
	}

	n.moveTo(n.DragStart + float64(d)/float64(length))

	return 1
}

// Wheel emits a scroll event with the requested step count.
func (n *Scrollbar) Wheel(e *input.Event) int {
	rasm.Emit(n, rasm.EvScroll, nil, 1, float64(-e.Delta))

	return 1
}

// Draw paints the track and hides the thumb when the full range is visible.
func (n *Scrollbar) Draw(rd *rasm.Renderer) {
	track, thumb, _ := n.rects()
	if n.Value <= 0 && n.Factor >= 1 {
		thumb = image.Rectangle{}
	}

	scroll.DrawTrack(rd, &n.Base, track, thumb)
}

// SetFirst sets the first visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetFirst(first float64) {
	w.Stale()

	first = scalar.Clamp(first, 0, 1)
	if w.Value != first {
		w.Value = first
		w.Invalidate()
	}
}

// SetLast sets the last visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetLast(last float64) {
	w.Stale()

	last = scalar.Clamp(last, 0, 1)
	if w.Factor != last {
		w.Factor = last
		w.Invalidate()
	}
}

// SetVertical switches the scrollbar axis.
func (w *Scrollbar) SetVertical(on bool) {
	w.UpdateStyle(&w.Vertical, on, true)
}

// rects returns the track, the thumb and the track length along the axis.
func (n *Scrollbar) rects() (track, thumb image.Rectangle, length int) {
	v := n.Vertical
	thick := n.H

	if v {
		thick = n.W
	}

	inset := max(1, thick/5)
	if v {
		track = rasm.Pixels(n.X+inset, n.Y+1, n.W-2*inset, n.H-2)
	} else {
		track = rasm.Pixels(n.X+1, n.Y+inset, n.W-2, n.H-2*inset)
	}

	length = track.Dx()
	if v {
		length = track.Dy()
	}

	minThumb := min(length, scalar.IRound(0.6*float32(rasm.RendererOf(n).Unit())))
	a := int(n.Value * float64(length))
	b := int(n.Factor * float64(length))

	if b-a < minThumb { // keep a grabbable thumb, centered on the view
		mid := (a + b) / 2

		a = scalar.Clamp(mid-minThumb/2, 0, length-minThumb)
		b = a + minThumb
	}

	if v {
		thumb = rasm.Pixels(track.Min.X, track.Min.Y+a, track.Dx(), b-a)
	} else {
		thumb = rasm.Pixels(track.Min.X+a, track.Min.Y, b-a, track.Dy())
	}

	return track, thumb, max(1, length)
}

func (n *Scrollbar) moveTo(first float64) {
	span := n.Factor - n.Value
	rasm.Emit(n, rasm.EvScroll, nil, 0, scalar.Clamp(first, 0, 1-span))
}
