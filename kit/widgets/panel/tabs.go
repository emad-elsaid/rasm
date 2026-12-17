// Top tabs and the properties editor's side tabs: page selection,
// hover, Ctrl+wheel cycling and their drawing. Faithful port of
// kit_widgets.c's tabs/sidetabs.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

type tabStrip struct {
	kit.Base
	kit.Selection
	kit.HoverIndex
	kit.ChoiceItems

	seen     int
	revealed bool
	wheelRem float32
}

// Leave clears the hovered tab or chevron.
func (n *tabStrip) Leave() int {
	n.Hot = -1

	return 1
}

func (n *tabStrip) currentPage() *kit.Base {
	return kit.BaseOf(n.Child(n.Current))
}

func (n *tabStrip) selectTab(i int) {
	if i < 0 || i >= len(n.Kids) {
		return
	}
	changed := i != n.Current
	if changed {
		n.Current = i
		kit.Relayout(n)
	}
	n.revealTab(i)
	if changed {
		kit.Emit(n, kit.EvChange, nil, float64(i), 0)
	}
}

// -- overflow scrolling (Go extension, ARCHITECTURE deviation 104) ------

const (
	hotChevronPrev = -2
	hotChevronNext = -3
)

func stripOff(off, total, view int) int {
	return min(max(off, 0), max(0, total-view))
}

func (n *tabStrip) stripPeek() int {
	return kit.RendererOf(n).Unit() / 2
}

func (n *tabStrip) stripPage(view, cw int) int {
	return max(cw, view-2*cw-2*n.stripPeek())
}

// stripReveal scrolls minimally so [p, p+w) is fully visible between the chevrons.
func (n *tabStrip) stripReveal(off, total, view, p, w, cw int) int {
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

func (n *tabStrip) stripWheelStep(e *kit.InputEvent) int {
	if e.WheelY != 0 {
		return kit.ScrollTake(&n.wheelRem, e.WheelY)
	}

	return e.Delta * 2 * kit.RendererOf(n).Unit()
}

// revealTab keeps the selected tab fully visible after a change.
func (n *tabStrip) revealTab(i int) {
	n.seen, n.revealed = i, true
	switch w := n.Widget.(type) {
	case *Sidetabs:
		sideReveal(w, i)
	case *Tabs:
		tabsReveal(kit.RendererOf(w), w, i)
	}
}

func (n *tabStrip) syncReveal() {
	if !n.revealed || n.seen != n.Current {
		n.revealTab(n.Current)
	}
}

func (n *tabStrip) setStrip(field *int, v int) {
	if *field == v {
		return
	}
	*field = v
	kit.Invalidate(n)
}

// Tabs switches pages from a scrollable horizontal strip.
type Tabs struct {
	tabStrip
	kit.HorizontalScroll
}

// WidgetInfo exposes a tab list with a current page index.
func (*Tabs) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "tabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive, Caps: kit.CapCurrent}
}

func tabH(n *Tabs) int {
	return kit.IRound(1.25 * float32(kit.RendererOf(n).Unit()))
}

func tabChevronW(n *Tabs) int {
	return tabH(n)
}

func tabsTotal(rd *kit.Renderer, n *Tabs) int {
	total := 0

	for k, s := range n.Items {
		if k > 0 {
			total += 2
		}
		total += int(rd.TextWidth(s, false)) + 2*kit.RendererOf(n).Unit()
	}

	return total
}

func tabsOff(rd *kit.Renderer, n *Tabs) int {
	return stripOff(n.ScrollX, tabsTotal(rd, n), n.W)
}

func tabsOverflow(rd *kit.Renderer, n *Tabs) bool {
	return tabsTotal(rd, n) > n.W
}

func tabsReveal(rd *kit.Renderer, n *Tabs, i int) {
	if n.W <= 0 || i < 0 || i >= len(n.Items) {
		return
	}
	total := tabsTotal(rd, n)
	x, w := tabGeom(rd, n, i)
	p := x + tabsOff(rd, n) - n.X
	n.setStrip(&n.ScrollX, n.stripReveal(tabsOff(rd, n), total, n.W, p, w, tabChevronW(n)))
}

func tabsScrollBy(rd *kit.Renderer, n *Tabs, d int) {
	n.setStrip(&n.ScrollX, stripOff(tabsOff(rd, n)+d, tabsTotal(rd, n), n.W))
}

