// SPDX-License-Identifier: GPL-3.0-or-later

// Package tabs switches pages using a horizontal tab strip.
package tabs

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/tabstrip"
)

// Tabs switches pages from a scrollable horizontal strip.
type Tabs struct {
	tabstrip.Strip
	rasm.HorizontalScroll
}

// Tab is one Tabs page.
type Tab struct {
	Title string
	Page  rasm.Widget
}

// New is a tab strip over pages; the current page shows below it.
func New(pages []Tab, o Opt) *Tabs {
	w := &Tabs{}

	w.Strip = tabstrip.New(func(i int) { tabsReveal(rasm.RendererOf(w), w, i) })
	rasm.InitBase(w, &w.Selection, &w.HoverIndex, &w.ChoiceItems, &w.HorizontalScroll)
	o.Apply(w)

	titles := make([]string, len(pages))
	for i, p := range pages {
		titles[i] = p.Title
	}

	w.SetItems(titles)

	for _, p := range pages {
		if rasm.BaseOf(p.Page) != nil {
			w.Add(p.Page)
		} else {
			w.Add(column.New(column.Opt{})) // keep title/page indices aligned
		}
	}

	w.Configure(o.Current, o.OnChange)

	return w
}

// WidgetInfo exposes a tab list with a current page index.
func (*Tabs) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "tabs", A11yRole: rasm.RoleTabList, Flags: rasm.ClsInteractive, Caps: rasm.CapCurrent}
}

func tabH(n *Tabs) int {
	return rasm.IRound(1.25 * float32(rasm.RendererOf(n).Unit()))
}

func tabChevronW(n *Tabs) int {
	return tabH(n)
}

func tabsTotal(rd *rasm.Renderer, n *Tabs) int {
	total := 0

	for k, s := range n.Items {
		if k > 0 {
			total += 2
		}

		total += int(rd.TextWidth(s, false)) + 2*rasm.RendererOf(n).Unit()
	}

	return total
}

func tabsOff(rd *rasm.Renderer, n *Tabs) int {
	return tabstrip.Offset(n.DisplayOffset(n.ScrollX), tabsTotal(rd, n), n.W)
}

func tabsOverflow(rd *rasm.Renderer, n *Tabs) bool {
	return tabsTotal(rd, n) > n.W
}

func tabsReveal(rd *rasm.Renderer, n *Tabs, i int) {
	if n.W <= 0 || i < 0 || i >= len(n.Items) {
		return
	}

	total := tabsTotal(rd, n)
	x, w := tabGeom(rd, n, i)
	p := x + tabsOff(rd, n) - n.X
	n.SetStrip(&n.ScrollX, n.StripReveal(tabsOff(rd, n), total, n.W, p, w, tabChevronW(n)))
}

func tabsScrollBy(rd *rasm.Renderer, n *Tabs, d int) {
	n.SetStrip(&n.ScrollX, tabstrip.Offset(tabsOff(rd, n)+d, tabsTotal(rd, n), n.W))
}

// tabsChevron is tabstrip.Prev/Next when (x, y) is on a visible chevron, else 0.
func tabsChevron(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if y < n.Y || y >= n.Y+tabH(n) || !tabsOverflow(rd, n) {
		return 0
	}

	off, mx, cw := tabsOff(rd, n), max(0, tabsTotal(rd, n)-n.W), tabChevronW(n)
	if off > 0 && x >= n.X && x < n.X+cw {
		return tabstrip.Prev
	}

	if off < mx && x >= n.X+n.W-cw && x < n.X+n.W {
		return tabstrip.Next
	}

	return 0
}

func tabGeom(rd *rasm.Renderer, n *Tabs, i int) (x, w int) {
	labels := n.Items
	xx := n.X - tabsOff(rd, n)

	for k, label := range labels {
		tw := int(rd.TextWidth(label, false)) + 2*rasm.RendererOf(n).Unit()
		if k == i {
			return xx, tw
		}

		xx += tw + 2
	}

	return xx, 0
}

// Measure reserves space for the largest page to avoid resizing on selection.
func (n *Tabs) Measure(rd *rasm.Renderer) (int, int) {
	pw, ph, tabsW := 0, 0, 0

	for _, c := range n.Kids { // the largest page: switching keeps the size
		w, h := rasm.Natural(c, rd)

		pw = max(pw, w)
		ph = max(ph, h)
	}

	for _, s := range n.Items {
		tabsW += int(rd.TextWidth(s, false)) + 2*rasm.RendererOf(n).Unit() + 2
	}

	return max(
			min(tabsW, 12*rasm.RendererOf(n).Unit()),
			pw,
		), tabH(
			n,
		) + ph // the strip scrolls, it does not force the width
}

// Arrange shows only the current page below the strip.
func (n *Tabs) Arrange(rd *rasm.Renderer) {
	th := tabH(n)
	if off := tabstrip.Offset(n.ScrollX, tabsTotal(rd, n), n.W); off != n.ScrollX {
		n.SetStrip(&n.ScrollX, off)
	}

	n.SyncReveal()

	for i, c := range n.Kids {
		if i == n.Current {
			c.SetLayoutVisible(true)
			rasm.Arrange(c, n.X, n.Y+th, n.W, max(0, n.H-th), rd)
		} else {
			c.SetLayoutVisible(false)
		}
	}
}

func tabsTabAt(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if y >= n.Y+tabH(n) || x < n.X || x >= n.X+n.W || tabsChevron(rd, n, x, y) != 0 {
		return -1
	}

	for i := range len(n.Items) {
		tx, tw := tabGeom(rd, n, i)
		if x >= tx && x < tx+tw {
			return i
		}
	}

	return -1
}

