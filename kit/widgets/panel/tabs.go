// Top tabs and the properties editor's side tabs: page selection,
// hover, Ctrl+wheel cycling and their drawing. Faithful port of
// kit_widgets.c's tabs/sidetabs.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

func currentPage(n *kit.Node) *kit.Node {
	if n.Current >= 0 && n.Current < len(n.Kids) {
		return n.Kids[n.Current]
	}

	return nil
}

func tabsSelect(n *kit.Node, i int) {
	if i < 0 || i >= len(n.Kids) {
		return
	}
	changed := i != n.Current
	if changed {
		n.Current = i
		kit.Relayout(n)
	}
	revealTab(n, i)
	if changed {
		kit.Emit(n, kit.EvChange, nil, float64(i), 0)
	}
}

// -- overflow scrolling (Go extension, ARCHITECTURE deviation 104) ------

const (
	hotChevronPrev = -2
	hotChevronNext = -3
)

type stripState struct {
	seen     int
	ok       bool
	wheelRem float32
}

func stripOff(off, total, view int) int {
	return min(max(off, 0), max(0, total-view))
}

func stripPeek(n *kit.Node) int {
	return kit.RendererOf(n).Unit() / 2
}

func stripPage(n *kit.Node, view, cw int) int {
	return max(cw, view-2*cw-2*stripPeek(n))
}

// stripReveal scrolls minimally so [p, p+w) is fully visible between the chevrons.
func stripReveal(n *kit.Node, off, total, view, p, w, cw int) int {
	mx := max(0, total-view)
	l, r := 0, 0
	if off > 0 {
		l = cw
	}
	if off < mx {
		r = cw
	}
	if p-off < l {
		off = p - cw - stripPeek(n)
	} else if p+w-off > view-r {
		off = p + w - view + cw + stripPeek(n)
	}

	return min(max(off, 0), mx)
}

func stripWheelStep(n *kit.Node, e *kit.InputEvent) int {
	if e.WheelY != 0 {
		return kit.ScrollTake(&stateOf(n).wheelRem, e.WheelY)
	}

	return e.Delta * 2 * kit.RendererOf(n).Unit()
}

func stateOf(n *kit.Node) *stripState {
	if kit.Is[*Tabs](n) {
		return &n.Widget.(*Tabs).strip
	}

	return &n.Widget.(*Sidetabs).strip
}

// revealTab keeps the selected tab fully visible after a change.
func revealTab(n *kit.Node, i int) {
	st := stateOf(n)
	st.seen, st.ok = i, true
	if kit.Is[*Sidetabs](n) {
		sideReveal(n, i)
	} else {
		tabsReveal(kit.RendererOf(n), n, i)
	}
}

func syncReveal(n *kit.Node) {
	if st := stateOf(n); !st.ok || st.seen != n.Current {
		revealTab(n, n.Current)
	}
}

func setStrip(n *kit.Node, field *int, v int) {
	if *field == v {
		return
	}
	*field = v
	kit.Invalidate(n)
}

func tabH(n *kit.Node) int {
	return kit.IRound(1.25 * float32(kit.RendererOf(n).Unit()))
}

func tabChevronW(n *kit.Node) int {
	return tabH(n)
}

func tabsTotal(rd *kit.Renderer, n *kit.Node) int {
	total := 0

	for k, s := range n.Items.V {
		if k > 0 {
			total += 2
		}
		total += int(rd.TextWidth(s, false)) + 2*kit.RendererOf(n).Unit()
	}

	return total
}

func tabsOff(rd *kit.Renderer, n *kit.Node) int {
	return stripOff(n.ScrollX, tabsTotal(rd, n), n.W)
}

func tabsOverflow(rd *kit.Renderer, n *kit.Node) bool {
	return tabsTotal(rd, n) > n.W
}

func tabsReveal(rd *kit.Renderer, n *kit.Node, i int) {
	if n.W <= 0 || i < 0 || i >= len(n.Items.V) {
		return
	}
	total := tabsTotal(rd, n)
	x, w := tabGeom(rd, n, i)
	p := x + tabsOff(rd, n) - n.X
	setStrip(n, &n.ScrollX, stripReveal(n, tabsOff(rd, n), total, n.W, p, w, tabChevronW(n)))
}