// tabsChevron is hotChevronPrev/Next when (x, y) is on a visible chevron, else 0.
func tabsChevron(rd *kit.Renderer, n *Tabs, x, y int) int {
	if y < n.Y || y >= n.Y+tabH(n) || !tabsOverflow(rd, n) {
		return 0
	}
	off, mx, cw := tabsOff(rd, n), max(0, tabsTotal(rd, n)-n.W), tabChevronW(n)
	if off > 0 && x >= n.X && x < n.X+cw {
		return hotChevronPrev
	}
	if off < mx && x >= n.X+n.W-cw && x < n.X+n.W {
		return hotChevronNext
	}

	return 0
}

func tabGeom(rd *kit.Renderer, n *Tabs, i int) (x, w int) {
	labels := n.Items
	xx := n.X - tabsOff(rd, n)

	for k, label := range labels {
		tw := int(rd.TextWidth(label, false)) + 2*kit.RendererOf(n).Unit()
		if k == i {
			return xx, tw
		}
		xx += tw + 2
	}

	return xx, 0
}

// Measure reserves space for the largest page to avoid resizing on selection.
func (n *Tabs) Measure(rd *kit.Renderer) (int, int) {
	pw, ph, tabsW := 0, 0, 0

	for _, c := range n.Kids { // the largest page: switching keeps the size
		w, h := kit.Natural(c, rd)
		pw = max(pw, w)
		ph = max(ph, h)
	}

	for _, s := range n.Items {
		tabsW += int(rd.TextWidth(s, false)) + 2*kit.RendererOf(n).Unit() + 2
	}

	return max(
			min(tabsW, 12*kit.RendererOf(n).Unit()),
			pw,
		), tabH(
			n,
		) + ph // the strip scrolls, it does not force the width
}

// Arrange shows only the current page below the strip.
func (n *Tabs) Arrange(rd *kit.Renderer) {
	th := tabH(n)
	n.setStrip(&n.ScrollX, tabsOff(rd, n))
	n.syncReveal()

	for i, c := range n.Kids {
		if i == n.Current {
			c.SetLayoutVisible(true)
			kit.Arrange(c, n.X, n.Y+th, n.W, max(0, n.H-th), rd)
		} else {
			c.SetLayoutVisible(false)
		}
	}
}