// Hit routes hits to the tab strip or current page.
func (n *Tabs) Hit(x, y int) *rasm.Base {
	if y < n.Y+tabH(n) {
		return &n.Base
	}

	if page := n.CurrentPage(); page != nil {
		return rasm.Hit(page, x, y)
	}

	return nil
}

func tabsHot(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if c := tabsChevron(rd, n, x, y); c != 0 {
		return c
	}

	return tabsTabAt(rd, n, x, y)
}

// Press selects a tab or pages the strip with a chevron.
func (n *Tabs) Press(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(n)
	switch hot := tabsHot(rd, n, e.X, e.Y); hot {
	case tabstrip.Prev, tabstrip.Next:
		n.PageStrip(&n.ScrollX, hot, tabsTotal(rd, n), n.W, tabChevronW(n))
	default:
		n.SelectTab(hot)
	}

	return 1
}

// PointerMove tracks the hovered tab or scroll chevron.
func (n *Tabs) PointerMove(e *rasm.InputEvent) int {
	hot := tabsHot(rasm.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		rasm.Invalidate(n)

		return 1
	}

	return 0
}

// Wheel scrolls an overflowing strip or changes the selected page.
func (n *Tabs) Wheel(e *rasm.InputEvent) int {
	if e.Mods&rasm.Ctrl != 0 {
		d := -1
		if e.Delta > 0 {
			d = 1
		}

		n.SelectTab(n.Current - d)

		return 1
	}

	rd := rasm.RendererOf(n)
	if e.Y < n.Y+tabH(n) && tabsOverflow(rd, n) {
		tabsScrollBy(rd, n, -n.StripWheelStep(e))

		return 1
	}

	return 0
}

// Draw paints tab labels and available scroll chevrons.
func (n *Tabs) Draw(rd *rasm.Renderer) {
	th := tabH(n)
	rad := rasm.WidgetRadius(&rd.Theme.Tab)
	total := tabsTotal(rd, n)
	off := n.PaintOffset(rd, tabstrip.Offset(n.ScrollX, total, n.W))
	ov := total > n.W

	if ov {
		rd.ClipPush(n.X, n.Y, n.W, th)
	}

	drawTabs(rd, n, off, th, rad)

	if ov {
		mx, cw := total-n.W, tabChevronW(n)
		if off > 0 {
			tabstrip.DrawChevron(rd, n.X, n.Y+2, cw, th-2, 'l', n.Hot == tabstrip.Prev)
		}

		if off < mx {
			tabstrip.DrawChevron(rd, n.X+n.W-cw, n.Y+2, cw, th-2, 'h', n.Hot == tabstrip.Next)
		}

		rd.ClipPop()
	}

	c := rasm.RGBA(rd.Theme.PanelBack)
	rd.RoundBox(float32(n.X), float32(n.Y+th), float32(n.W), float32(n.H-th), rad, rasm.CnrAll&^rasm.CnrTL, c)
}

func drawTabs(rd *rasm.Renderer, n *Tabs, off, th int, rad float32) {
	const corners = rasm.CnrTL | rasm.CnrTR

	left := n.X - off
	tx, tw := tabGeom(rd, n, n.Current)
	x := rd.Tween("active", float32(tx-left), rd.Theme.Motion.Selection)
	width := rd.Tween("width", float32(tw), rd.Theme.Motion.Selection)
	y := float32(n.Y + 2)
	pad := 2 * rd.Unit()
	pos := left

	for i, s := range n.Items {
		w := int(rd.TextWidth(s, false)) + pad
		if i != n.Current || float32(pos-left) != x || float32(w) != width {
			style := rd.Theme.Tab
			hot := i == n.Hot && i != n.Current

			if hot {
				rasm.WidgetActiveColor(&style)
			}

			style = rd.ItemState(i, style, rasm.Btoi(hot)*rasm.STHover)
			rd.RoundBox(float32(pos), y, float32(w), float32(th-2), rad, corners, rasm.RGBA(style.Inner))
		}

		pos += w + 2
	}

	if width > 0 {
		rd.RoundBox(float32(left)+x, y, width, float32(th), rad, corners, rasm.RGBA(rd.Theme.PanelBack))
	}

	pos = left

	for i, s := range n.Items {
		w := int(rd.TextWidth(s, false)) + pad
		style := rd.Theme.Tab

		if i == n.Current {
			style.Text = style.TextSel
		}

		style = rd.ItemState(-1-i, style, rasm.Btoi(i == n.Current)*rasm.STSelect)
		rd.TextIn(rasm.R(pos, n.Y+2, w, th-2), s, style.Text, rasm.AlignCenter, false)

		pos += w + 2
	}
}

// DrawTree paints the tab strip and visible page.
func (n *Tabs) DrawTree(rd *rasm.Renderer) {
	if !n.Visible() {
		return
	}

	r := rasm.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	n.Draw(rd)

	th := tabH(n)
	rd.ClipPush(n.X, n.Y+th, n.W, max(0, n.H-th))

	for _, c := range n.Kids {
		rasm.DrawTree(c, rd)
	}

	rd.ClipPop()
}

// A11yItem reports a tab label, selection state and bounds.
func (n *Tabs) A11yItem(i int, r *rasm.A11yNode) bool {
	if i >= len(n.Items) {
		return false
	}

	tx, tw := tabGeom(rasm.RendererOf(n), n, i)

	r.Role = rasm.RoleTab
	r.Name = n.Items[i]
	r.Flags = rasm.A11ySelectable | rasm.A11yClickable

	if i == n.Current {
		r.Flags |= rasm.A11ySelected
	}

	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH(n))

	return true
}

// A11yDo selects a tab on an accessibility click.
func (n *Tabs) A11yDo(item, action int) int {
	if item < 0 || action != rasm.A11yClick {
		return 0
	}

	n.SelectTab(item)

	return 1
}