func tabsScrollBy(rd *kit.Renderer, n *kit.Node, d int) {
	setStrip(n, &n.ScrollX, stripOff(tabsOff(rd, n)+d, tabsTotal(rd, n), n.W))
}

// tabsChevron is hotChevronPrev/Next when (x, y) is on a visible chevron, else 0.
func tabsChevron(rd *kit.Renderer, n *kit.Node, x, y int) int {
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

func tabGeom(rd *kit.Renderer, n *kit.Node, i int) (x, w int) {
	xx := n.X - tabsOff(rd, n)
	for k := range len(n.Items.V) {
		tw := int(rd.TextWidth(n.Items.V[k], false)) + 2*kit.RendererOf(n).Unit()
		if k == i {
			return xx, tw
		}
		xx += tw + 2
	}

	return xx, 0
}

// Measure reserves space for the largest page to avoid resizing on selection.
func (widget *Tabs) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	pw, ph, tabsW := 0, 0, 0

	for _, c := range n.Kids { // the largest page: switching keeps the size
		w, h := kit.Natural(c, rd)
		pw = max(pw, w)
		ph = max(ph, h)
	}

	for _, s := range n.Items.V {
		tabsW += int(rd.TextWidth(s, false)) + 2*kit.RendererOf(n).Unit() + 2
	}

	return max(
			min(tabsW, 12*kit.RendererOf(n).Unit()),
			pw,
		), tabH(
			n,
		) + ph // the strip scrolls, it does not force the width
}

func tabsArrange(rd *kit.Renderer, n *kit.Node) {
	th := tabH(n)
	setStrip(n, &n.ScrollX, tabsOff(rd, n))
	syncReveal(n)

	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= kit.NFVisible
			kit.Arrange(c, n.X, n.Y+th, n.W, max(0, n.H-th), rd)
		} else {
			c.Flags &^= kit.NFVisible
		}
	}
}

func tabsTabAt(rd *kit.Renderer, n *kit.Node, x, y int) int {
	if y >= n.Y+tabH(n) || x < n.X || x >= n.X+n.W || tabsChevron(rd, n, x, y) != 0 {
		return -1
	}

	for i := range len(n.Items.V) {
		tx, tw := tabGeom(rd, n, i)
		if x >= tx && x < tx+tw {
			return i
		}
	}

	return -1
}

// Hit routes hits to the tab strip or current page.
func (widget *Tabs) Hit(x, y int) *kit.Node {
	n := widget.BaseWidget()
	if y < n.Y+tabH(n) {
		return n
	}
	if page := currentPage(n); page != nil {
		return kit.Hit(page, x, y)
	}

	return nil
}

func tabsHot(rd *kit.Renderer, n *kit.Node, x, y int) int {
	if c := tabsChevron(rd, n, x, y); c != 0 {
		return c
	}

	return tabsTabAt(rd, n, x, y)
}

func tabsPress(n *kit.Node, e *kit.InputEvent) int {
	rd := kit.RendererOf(n)
	switch hot := tabsHot(rd, n, e.X, e.Y); hot {
	case hotChevronPrev:
		tabsScrollBy(rd, n, -stripPage(n, n.W, tabChevronW(n)))
	case hotChevronNext:
		tabsScrollBy(rd, n, stripPage(n, n.W, tabChevronW(n)))
	default:
		tabsSelect(n, hot)
	}

	return 1
}

