// SPDX-License-Identifier: GPL-3.0-or-later

// Package tabstrip shares page selection and overflow behavior between tab widgets.
package tabstrip

import (
	"github.com/emad-elsaid/rasm"
)

// Strip tracks selection and scrolling across pages.
type Strip struct {
	reveal func(int)
	rasm.Base
	rasm.Selection
	rasm.HoverIndex
	rasm.ChoiceItems

	pageLimit           int
	seen                int
	revealed            bool
	wheelRem            float32
	shown, goal, paging int
}

// New binds the axis-specific page reveal operation.
func New(reveal func(int)) Strip {
	return Strip{reveal: reveal}
}

// Leave clears the hovered tab or chevron.
func (n *Strip) Leave() int {
	n.Hot = -1

	return 1
}

// SealPages fixes the page boundary before adding strip controls.
func (n *Strip) SealPages() {
	n.pageLimit = len(n.Kids)
}

// Pages excludes trailing strip controls from selection.
func (n *Strip) Pages() []*rasm.Base {
	if n.pageLimit > 0 && n.pageLimit < len(n.Kids) {
		return n.Kids[:n.pageLimit]
	}

	return n.Kids
}

// CurrentPage returns the active page base.
func (n *Strip) CurrentPage() *rasm.Base {
	return rasm.BaseOf(n.Page())
}

// SelectTab selects and reveals a page in response to input.
func (n *Strip) SelectTab(i int) {
	if i < 0 || i >= len(n.Pages()) {
		return
	}

	changed := i != n.Current
	if changed {
		n.Current = i
		rasm.Relayout(n)
	}

	n.revealTab(i)

	if changed {
		rasm.Emit(n, rasm.EvChange, nil, float64(i), 0)
	}
}

// Chevron hit targets use negative indices distinct from empty space.
const (
	Prev = -2
	Next = -3
)

// Offset clamps a scroll position to the strip extent.
func Offset(off, total, view int) int {
	return min(max(off, 0), max(0, total-view))
}

// PageStrip accumulates repeated clicks and reverses from the last painted position.
func (n *Strip) PageStrip(field *int, arrow, total, view, cw int) {
	step := max(cw, view-2*cw-2*n.stripPeek())
	if arrow == Prev {
		step = -step
	}

	start := n.DisplayOffset(*field)
	if n.paging == arrow {
		start = *field
	}

	next := Offset(start+step, total, view)
	if next == *field {
		return
	}

	n.shown = n.DisplayOffset(*field)
	n.goal, *field = next, next
	n.paging = arrow
	n.Invalidate()
}

// DisplayOffset returns the last painted position while a chevron scroll is running.
func (n *Strip) DisplayOffset(off int) int {
	if n.paging != 0 && n.goal == off && n.Ctx() != nil {
		return n.shown
	}

	return off
}

// PaintOffset samples chevron motion, snapping wheel, layout and direct changes.
func (n *Strip) PaintOffset(rd *rasm.Renderer, off int) int {
	var timing rasm.Transition

	if n.paging != 0 && n.goal == off {
		timing = rd.Theme.Motion.Selection
	}

	visual := rd.Tween("scroll", float32(off), timing)

	n.shown = rasm.IRound(visual)

	if visual == float32(off) {
		n.paging = 0
	}

	return n.shown
}

// StripReveal scrolls minimally so [p, p+w) is fully visible between the chevrons.
func (n *Strip) StripReveal(off, total, view, p, w, cw int) int {
	mx := max(0, total-view)
	l, r := 0, 0

	if off > 0 {
		l = cw
	}

	if off < mx {
		r = cw
	}

	if p-off < l {
		off = p - cw - n.stripPeek()
	} else if p+w-off > view-r {
		off = p + w - view + cw + n.stripPeek()
	}

	return min(max(off, 0), mx)
}

// StripWheelStep converts wheel input to a pixel distance.
func (n *Strip) StripWheelStep(e *rasm.InputEvent) int {
	if e.WheelY != 0 {
		return rasm.ScrollTake(&n.wheelRem, e.WheelY)
	}

	return e.Delta * 2 * rasm.RendererOf(n).Unit()
}

// SyncReveal reveals a newly selected page during layout.
func (n *Strip) SyncReveal() {
	if !n.revealed || n.seen != n.Current {
		n.revealTab(n.Current)
	}
}

// SetStrip invalidates the strip when its offset changes.
func (n *Strip) SetStrip(field *int, v int) {
	if *field == v && n.paging == 0 {
		return
	}

	n.paging = 0
	*field = v

	rasm.Invalidate(n)
}

// DrawChevron paints a scroll button.
func DrawChevron(rd *rasm.Renderer, x, y, w, h int, dir byte, hot bool) {
	wc := rd.Theme.Tab
	if hot {
		rasm.WidgetActiveColor(&wc)
	}

	wc = rd.ItemState(dir, wc, rasm.Btoi(hot)*rasm.STHover)
	rd.RoundBox(float32(x), float32(y), float32(w), float32(h), 0, 0, rasm.RGBA(wc.Inner))

	size := rd.Tween(dir, float32(rasm.Btoi(hot)), rd.Theme.Motion.Hover)
	rd.Tria(
		float32(x)+float32(w)*0.5,
		float32(y)+float32(h)*0.5,
		dir,
		rasm.RGBA(wc.Text),
		(.18+.03*size)*float32(rd.Unit()),
	)
}

// Configure sets the initial page and change handler.
func (n *Strip) Configure(current int, change func(int)) {
	if current != 0 {
		n.SetCurrent(current)
	}

	if cb := change; cb != nil {
		rasm.On(n.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Current) }})
	}
}

// Titles returns a copy of the page titles.
func (tabs *Strip) Titles() []string {
	return append([]string(nil), tabs.Items...)
}

// Page returns the active page or nil if there is none.
func (tabs *Strip) Page() rasm.Widget {
	if tabs.Current >= len(tabs.Pages()) {
		return nil
	}

	return tabs.Child(tabs.Current)
}

// Select shows a different valid page and notifies its change handler.
func (tabs *Strip) Select(i int) {
	if i == tabs.Current || i < 0 || i >= len(tabs.Pages()) {
		return
	}

	tabs.SetCurrent(i)

	if h := rasm.Callbacks(tabs.Widget); h.Change != nil {
		h.Change(tabs.Widget)
	}
}

func (n *Strip) stripPeek() int {
	return rasm.RendererOf(n).Unit() / 2
}

func (n *Strip) revealTab(i int) {
	n.seen, n.revealed = i, true
	n.reveal(i)
}
