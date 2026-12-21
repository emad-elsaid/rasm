// SPDX-License-Identifier: GPL-3.0-or-later

// Package sidetabs switches pages using a vertical icon strip.
package sidetabs

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/tabstrip"
)

// Sidetabs switches pages from a vertical strip of grouped icons.
type Sidetabs struct {
	Groups []string
	rasm.VerticalScroll
	tabstrip.Strip
	rasm.IconItems
}

// SideTab defines one page; an empty Group starts a new tab group.
type SideTab struct {
	Icon  *icons.Icon
	Title string
	Page  rasm.Widget
	Group bool
}

// New is the properties editor's icon tab strip on the left.
func New(pages []SideTab, o Opt) *Sidetabs {
	w := &Sidetabs{}

	w.Strip = tabstrip.New(func(i int) { sideReveal(w, i) })
	rasm.InitBase(w, &w.Selection, &w.HoverIndex, &w.ChoiceItems, &w.VerticalScroll, &w.IconItems)
	o.Apply(w)

	items := make([]string, len(pages))
	marks := make([]*icons.Icon, len(pages))

	groups := make([]string, len(pages))
	for i, p := range pages {
		items[i] = p.Title
		marks[i] = p.Icon

		if p.Group {
			groups[i] = "1"
		} else {
			groups[i] = "0"
		}
	}

	w.SetItems(items)
	w.SetIcons(marks)
	w.SetGroups(groups)

	for _, p := range pages {
		if rasm.BaseOf(p.Page) != nil {
			w.Add(p.Page)
		} else {
			w.Add(column.New(column.Opt{}))
		}
	}

	w.Configure(o.Current, o.OnChange)

	return w
}

// SetGroups assigns a group label to each page.
func (s *Sidetabs) SetGroups(groups []string) {
	s.Stale()

	s.Groups = append([]string(nil), groups...)
	s.Invalidate()
	s.Relayout()
}

// WidgetInfo exposes the sidebar as a tab list with a current page index.
func (*Sidetabs) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "sidetabs",
		A11yRole: rasm.RoleTabList,
		Flags:    rasm.ClsInteractive,
		Caps:     rasm.CapCurrent,
	}
}

func sideBarW(n *Sidetabs) int {
	return rasm.IRound(1.4 * float32(rasm.RendererOf(n).Unit()))
}

func sideTabH(n *Sidetabs) int {
	return rasm.IRound(1.4 * float32(rasm.RendererOf(n).Unit()))
}

func sideGap(n *Sidetabs) int {
	return rasm.IRound(0.5 * float32(rasm.RendererOf(n).Unit()))
}

func sideGroupStart(n *Sidetabs, i int) bool {
	groups := n.Groups

	return i > 0 && i < len(groups) && len(groups[i]) > 0 && groups[i][0] == '1'
}

func sideTabY(n *Sidetabs, i int) int {
	y := n.Y + sideGap(n)
	for k := 1; k <= i; k++ {
		y += sideTabH(n)
		if sideGroupStart(n, k) {
			y += sideGap(n)
		}
	}

	return y
}

func sideTotal(n *Sidetabs) int {
	if len(n.Kids) == 0 {
		return 0
	}

	return sideTabY(n, len(n.Kids)-1) - n.Y + sideTabH(n) + sideGap(n)
}

func sideOff(n *Sidetabs) int {
	return tabstrip.Offset(n.DisplayOffset(n.Scroll), sideTotal(n), n.H)
}

func sideOverflow(n *Sidetabs) bool {
	return sideTotal(n) > n.H
}

func sideChevronH(n *Sidetabs) int {
	return sideBarW(n)
}

func sideTabYS(n *Sidetabs, i int) int {
	return sideTabY(n, i) - sideOff(n)
}

func sideReveal(n *Sidetabs, i int) {
	if n.H <= 0 || i < 0 || i >= len(n.Kids) {
		return
	}

	p := sideTabY(n, i) - n.Y
	n.SetStrip(
		&n.Scroll,
		n.StripReveal(sideOff(n), sideTotal(n), n.H, p, sideTabH(n), sideChevronH(n)),
	)
}