func tabsMove(n *kit.Node, e *kit.InputEvent) int {
	hot := tabsHot(kit.RendererOf(n), n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

func tabsLeave(n *kit.Node) int {
	n.Hot = -1

	return 1
}

func tabsWheel(n *kit.Node, e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl != 0 {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)

		return 1
	}
	rd := kit.RendererOf(n)
	if e.Y < n.Y+tabH(n) && tabsOverflow(rd, n) {
		tabsScrollBy(rd, n, -stripWheelStep(n, e))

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

func tabsDraw(rd *kit.Renderer, n *kit.Node) {
	th := tabH(n)
	rad := kit.WidgetRadius(&rd.Theme.Tab)
	ov := tabsOverflow(rd, n)
	if ov {
		rd.ClipPush(n.X, n.Y, n.W, th)
	}

	for i, s := range n.Items.V {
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
func (widget *Tabs) DrawTree(rd *kit.Renderer) {
	n := widget.BaseWidget()
	if !n.Visible() {
		return
	}
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	tabsDraw(rd, n)
	th := tabH(n)
	rd.ClipPush(n.X, n.Y+th, n.W, max(0, n.H-th))

	for _, c := range n.Kids {
		kit.DrawTree(c, rd)
	}
	rd.ClipPop()
}

// -- side tabs ---------------------------------------------------------

func sideBarW(n *kit.Node) int {
	return kit.IRound(1.4 * float32(kit.RendererOf(n).Unit()))
}

func sideTabH(n *kit.Node) int {
	return kit.IRound(1.4 * float32(kit.RendererOf(n).Unit()))
}

func sideGap(n *kit.Node) int {
	return kit.IRound(0.5 * float32(kit.RendererOf(n).Unit()))
}

func sideGroupStart(n *kit.Node, i int) bool {
	return i > 0 && i < len(n.Shortcuts.V) && len(n.Shortcuts.V[i]) > 0 && n.Shortcuts.V[i][0] == '1'
}

func sideTabY(n *kit.Node, i int) int {
	y := n.Y + sideGap(n)
	for k := 1; k <= i; k++ {
		y += sideTabH(n)
		if sideGroupStart(n, k) {
			y += sideGap(n)
		}
	}

	return y
}

func sideTotal(n *kit.Node) int {
	if len(n.Kids) == 0 {
		return 0
	}

	return sideTabY(n, len(n.Kids)-1) - n.Y + sideTabH(n) + sideGap(n)
}

func sideOff(n *kit.Node) int {
	return stripOff(n.Scroll, sideTotal(n), n.H)
}

func sideOverflow(n *kit.Node) bool {
	return sideTotal(n) > n.H
}

func sideChevronH(n *kit.Node) int {
	return sideBarW(n)
}

func sideTabYS(n *kit.Node, i int) int {
	return sideTabY(n, i) - sideOff(n)
}

func sideReveal(n *kit.Node, i int) {
	if n.H <= 0 || i < 0 || i >= len(n.Kids) {
		return
	}
	p := sideTabY(n, i) - n.Y
	setStrip(n, &n.Scroll, stripReveal(n, sideOff(n), sideTotal(n), n.H, p, sideTabH(n), sideChevronH(n)))
}

func sideScrollBy(n *kit.Node, d int) {
	setStrip(n, &n.Scroll, stripOff(sideOff(n)+d, sideTotal(n), n.H))
}

func sideChevron(n *kit.Node, x, y int) int {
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
func (widget *Sidetabs) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	pw, ph := 0, 0
	if page := currentPage(n); page != nil {
		pw, ph = kit.Natural(page, rd)
	}
	rh := ph
	if len(n.Kids) > 0 {
		rh = max(ph, sideTabY(n, len(n.Kids)-1)-n.Y+sideTabH(n)+sideGap(n))
	}

	return sideBarW(n) + pw, rh
}

func sidetabsArrange(rd *kit.Renderer, n *kit.Node) {
	bw := sideBarW(n)
	setStrip(n, &n.Scroll, sideOff(n))
	syncReveal(n)

	for i, c := range n.Kids {
		if i == n.Current {
			c.Flags |= kit.NFVisible
			kit.Arrange(c, n.X+bw, n.Y, n.W-bw, n.H, rd)
		} else {
			c.Flags &^= kit.NFVisible
		}
	}
}

func sidetabsTabAt(n *kit.Node, x, y int) int {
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
func (widget *Sidetabs) Hit(x, y int) *kit.Node {
	n := widget.BaseWidget()
	if x < n.X+sideBarW(n) {
		return n
	}
	if page := currentPage(n); page != nil {
		return kit.Hit(page, x, y)
	}

	return nil
}

func sidetabsHot(n *kit.Node, x, y int) int {
	if c := sideChevron(n, x, y); c != 0 {
		return c
	}

	return sidetabsTabAt(n, x, y)
}

func sidetabsPress(n *kit.Node, e *kit.InputEvent) int {
	switch hot := sidetabsHot(n, e.X, e.Y); hot {
	case hotChevronPrev:
		sideScrollBy(n, -stripPage(n, n.H, sideChevronH(n)))
	case hotChevronNext:
		sideScrollBy(n, stripPage(n, n.H, sideChevronH(n)))
	default:
		tabsSelect(n, hot)
	}

	return 1
}

// PointerMove updates the hovered icon and its tooltip.
func (widget *Sidetabs) PointerMove(e *kit.InputEvent) int {
	n := widget.BaseWidget()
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

func sidetabsWheel(n *kit.Node, e *kit.InputEvent) int {
	if e.Mods&kit.Ctrl == 0 && e.X < n.X+sideBarW(n) && sideOverflow(n) {
		sideScrollBy(n, -stripWheelStep(n, e))

		return 1
	}
	if e.Mods&kit.Ctrl != 0 || e.X < n.X+sideBarW(n) {
		d := -1
		if e.Delta > 0 {
			d = 1
		}
		tabsSelect(n, n.Current-d)

		return 1
	}

	return 0
}

func sidetabsDraw(rd *kit.Renderer, n *kit.Node) {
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

func drawSideChevrons(rd *kit.Renderer, n *kit.Node, bw int) {
	off, mx, ch := sideOff(n), max(0, sideTotal(n)-n.H), sideChevronH(n)
	if off > 0 {
		chevronDraw(rd, n.X+1, n.Y, bw-1, ch, 't', n.Hot == hotChevronPrev)
	}
	if off < mx {
		chevronDraw(rd, n.X+1, n.Y+n.H-ch, bw-1, ch, 'v', n.Hot == hotChevronNext)
	}
}

// A11yItem reports a tab label, selection state and bounds.
func (widget *Tabs) A11yItem(i int, r *kit.A11yNode) bool {
	n := widget.BaseWidget()
	if i >= len(n.Items.V) {
		return false
	}
	tx, tw := tabGeom(kit.RendererOf(n), n, i)
	r.Role = kit.RoleTab
	r.Name = n.Items.V[i]
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if i == n.Current {
		r.Flags |= kit.A11ySelected
	}
	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH(n))

	return true
}

// A11yDo selects a tab on an accessibility click.
func (widget *Tabs) A11yDo(item, action int) int {
	n := widget.BaseWidget()
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	tabsSelect(n, item)

	return 1
}

// Tabs switches pages from a scrollable horizontal strip.
type Tabs struct {
	kit.Base
	strip stripState
}

// Leave clears the hovered tab or chevron.
func (widget *Tabs) Leave() int {
	return tabsLeave(&widget.Base)
}

// Arrange shows only the current page below the strip.
func (widget *Tabs) Arrange(rd *kit.Renderer) {
	tabsArrange(rd, &widget.Base)
}

// Draw paints tab labels and available scroll chevrons.
func (widget *Tabs) Draw(rd *kit.Renderer) {
	tabsDraw(rd, &widget.Base)
}

// Press selects a tab or pages the strip with a chevron.
func (widget *Tabs) Press(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return tabsPress(n, e)
}

// PointerMove tracks the hovered tab or scroll chevron.
func (widget *Tabs) PointerMove(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return tabsMove(n, e)
}

// Wheel scrolls an overflowing strip or changes the selected page.
func (widget *Tabs) Wheel(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return tabsWheel(n, e)
}

// Sidetabs switches pages from a vertical strip of grouped icons.
type Sidetabs struct {
	kit.Base
	kit.IconItems
	strip stripState
}

// Leave clears the hovered sidebar item.
func (widget *Sidetabs) Leave() int {
	return tabsLeave(&widget.Base)
}

// Arrange places the current page to the right of the icon strip.
func (widget *Sidetabs) Arrange(rd *kit.Renderer) {
	n := widget.BaseWidget()
	sidetabsArrange(rd, n)
}

// Draw paints grouped icons and overflow chevrons.
func (widget *Sidetabs) Draw(rd *kit.Renderer) {
	sidetabsDraw(rd, &widget.Base)
}

// Press selects a page or scrolls by a sidebar page.
func (widget *Sidetabs) Press(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return sidetabsPress(n, e)
}

// Wheel scrolls overflowing icons or switches pages with Ctrl.
func (widget *Sidetabs) Wheel(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return sidetabsWheel(n, e)
}

// WidgetInfo exposes a tab list with a current page index.
func (*Tabs) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "tabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive, Caps: kit.CapCurrent}
}

// WidgetInfo exposes the sidebar as a tab list with a current page index.
func (*Sidetabs) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "sidetabs", A11yRole: kit.RoleTabList, Flags: kit.ClsInteractive, Caps: kit.CapCurrent}
}