func tabsTabAt(rd *kit.Renderer, n *Tabs, x, y int) int {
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
func (n *Tabs) Hit(x, y int) *kit.Base {
	if y < n.Y+tabH(n) {
		return &n.Base
	}
	if page := n.currentPage(); page != nil {
		return kit.Hit(page, x, y)
	}

	return nil
}

func tabsHot(rd *kit.Renderer, n *Tabs, x, y int) int {
	if c := tabsChevron(rd, n, x, y); c != 0 {
		return c
	}

	return tabsTabAt(rd, n, x, y)
}

// Press selects a tab or pages the strip with a chevron.
func (n *Tabs) Press(e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	switch hot := tabsHot(rd, n, e.X, e.Y); hot {
	case hotChevronPrev:
		tabsScrollBy(rd, n, -n.stripPage(n.W, tabChevronW(n)))
	case hotChevronNext:
		tabsScrollBy(rd, n, n.stripPage(n.W, tabChevronW(n)))
	default:
		n.selectTab(hot)
	}

	return 1
}

// PointerMove tracks the hovered tab or scroll chevron.
func (n *Tabs) PointerMove(e *kit.InputEvent) int {
	hot := tabsHot(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Wheel scrolls an overflowing strip or changes the selected page.
func (n *Tabs) Wheel(e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl != 0 {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		n.selectTab(n.Current - d)

		return 1
	}
	rd := kit.RendererOf(n)
	if e.Y < n.Y+tabH(n) && tabsOverflow(rd, n) {
		tabsScrollBy(rd, n, -n.stripWheelStep(e))

		return 1
	}

	return 0
}

func chevronDraw(rd *kit.Renderer, x, y, w, h int, dir byte, hot bool) {
	wc := rd.Theme.Tab
	if hot {
		kit.WidgetActiveColor(&wc)
	}
	rd.RoundBox(float32(x), float32(y), float32(w), float32(h), 0, 0, kit.RGBA(wc.Inner))
	rd.Tria(float32(x)+float32(w)*0.5, float32(y)+float32(h)*0.5, dir, kit.RGBA(wc.Text), 0)
}

// Draw paints tab labels and available scroll chevrons.
func (n *Tabs) Draw(rd *kit.Renderer) {
	th := tabH(n)
	rad := kit.WidgetRadius(&rd.Theme.Tab)
	ov := tabsOverflow(rd, n)
	if ov {
		rd.ClipPush(n.X, n.Y, n.W, th)
	}

	for i, s := range n.Items {
		tx, tw := tabGeom(rd, n, i)
		active := i == n.Current
		var c [4]float32
		if active {
			c = kit.RGBA(rd.Theme.PanelBack)
		} else {
			w := rd.Theme.Tab
			if i == n.Hot {
				kit.WidgetActiveColor(&w)
			}
			c = kit.RGBA(w.Inner)
		}
		h := th - 2
		if active {
			h += 2
		}
		rd.RoundBox(float32(tx), float32(n.Y+2), float32(tw), float32(h), rad, kit.CnrTL|kit.CnrTR, c)
		tr := kit.R(tx, n.Y+2, tw, th-2)
		col := rd.Theme.Tab.Text
		if active {
			col = rd.Theme.Tab.TextSel
		}
		rd.TextIn(tr, s, col, kit.AlignCenter, false)
	}
	if ov {
		off, mx, cw := tabsOff(rd, n), max(0, tabsTotal(rd, n)-n.W), tabChevronW(n)
		if off > 0 {
			chevronDraw(rd, n.X, n.Y+2, cw, th-2, 'l', n.Hot == hotChevronPrev)
		}
		if off < mx {
			chevronDraw(rd, n.X+n.W-cw, n.Y+2, cw, th-2, 'h', n.Hot == hotChevronNext)
		}
		rd.ClipPop()
	}
	c := kit.RGBA(rd.Theme.PanelBack)
	rd.RoundBox(float32(n.X), float32(n.Y+th), float32(n.W), float32(n.H-th), rad, kit.CnrAll&^kit.CnrTL, c)
}

// DrawTree paints the tab strip and visible page.
func (n *Tabs) DrawTree(rd *kit.Renderer) {
	if !n.Visible() {
		return
	}
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	n.Draw(rd)
	th := tabH(n)
	rd.ClipPush(n.X, n.Y+th, n.W, max(0, n.H-th))

	for _, c := range n.Kids {
		kit.DrawTree(c, rd)
	}
	rd.ClipPop()
}

// A11yItem reports a tab label, selection state and bounds.
func (n *Tabs) A11yItem(i int, r *kit.A11yNode) bool {
	if i >= len(n.Items) {
		return false
	}
	tx, tw := tabGeom(kit.RendererOf(n), n, i)
	r.Role = kit.RoleTab
	r.Name = n.Items[i]
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if i == n.Current {
		r.Flags |= kit.A11ySelected
	}
	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH(n))

	return true
}

// A11yDo selects a tab on an accessibility click.
func (n *Tabs) A11yDo(item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	n.selectTab(item)

	return 1
}

// -- side tabs ---------------------------------------------------------

// Sidetabs switches pages from a vertical strip of grouped icons.
type Sidetabs struct {
	Groups []string
	kit.VerticalScroll
	tabStrip
	kit.IconItems
}

// WidgetInfo exposes the sidebar as a tab list with a current page index.
func (*Sidetabs) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "sidetabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive, Caps: kit.CapCurrent}
}

func sideBarW(n *Sidetabs) int {
	return kit.IRound(1.4 * float32(kit.RendererOf(n).Unit()))
}

func sideTabH(n *Sidetabs) int {
	return kit.IRound(1.4 * float32(kit.RendererOf(n).Unit()))
}

func sideGap(n *Sidetabs) int {
	return kit.IRound(0.5 * float32(kit.RendererOf(n).Unit()))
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
	return stripOff(n.Scroll, sideTotal(n), n.H)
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
	n.setStrip(
		&n.Scroll,
		n.stripReveal(sideOff(n), sideTotal(n), n.H, p, sideTabH(n), sideChevronH(n)),
	)
}

func sideScrollBy(n *Sidetabs, d int) {
	n.setStrip(&n.Scroll, stripOff(sideOff(n)+d, sideTotal(n), n.H))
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
		return hotChevronPrev
	}
	if off < mx && y >= n.Y+n.H-ch {
		return hotChevronNext
	}

	return 0
}

// Measure combines the sidebar width with the current page size.
func (n *Sidetabs) Measure(rd *kit.Renderer) (int, int) {
	pw, ph := 0, 0
	if page := n.currentPage(); page != nil {
		pw, ph = kit.Natural(page, rd)
	}
	rh := ph
	if len(n.Kids) > 0 {
		rh = max(ph, sideTabY(n, len(n.Kids)-1)-n.Y+sideTabH(n)+sideGap(n))
	}

	return sideBarW(n) + pw, rh
}

