// SPDX-License-Identifier: GPL-3.0-or-later

// Package scroll provides a vertical viewport for one child.
package scroll

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
)

// Scroll provides a vertical viewport for a single child.
type Scroll struct {
	rasm.Base
	rasm.RowCount

	rasm.VerticalScroll
	DragStart float64
	WheelRem  float32
	extent    float32
}

// New is a fixed-height viewport over a taller child.
func New(child rasm.Widget, o Opt) *Scroll {
	n := &Scroll{}
	rasm.InitBase(n, &n.RowCount, &n.VerticalScroll)
	o.Apply(n)

	if o.Height > 0 {
		n.SetHeight(float32(o.Height) / float32(rasm.Unit()))
	} else {
		rows := 8.0
		if o.Rows != nil {
			rows = *o.Rows
		}

		n.SetRows(int(rows))
	}

	if child != nil {
		n.Add(child)
	}

	return n
}

// WidgetInfo returns the scroll widget's class metadata.
func (*Scroll) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "scroll", Flags: rasm.ClsInteractive}
}

// BarWidth returns the width in pixels to reserve for a vertical scrollbar.
func BarWidth(rd *rasm.Renderer) float32 {
	return 0.45*rd.LayoutUnit() + 2*rd.Px()
}

func scrollContentH(rd *rasm.Renderer, n *Scroll) float32 {
	if n.extent > 0 {
		return n.extent
	}

	if len(n.Kids) == 0 {
		return 0
	}

	_, h := rasm.Natural(n.Kids[0], rd)

	return h
}

// SetExtent supplies the total content height for virtual viewports; zero restores child measurement.
func (n *Scroll) SetExtent(height float32) {
	if n.extent != height {
		n.extent = height
		n.Relayout()
		n.Invalidate()
	}
}

func scrollMax(rd *rasm.Renderer, n *Scroll) int {
	return max(0, scalar.IRound(n.LayoutRect.Ymin+scrollContentH(rd, n))-(n.Y+n.H))
}

// scrollLaneW reserves a lane only while the content scrolls.
func scrollLaneW(rd *rasm.Renderer, n *Scroll) int {
	if scrollMax(rd, n) > 0 {
		return n.X + n.W - scalar.IRound(n.LayoutRect.Xmax-BarWidth(rd))
	}

	return 0
}

// Measure reserves a scrollbar lane when the child exceeds the viewport.
func (n *Scroll) Measure(rd *rasm.Renderer) (float32, float32) {
	var cw float32

	if len(n.Kids) > 0 {
		cw = rasm.NaturalW(n.Kids[0], rd)
	}

	h := float32(n.Rows) * rd.LayoutUnit()
	if n.HeightUnits > 0 {
		h = n.HeightUnits * rd.LayoutUnit()
	}

	var lane float32

	if scrollContentH(rd, n) > h {
		lane = BarWidth(rd)
	}

	return cw + lane, h
}

// Arrange positions the child at the current scroll offset.
func (n *Scroll) Arrange(rd *rasm.Renderer) {
	if len(n.Kids) == 0 {
		n.Scroll = 0

		return
	}

	kid := n.Kids[0]
	r := n.LayoutRect

	if kid.LayoutRect.W() != r.W() {
		// Measure at full width so wrapping in the scrollbar lane cannot change whether the lane appears.
		rasm.Arrange(kid, r.Xmin, r.Ymin-float32(n.Scroll), r.W(), max(r.H(), scrollContentH(rd, n)), rd)

		kid.NatGen = nil
	}

	ch := scrollContentH(rd, n)

	var lane float32

	if scrollMax(rd, n) > 0 {
		lane = BarWidth(rd)
	}

	if lane > 0 {
		// Measure again at the narrower width so the scroll range includes wrapped lines.
		rasm.Arrange(kid, r.Xmin, r.Ymin-float32(n.Scroll), r.W()-lane, max(r.H(), ch), rd)

		kid.NatGen = nil
		ch = scrollContentH(rd, n)
	}

	n.Scroll = scalar.ClampI(n.Scroll, 0, scrollMax(rd, n))
	rasm.Arrange(kid, r.Xmin, r.Ymin-float32(n.Scroll), r.W()-lane, max(r.H(), ch), rd)
}

