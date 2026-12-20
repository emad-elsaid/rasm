// SPDX-License-Identifier: GPL-3.0-or-later

// Package scroll provides a vertical viewport for one child.
package scroll

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Scroll provides a vertical viewport for a single child.
type Scroll struct {
	kit.Base
	kit.RowCount

	kit.VerticalScroll
	DragStart float64
	WheelRem  float32
	extent    int
}

// New is a fixed-height viewport over a taller child.
func New(child kit.Widget, o Opt) *Scroll {
	n := &Scroll{}
	kit.InitBase(n, &n.RowCount, &n.VerticalScroll)
	o.Apply(n)
	if o.Height > 0 {
		n.SetHeight(float32(o.Height) / float32(kit.Unit()))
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
func (*Scroll) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "scroll", Flags: kit.ClsInteractive}
}

// BarWidth returns the width in pixels to reserve for a vertical scrollbar.
func BarWidth(rd *kit.Renderer) int {
	return kit.IRound(0.45*float32(rd.Unit()) + 2*rd.Px())
}

func scrollContentH(rd *kit.Renderer, n *Scroll) int {
	if n.extent > 0 {
		return n.extent
	}
	if len(n.Kids) == 0 {
		return 0
	}
	_, h := kit.Natural(n.Kids[0], rd)

	return h
}

// SetExtent supplies the total content height for virtual viewports; zero restores child measurement.
func (n *Scroll) SetExtent(height int) {
	if n.extent != height {
		n.extent = height
		n.Invalidate()
	}
}

func scrollMax(rd *kit.Renderer, n *Scroll) int {
	return max(0, scrollContentH(rd, n)-n.H)
}

// scrollLaneW reserves a lane only while the content scrolls.
func scrollLaneW(rd *kit.Renderer, n *Scroll) int {
	if scrollMax(rd, n) > 0 {
		return BarWidth(rd)
	}

	return 0
}

// Measure reserves a scrollbar lane when the child exceeds the viewport.
func (n *Scroll) Measure(rd *kit.Renderer) (int, int) {
	cw, ch := 0, 0
	if len(n.Kids) > 0 {
		cw, ch = kit.Natural(n.Kids[0], rd)
	}
	h := n.Rows * rd.Unit()
	if n.HeightUnits > 0 {
		h = int(n.HeightUnits * float32(rd.Unit()))
	}
	lane := 0
	if ch > h {
		lane = BarWidth(rd)
	}

	return cw + lane, h
}

// Arrange positions the child at the current scroll offset.
func (n *Scroll) Arrange(rd *kit.Renderer) {
	if len(n.Kids) == 0 {
		n.Scroll = 0

		return
	}
	kid := n.Kids[0]
	if kid.W != n.W {
		// Measure at full width so wrapping in the scrollbar lane cannot change whether the lane appears.
		kit.Arrange(kid, n.X, n.Y-n.Scroll, n.W, max(n.H, scrollContentH(rd, n)), rd)
		kid.NatGen = 0
	}
	ch := scrollContentH(rd, n)
	lane := 0
	if ch > n.H {
		lane = BarWidth(rd)
	}
	if lane > 0 {
		// Measure again at the narrower width so the scroll range includes wrapped lines.
		kit.Arrange(kid, n.X, n.Y-n.Scroll, n.W-lane, max(n.H, ch), rd)
		kid.NatGen = 0
		ch = scrollContentH(rd, n)
	}
	n.Scroll = kit.ClampI(n.Scroll, 0, max(0, ch-n.H))
	kit.Arrange(kid, n.X, n.Y-n.Scroll, n.W-lane, max(n.H, ch), rd)
}

// Hit routes pointer input to the scrollbar or the visible content.
func (n *Scroll) Hit(x, y int) *kit.Base {
	rd := kit.RendererOf(n)
	if scrollLaneW(rd, n) > 0 && x >= n.X+n.W-BarWidth(rd) {
		return &n.Base
	}

	for _, kid := range n.Kids {
		if hit := kit.Hit(kid, x, y); hit != nil {
			return hit
		}
	}

	return nil
}

func scrollThumb(rd *kit.Renderer, n *Scroll) (ty, th float32) {
	ch := max(1, scrollContentH(rd, n))
	ms := scrollMax(rd, n)
	th = max(float32(rd.Unit()), float32(n.H)*min(1, float32(n.H)/float32(ch)))
	frac := float32(0)
	if ms != 0 {
		frac = float32(n.Scroll) / float32(ms)
	}

	return float32(n.Y) + (float32(n.H)-th)*frac, th
}

func scrollSet(rd *kit.Renderer, n *Scroll, v int) {
	v = kit.ClampI(v, 0, scrollMax(rd, n))
	if v != n.Scroll {
		n.SetScroll(v)
	}
}

// Press jumps to a track click and records the starting offset for dragging.
func (n *Scroll) Press(e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	ty, th := scrollThumb(rd, n)
	if !(float32(e.Y) >= ty && float32(e.Y) < ty+th) { // click the track: jump
		frac := (float32(e.Y) - float32(n.Y) - th*0.5) / max(1, float32(n.H)-th)
		scrollSet(rd, n, int(kit.ClampF(frac, 0, 1)*float32(scrollMax(rd, n))))
	}
	n.DragStart = float64(n.Scroll)

	return 1
}

// Drag translates vertical thumb movement into a content offset.
func (n *Scroll) Drag(e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	_, th := scrollThumb(rd, n)
	span := max(1, float32(n.H)-th)
	scrollSet(rd, n, int(float64(float32(n.DragStart))+float64(e.Dy)*float64(scrollMax(rd, n))/float64(span)))

	return 1
}

// Wheel scrolls by pixel distance or discrete wheel steps.
func (n *Scroll) Wheel(e *kit.InputEvent) int {
	if e.Mods&(kit.Ctrl|kit.Shift) != 0 {
		return 0
	}
	rd := kit.RendererOf(n)
	old := n.Scroll
	px := e.WheelY // exact pixel distance if available, otherwise a step
	step := e.Delta * rd.Unit() * 2
	if px != 0 {
		step = kit.ScrollTake(&n.WheelRem, px)
	}
	scrollSet(rd, n, n.Scroll-step)
	atEnd := kit.ScrollAtEnd(n.Scroll, scrollMax(rd, n), px)
	if atEnd {
		n.WheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}

	return kit.Btoi(n.Scroll != old || (px != 0 && !atEnd))
}

// DrawTree clips the child to the viewport and paints the scrollbar.
func (n *Scroll) DrawTree(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}
	rd.ClipPush(n.X, n.Y, n.W, n.H)

	for _, kid := range n.Kids {
		kit.DrawTree(kid, rd)
	}
	rd.ClipPop()
	if scrollLaneW(rd, n) > 0 {
		ty, th := scrollThumb(rd, n)
		bw := BarWidth(rd)
		w := rd.Theme.Scroll
		track := kit.R(n.X+n.W-bw*3/4, n.Y, bw/2, n.H)
		slider := kit.R(track.Xmin, int(ty)+1, bw/2, int(th)-2)
		if n.Hovered() {
			kit.WidgetActiveColor(&w)
		}
		rd.WidgetScroll(&w, track, slider, n.Pressed())
	}
}