func sideScrollBy(n *Sidetabs, d int) {
	n.SetStrip(&n.Scroll, tabstrip.Offset(sideOff(n)+d, sideTotal(n), n.H))
}

func sideChevron(n *Sidetabs, x, y int) int {
	if x < n.X || x >= n.X+sideBarW(n) || y < n.Y || y >= n.Y+n.H {
		return 0
	}

	if !sideOverflow(n) {
		return 0
	}

	off, mx, ch := sideOff(n), max(0, sideTotal(n)-n.H), sideChevronH(n)
	if off > 0 && y < n.Y+ch {
		return tabstrip.Prev
	}

	if off < mx && y >= n.Y+n.H-ch {
		return tabstrip.Next
	}

	return 0
}

// Measure combines the sidebar width with the current page size.
func (n *Sidetabs) Measure(rd *rasm.Renderer) (int, int) {
	pw, ph := 0, 0
	if page := n.CurrentPage(); page != nil {
		pw, ph = rasm.Natural(page, rd)
	}

	rh := ph
	if len(n.Kids) > 0 {
		rh = max(ph, sideTabY(n, len(n.Kids)-1)-n.Y+sideTabH(n)+sideGap(n))
	}

	return sideBarW(n) + pw, rh
}

// Arrange places the current page to the right of the icon strip.
func (n *Sidetabs) Arrange(rd *rasm.Renderer) {
	bw := sideBarW(n)
	if off := tabstrip.Offset(n.Scroll, sideTotal(n), n.H); off != n.Scroll {
		n.SetStrip(&n.Scroll, off)
	}

	n.SyncReveal()

	for i, c := range n.Kids {
		if i == n.Current {
			c.SetLayoutVisible(true)
			rasm.Arrange(c, n.X+bw, n.Y, n.W-bw, n.H, rd)
		} else {
			c.SetLayoutVisible(false)
		}
	}
}

func sidetabsTabAt(n *Sidetabs, x, y int) int {
	if x >= n.X+sideBarW(n) || y < n.Y || y >= n.Y+n.H || sideChevron(n, x, y) != 0 {
		return -1
	}

	for i := range n.Kids {
		ty := sideTabYS(n, i)
		if y >= ty && y < ty+sideTabH(n) {
			return i
		}
	}

	return -1
}

// Hit routes hits to the icon strip or current page.
func (n *Sidetabs) Hit(x, y int) *rasm.Base {
	if x < n.X+sideBarW(n) {
		return &n.Base
	}

	if page := n.CurrentPage(); page != nil {
		return rasm.Hit(page, x, y)
	}

	return nil
}

func sidetabsHot(n *Sidetabs, x, y int) int {
	if c := sideChevron(n, x, y); c != 0 {
		return c
	}

	return sidetabsTabAt(n, x, y)
}

// Press selects a page or scrolls by a sidebar page.
func (n *Sidetabs) Press(e *rasm.InputEvent) int {
	switch hot := sidetabsHot(n, e.X, e.Y); hot {
	case tabstrip.Prev, tabstrip.Next:
		n.PageStrip(&n.Scroll, hot, sideTotal(n), n.H, sideChevronH(n))
	default:
		n.SelectTab(hot)
	}

	return 1
}

// PointerMove updates the hovered icon and its tooltip.
func (n *Sidetabs) PointerMove(e *rasm.InputEvent) int {
	hot := sidetabsHot(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		// the tooltip shows the hovered tab's name
		if hot >= 0 {
			n.Desc = n.ItemText(hot)
		} else {
			n.Desc = ""
		}

		rasm.Invalidate(n)

		return 1
	}

	return 0
}