// Arrange places the current page to the right of the icon strip.
func (n *Sidetabs) Arrange(rd *kit.Renderer) {
	bw := sideBarW(n)
	n.setStrip(&n.Scroll, sideOff(n))
	n.syncReveal()

	for i, c := range n.Kids {
		if i == n.Current {
			c.SetLayoutVisible(true)
			kit.Arrange(c, n.X+bw, n.Y, n.W-bw, n.H, rd)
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
func (n *Sidetabs) Hit(x, y int) *kit.Base {
	if x < n.X+sideBarW(n) {
		return &n.Base
	}
	if page := n.currentPage(); page != nil {
		return kit.Hit(page, x, y)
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
func (n *Sidetabs) Press(e *kit.InputEvent) int {
	switch hot := sidetabsHot(n, e.X, e.Y); hot {
	case hotChevronPrev:
		sideScrollBy(n, -n.stripPage(n.H, sideChevronH(n)))
	case hotChevronNext:
		sideScrollBy(n, n.stripPage(n.H, sideChevronH(n)))
	default:
		n.selectTab(hot)
	}

	return 1
}

// PointerMove updates the hovered icon and its tooltip.
func (n *Sidetabs) PointerMove(e *kit.InputEvent) int {
	hot := sidetabsHot(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		// the tooltip shows the hovered tab's name
		if hot >= 0 {
			n.Desc = n.ItemText(hot)
		} else {
			n.Desc = ""
		}
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Wheel scrolls overflowing icons or switches pages with Ctrl.
func (n *Sidetabs) Wheel(e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl == 0 && e.X < n.X+sideBarW(n) && sideOverflow(n) {
		sideScrollBy(n, -n.stripWheelStep(e))

		return 1
	}
	if e.Mods&kit.Ctrl != 0 || e.X < n.X+sideBarW(n) {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		n.selectTab(n.Current - d)

		return 1
	}

	return 0
}

// Draw paints grouped icons and overflow chevrons.
func (n *Sidetabs) Draw(rd *kit.Renderer) {
	bw, th := sideBarW(n), sideTabH(n)
	rad := kit.WidgetRadius(&rd.Theme.Tab)
	rd.Fill(float32(n.X), float32(n.Y), float32(bw), float32(n.H), rd.Theme.TabsBg)
	tx, tw := n.X+1, bw-1
	ov := sideOverflow(n)
	if ov {
		rd.ClipPush(n.X, n.Y, bw, n.H)
	}

	for i := range n.Kids {
		ty := sideTabYS(n, i)
		first := i == 0 || sideGroupStart(n, i)
		last := i == len(n.Kids)-1 || sideGroupStart(n, i+1)
		corners := 0
		if first {
			corners |= kit.CnrTL | kit.CnrTR
		}
		if last {
			corners |= kit.CnrBL | kit.CnrBR
		}
		c := kit.RGBA(rd.Theme.Tab.Inner)
		rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, corners, c)
		if last { // the widget emboss under the group
			rd.RoundBox(float32(tx), float32(ty+th-1), float32(tw), 1, 0, 0, kit.RGBA(rd.Theme.Emboss))
		}
		active, hot := i == n.Current, i == n.Hot
		if active || hot {
			c = kit.RGBA(rd.Theme.Tab.Inner)
			if active {
				c = kit.RGBA(rd.Theme.Tab.InnerSel)
			} else {
				for k := range 3 {
					c[k] = min(1, c[k]+15.0/255.0) // widget_active_color: inner + 15
				}
			}
			rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, kit.CnrAll, c)
		}
		rd.Icon(n.ItemIcon(i), float32(tx)+float32(tw)*0.5, float32(ty)+float32(th-1)*0.5, nil, 1, 0)
	}
	if ov {
		drawSideChevrons(rd, n, bw)
		rd.ClipPop()
	}
}

func drawSideChevrons(rd *kit.Renderer, n *Sidetabs, bw int) {
	off, mx, ch := sideOff(n), max(0, sideTotal(n)-n.H), sideChevronH(n)
	if off > 0 {
		chevronDraw(rd, n.X+1, n.Y, bw-1, ch, 't', n.Hot == hotChevronPrev)
	}
	if off < mx {
		chevronDraw(rd, n.X+1, n.Y+n.H-ch, bw-1, ch, 'v', n.Hot == hotChevronNext)
	}
}
