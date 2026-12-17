// SPDX-License-Identifier: GPL-3.0-or-later

// Package scrollbar controls a fractional scroll range.
package scrollbar

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Scrollbar controls a fractional range along a horizontal or vertical track.
type Scrollbar struct {
	kit.Base
	kit.Scalar

	kit.FactorValue
	Vertical  bool
	DragStart float64
}

// New creates the stand-alone Tk-style scrollbar.
func New(o Opt) *Scrollbar {
	n := &Scrollbar{}
	kit.InitBase(n, &n.Scalar, &n.FactorValue)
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
func (*Scrollbar) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "scrollbar", A11yRole: kit.RoleScrollBar, Flags: kit.ClsInteractive | kit.ClsDrags}
}

// Measure requests a two-unit track along the scrolling axis.
func (n *Scrollbar) Measure(rd *kit.Renderer) (int, int) {
	thick := max(8, kit.IRound(0.5*float32(rd.Unit())))
	if n.Vertical {
		return thick, 2 * rd.Unit()
	}

	return 2 * rd.Unit(), thick
}

// Press starts a drag and centers the thumb on track clicks.
func (n *Scrollbar) Press(e *kit.InputEvent) int {
	track, thumb, ln := n.rects()
	v := n.Vertical
	pos := e.X
	if v {
		pos = e.Y
	}
	t0, t1 := thumb.Xmin, thumb.Xmax
	if v {
		t0, t1 = thumb.Ymin, thumb.Ymax
	}
	n.DragStart = n.Value
	if pos < t0 || pos >= t1 { // Blender: the thumb jumps under the pointer
		base := track.Xmin
		if v {
			base = track.Ymin
		}
		span := n.Factor - n.Value
		n.DragStart = kit.ClampD(float64(pos-base)/float64(ln)-span*0.5, 0, 1-span)
		n.moveTo(n.DragStart)
	}

	return 1
}

// Drag converts pointer travel to a fraction of the track length.
func (n *Scrollbar) Drag(e *kit.InputEvent) int {
	_, _, length := n.rects()
	d := e.Dx
	if n.Vertical {
		d = e.Dy
	}
	n.moveTo(n.DragStart + float64(d)/float64(length))

	return 1
}

// Wheel emits a scroll event with the requested step count.
func (n *Scrollbar) Wheel(e *kit.InputEvent) int {
	kit.Emit(n, kit.EvScroll, nil, 1, float64(-e.Delta))

	return 1
}

// Draw paints the track and hides the thumb when the full range is visible.
func (n *Scrollbar) Draw(rd *kit.Renderer) {
	track, thumb, _ := n.rects()
	color := rd.Theme.Scroll
	if n.Hovered() || n.Pressed() {
		kit.WidgetActiveColor(&color)
	}
	full := n.Value <= 0 && n.Factor >= 1
	none := kit.Rect{}
	if full {
		rd.WidgetScroll(&color, track, none, n.Pressed())
	} else {
		rd.WidgetScroll(&color, track, thumb, n.Pressed())
	}
}

// SetFirst sets the first visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetFirst(first float64) {
	w.Stale()
	first = kit.ClampD(first, 0, 1)
	if w.Value != first {
		w.Value = first
		kit.Invalidate(w)
	}
}

// SetLast sets the last visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetLast(last float64) {
	w.Stale()
	last = kit.ClampD(last, 0, 1)
	if w.Factor != last {
		w.Factor = last
		kit.Invalidate(w)
	}
}

// SetVertical switches the scrollbar axis.
func (w *Scrollbar) SetVertical(on bool) {
	w.UpdateStyle(&w.Vertical, on, true)
}

// rects returns the track, the thumb and the track length along the axis.
func (n *Scrollbar) rects() (track, thumb kit.Rect, length int) {
	v := n.Vertical
	thick := n.H
	if v {
		thick = n.W
	}
	inset := max(1, thick/5)
	if v {
		track = kit.R(n.X+inset, n.Y+1, n.W-2*inset, n.H-2)
	} else {
		track = kit.R(n.X+1, n.Y+inset, n.W-2, n.H-2*inset)
	}
	length = track.W()
	if v {
		length = track.H()
	}
	minThumb := min(length, kit.IRound(0.6*float32(kit.RendererOf(n).Unit())))
	a := int(n.Value * float64(length))
	b := int(n.Factor * float64(length))
	if b-a < minThumb { // keep a grabbable thumb, centered on the view
		mid := (a + b) / 2
		a = kit.ClampI(mid-minThumb/2, 0, length-minThumb)
		b = a + minThumb
	}
	if v {
		thumb = kit.R(track.Xmin, track.Ymin+a, track.W(), b-a)
	} else {
		thumb = kit.R(track.Xmin+a, track.Ymin, b-a, track.H())
	}

	return track, thumb, max(1, length)
}

func (n *Scrollbar) moveTo(first float64) {
	span := n.Factor - n.Value
	kit.Emit(n, kit.EvScroll, nil, 0, kit.ClampD(first, 0, 1-span))
}