// Wheel scrolls overflowing icons or switches pages with Ctrl.
func (n *Sidetabs) Wheel(e *rasm.InputEvent) int {
	if e.Mods&rasm.Ctrl == 0 && e.X < n.X+sideBarW(n) && sideOverflow(n) {
		sideScrollBy(n, -n.StripWheelStep(e))

		return 1
	}

	if e.Mods&rasm.Ctrl != 0 || e.X < n.X+sideBarW(n) {
		d := -1
		if e.Delta > 0 {
			d = 1
		}

		n.SelectTab(n.Current - d)

		return 1
	}

	return 0
}

// Draw paints grouped icons and overflow chevrons.
func (n *Sidetabs) Draw(rd *rasm.Renderer) {
	bw, th := sideBarW(n), sideTabH(n)
	rad := rasm.WidgetRadius(&rd.Theme.Tab)
	rd.Fill(float32(n.X), float32(n.Y), float32(bw), float32(n.H), rd.Theme.TabsBg)

	tx, tw := n.X+1, bw-1
	total := sideTotal(n)
	off := n.PaintOffset(rd, tabstrip.Offset(n.Scroll, total, n.H))
	ov := total > n.H

	if ov {
		rd.ClipPush(n.X, n.Y, bw, n.H)
	}

	top := n.Y - off
	drawSideBackgrounds(rd, n, top, tx, tw, th, rad)

	if n.Current >= 0 && n.Current < len(n.Kids) {
		activeY := rd.Tween("active", float32(sideTabY(n, n.Current)-n.Y), rd.Theme.Motion.Selection)
		rd.RoundBox(
			float32(tx),
			float32(top)+activeY,
			float32(tw),
			float32(th-1),
			rad,
			rasm.CnrAll,
			rasm.RGBA(rd.Theme.Tab.InnerSel),
		)
	}

	ty := top + sideGap(n)
	for i := range n.Kids {
		if sideGroupStart(n, i) {
			ty += sideGap(n)
		}

		rd.Icon(n.ItemIcon(i), float32(tx)+float32(tw)*0.5, float32(ty)+float32(th-1)*0.5, nil, 1, 0)

		ty += th
	}

	if ov {
		drawSideChevrons(rd, n, bw)
		rd.ClipPop()
	}
}

func drawSideBackgrounds(rd *rasm.Renderer, n *Sidetabs, top, tx, tw, th int, rad float32) {
	ty := top + sideGap(n)
	for i := range n.Kids {
		if sideGroupStart(n, i) {
			ty += sideGap(n)
		}

		first := i == 0 || sideGroupStart(n, i)
		last := i == len(n.Kids)-1 || sideGroupStart(n, i+1)
		corners := 0

		if first {
			corners |= rasm.CnrTL | rasm.CnrTR
		}

		if last {
			corners |= rasm.CnrBL | rasm.CnrBR
		}

		c := rasm.RGBA(rd.Theme.Tab.Inner)
		rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, corners, c)

		if last { // the widget emboss under the group
			rd.RoundBox(float32(tx), float32(ty+th-1), float32(tw), 1, 0, 0, rasm.RGBA(rd.Theme.Emboss))
		}

		hover := rd.Tween(i, float32(rasm.Btoi(i == n.Hot && i != n.Current)), rd.Theme.Motion.Hover)
		if hover > 0 {
			for k := range 3 {
				c[k] = min(1, c[k]+15.0/255)
			}

			c[3] *= hover
			rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, rasm.CnrAll, c)
		}

		ty += th
	}
}

func drawSideChevrons(rd *rasm.Renderer, n *Sidetabs, bw int) {
	off, mx, ch := sideOff(n), max(0, sideTotal(n)-n.H), sideChevronH(n)
	if off > 0 {
		tabstrip.DrawChevron(rd, n.X+1, n.Y, bw-1, ch, 't', n.Hot == tabstrip.Prev)
	}

	if off < mx {
		tabstrip.DrawChevron(rd, n.X+1, n.Y+n.H-ch, bw-1, ch, 'v', n.Hot == tabstrip.Next)
	}
}