// Hit routes pointer input to the scrollbar or the visible content.
func (n *Scroll) Hit(x, y int) *rasm.Base {
	rd := rasm.RendererOf(n)
	if lane := scrollLaneW(rd, n); lane > 0 && x >= n.X+n.W-lane {
		return &n.Base
	}

	for _, kid := range n.Kids {
		if hit := rasm.Hit(kid, x, y); hit != nil {
			return hit
		}
	}

	return nil
}

func scrollThumb(rd *rasm.Renderer, n *Scroll) (float32, float32) {
	ch := max(1, scrollContentH(rd, n))
	ms := scrollMax(rd, n)
	th := max(float32(rd.Unit()), float32(n.H)*min(1, float32(n.H)/ch))
	frac := float32(n.Scroll) / float32(max(1, ms))

	return float32(n.Y) + (float32(n.H)-th)*frac, th
}

func scrollSet(rd *rasm.Renderer, n *Scroll, v int) {
	v = scalar.ClampI(v, 0, scrollMax(rd, n))
	if v != n.Scroll {
		n.SetScroll(v)
	}
}

// Press jumps to a track click and records the starting offset for dragging.
func (n *Scroll) Press(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(n)
	top, size := scrollThumb(rd, n)

	if float32(e.Y) < top || float32(e.Y) >= top+size {
		frac := (float32(e.Y-n.Y) - size/2) / max(1, float32(n.H)-size)
		scrollSet(rd, n, int(scalar.ClampF(frac, 0, 1)*float32(scrollMax(rd, n))))
	}

	n.DragStart = float64(n.Scroll)

	return 1
}

// Drag translates vertical thumb movement into a content offset.
func (n *Scroll) Drag(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(n)
	_, size := scrollThumb(rd, n)
	delta := float64(e.Dy) * float64(scrollMax(rd, n)) / float64(max(1, float32(n.H)-size))
	scrollSet(rd, n, int(float64(float32(n.DragStart))+delta))

	return 1
}

// Wheel scrolls by pixel distance or discrete wheel steps.
func (n *Scroll) Wheel(e *rasm.InputEvent) int {
	if e.Mods&(rasm.Ctrl|rasm.Shift) != 0 {
		return 0
	}

	rd := rasm.RendererOf(n)
	old := n.Scroll
	px := e.WheelY // exact pixel distance if available, otherwise a step
	step := e.Delta * rd.Unit() * 2

	if px != 0 {
		step = rasm.ScrollTake(&n.WheelRem, px)
	}

	scrollSet(rd, n, n.Scroll-step)

	atEnd := rasm.ScrollAtEnd(n.Scroll, scrollMax(rd, n), px)
	if atEnd {
		n.WheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}

	return scalar.Btoi(n.Scroll != old || (px != 0 && !atEnd))
}

// DrawTree clips the child to the viewport and paints the scrollbar.
func (n *Scroll) DrawTree(rd *rasm.Renderer) {
	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}

	rd.ClipPush(n.X, n.Y, n.W, n.H)

	for _, kid := range n.Kids {
		rasm.DrawTree(kid, rd)
	}

	rd.ClipPop()

	if bw := scrollLaneW(rd, n); bw > 0 {
		ty, th := scrollThumb(rd, n)
		track := rasm.Pixels(n.X+n.W-bw*3/4, n.Y, bw/2, n.H)
		slider := rasm.Pixels(track.Min.X, int(ty)+1, bw/2, int(th)-2)
		scrollbar.DrawTrack(rd, &n.Base, track, slider)
	}
}
