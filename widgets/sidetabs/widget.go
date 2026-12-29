// SPDX-License-Identifier: GPL-3.0-or-later

// Package sidetabs switches pages using a vertical icon strip.
package sidetabs

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Sidetabs switches pages from a vertical strip of grouped icons.
type Sidetabs struct {
	rasm.Base
	tabs.Strip

	Tabs      []SideTab
	Scroll    int
	ItemIcons []icons.Icon
	Groups    []string
	buttons   []*rasm.Base
	pending   []*rasm.Base // Page order before layout, with nil slots for new buttons.
	offset    int
}

// SideTab defines one page; an empty Group starts a new tab group.
type SideTab struct {
	Icon  icons.Icon
	Title string
	Page  rasm.Widget
	Group bool
}

// Init binds the vertical strip and attaches its initial pages and selectors.
func (n *Sidetabs) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, n.Component())
	n.InitFor(&n.Base, func(i int) { sideReveal(n, i) }, n.reorder, n.moveStrip)

	pages, current := n.Tabs, n.Current

	n.Tabs = nil

	byPage := make(map[*rasm.Base]SideTab, len(pages))
	for _, p := range pages {
		page := rasm.BaseOf(p.Page)
		if page == nil {
			p.Page = &column.Column{}
			page = p.Page.BaseWidget()
		}

		if _, seen := byPage[page]; seen {
			continue
		}

		byPage[page] = p
		if page.Parent() != &n.Base {
			n.Add(p.Page)
		}
	}

	attached := n.Pages()

	n.ItemIcons = make([]icons.Icon, len(attached))
	n.Groups = make([]string, len(attached))

	for i, page := range attached {
		p := byPage[page]

		n.ItemIcons[i] = p.Icon
		n.Groups[i] = "0"

		if p.Group {
			n.Groups[i] = "1"
		}
	}

	n.Configure(current, func(page *rasm.Base) string { return byPage[page].Title })

	n.pending = nil

	for i := range attached {
		n.buttons = append(n.buttons, n.addButton(i))
	}
}

// Detach hides a departing page's selector until layout reconciles the strip.
func (n *Sidetabs) Detach(child *rasm.Base) {
	i := slices.Index(n.Pages(), child)
	buttons := n.buttonOrder()

	if i >= 0 && i < len(buttons) && buttons[i] != nil {
		buttons[i].SetLayoutVisible(false)
	}
}

// Detached releases a removed strip button and its layout slot.
func (n *Sidetabs) Detached(child *rasm.Base) {
	n.Strip.Detached(child)

	if i := slices.Index(n.buttons, child); i >= 0 {
		child.SetLayoutVisible(true)

		if n.pending == nil {
			n.pending = slices.Clone(n.buttons)
		}

		if j := slices.Index(n.pending, child); j >= 0 {
			n.pending[j] = nil
		}

		n.buttons = slices.Delete(n.buttons, i, i+1)
	}
}

// SetScroll sets the vertical strip offset in pixels.
func (n *Sidetabs) SetScroll(px int) {
	n.SetStrip(&n.Scroll, px)
	n.Relayout()
}

// SetIcons copies the icons in page order.
func (n *Sidetabs) SetIcons(items []icons.Icon) {
	n.PageCount()

	n.ItemIcons = slices.Clone(items)
	n.Relayout()
	n.Invalidate()
}

// ItemIcon returns the page icon or the zero icon for an invalid index.
func (n *Sidetabs) ItemIcon(i int) icons.Icon {
	n.PageCount()

	return n.iconAt(i)
}

// SetGroups assigns a group label to each page.
func (n *Sidetabs) SetGroups(groups []string) {
	n.PageCount()
	n.Stale()

	n.Groups = append([]string(nil), groups...)
	n.Invalidate()
	n.Relayout()
}

// Metadata exposes the sidebar as a tab list with a current page index.
func (*Sidetabs) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "sidetabs",
		A11yRole: a11y.RoleTabList,
		Flags:    rasm.ClsInteractive,
	}
}

func sideBarW(n *Sidetabs) int {
	return scalar.IRound(n.Box().LayoutRect.Xmin+1.4*rasm.RendererOf(n).LayoutUnit()) - n.Box().X
}

func sideTabH(n *Sidetabs) int {
	return scalar.IRound(1.4 * rasm.RendererOf(n).LayoutUnit())
}

func sideGroupStart(n *Sidetabs, i int) bool {
	groups := n.Groups

	return i > 0 && i < len(groups) && len(groups[i]) > 0 && groups[i][0] == '1'
}

func sideTabY(n *Sidetabs, i int) int {
	return n.buttons[i].Box().Y + n.offset
}

func sideTotal(n *Sidetabs) int {
	for _, b := range slices.Backward(n.buttons) {
		if b.Parent() == &n.Base {
			return n.offset + scalar.IRound(
				b.Box().LayoutRect.Ymax-n.Box().LayoutRect.Ymin+rasm.RendererOf(n).LayoutUnit()/2,
			)
		}
	}

	return 0
}

func sideOff(n *Sidetabs) int {
	return tabs.Offset(n.DisplayOffset(n.Scroll), sideTotal(n), n.Box().H)
}

func sideOverflow(n *Sidetabs) bool {
	return sideTotal(n) > n.Box().H
}

func sideChevronH(n *Sidetabs) int {
	return sideBarW(n)
}

func sideReveal(n *Sidetabs, i int) {
	if n.Box().H <= 0 || !n.activeButton(i) {
		return
	}

	p := sideTabY(n, i) - n.Box().Y
	n.SetStrip(
		&n.Scroll,
		n.StripReveal(sideOff(n), sideTotal(n), n.Box().H, p, sideTabH(n), sideChevronH(n)),
	)
}

func sideScrollBy(n *Sidetabs, d int) {
	n.SetStrip(&n.Scroll, tabs.Offset(sideOff(n)+d, sideTotal(n), n.Box().H))
}

func sideChevron(n *Sidetabs, x, y int) int {
	if x < n.Box().X || x >= n.Box().X+sideBarW(n) {
		return 0
	}

	total := sideTotal(n)
	off := tabs.Offset(n.DisplayOffset(n.Scroll), total, n.Box().H)

	return tabs.Chevron(y-n.Box().Y, off, total, n.Box().H, sideChevronH(n))
}

func sideMetrics(rd *rasm.Renderer) (size, gap float32) {
	return 1.4 * rd.LayoutUnit(), rd.LayoutUnit() / 2
}

// Layout combines the current page size with the full grouped strip.
func (n *Sidetabs) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	size, gap := sideMetrics(rd)
	page, count, order := n.PageLayout()

	var pw, ph float32

	if page != nil {
		pw, ph = rasm.Layout(page, rd, rasm.Loose(max(0, limits.MaxWidth-size))).Preferred()
	}

	if count > 0 {
		height = 2*gap + float32(count)*size
		for i := 1; i < count; i++ {
			index := i
			if order != nil {
				index = order[i]
			}

			if index >= 0 && index < len(n.Groups) && len(n.Groups[index]) > 0 && n.Groups[index][0] == '1' {
				height += gap
			}
		}
	}

	width, height = size+pw, max(ph, height)

	cw, ch := limits.Clamp(width, height)

	if page != nil {
		rd.Place(rasm.Layout(page, rd, rasm.Tight(max(0, cw-size), ch)), size, 0)
	}

	return width, height
}

// Placed positions the current page to the right of the icon strip.
func (n *Sidetabs) Placed(rd *rasm.Renderer) {
	titles := n.syncButtons()

	r := n.Box().LayoutRect
	bw, gap := sideMetrics(rd)
	y := r.Ymin + gap

	for i, child := range n.activeButtons {
		child.SetLayoutVisible(true)

		b := rasm.As[*button.Button](child)

		if icon := n.iconAt(i); b.Icon != icon {
			b.Icon = icon
			b.Redraw()
		}

		if title := titles[i]; b.TooltipText() != title {
			b.SetTooltip(tooltip.Text(title))
		}

		if sideGroupStart(n, i) {
			y += gap
		}

		rasm.Layout(child, rd, rasm.Tight(bw, bw)).At(rd, r.Xmin, y)

		y += bw
	}

	n.offset = 0

	n.SyncReveal(&n.Scroll, sideTotal(n), n.Box().H)
	n.SyncPage()

	n.moveStrip(sideOff(n))
}

// Hit routes hits to the icon strip or current page.
func (n *Sidetabs) Hit(x, y int) *rasm.Base {
	if x < n.Box().X+sideBarW(n) {
		if sideChevron(n, x, y) == 0 {
			for _, b := range n.activeButtons {
				if hit := rasm.Hit(b, x, y); hit != nil {
					return hit
				}
			}
		}

		return &n.Base
	}

	if page := n.CurrentPage(); page != nil {
		return rasm.Hit(page, x, y)
	}

	return nil
}

// Press scrolls by a sidebar page when a chevron is pressed.
func (n *Sidetabs) Press(e *input.Event) int {
	if hot := sideChevron(n, e.X, e.Y); hot != 0 {
		n.PageStrip(&n.Scroll, hot, sideTotal(n), n.Box().H, sideChevronH(n))
	}

	return 1
}

// PointerMove updates the hovered chevron.
func (n *Sidetabs) PointerMove(e *input.Event) int {
	hot := sideChevron(n, e.X, e.Y)
	if hot == 0 {
		hot = -1
	}

	return n.Hover(hot)
}

// Wheel scrolls overflowing icons or switches pages with Ctrl.
func (n *Sidetabs) Wheel(e *input.Event) int {
	if e.Mods&input.Ctrl == 0 && e.X < n.Box().X+sideBarW(n) && sideOverflow(n) {
		sideScrollBy(n, -n.StripWheelStep(e))

		return 1
	}

	if e.Mods&input.Ctrl != 0 || e.X < n.Box().X+sideBarW(n) {
		return n.Cycle(e.Delta)
	}

	return 0
}

// DrawTree paints the grouped buttons beneath the chevrons and draws the active page.
func (n *Sidetabs) DrawTree(rd *rasm.Renderer) {
	bw, th := sideBarW(n), sideTabH(n)
	rad := rasm.WidgetRadius(&rd.Theme.Tab)
	rd.Fill(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(bw), float32(rd.Bounds.H), rd.Theme.TabsBg)

	tx, tw := rd.Bounds.X+1, bw-1
	total := sideTotal(n)
	off := n.DisplayOffset(tabs.Offset(n.Scroll, total, rd.Bounds.H))
	ov := total > rd.Bounds.H

	if ov {
		rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, bw, rd.Bounds.H)
	}

	drawSideBackgrounds(rd, n, tx, tw, rad)

	if n.activeButton(n.Current) {
		activeY := rd.Tween("active", float32(sideTabY(n, n.Current)-n.Box().Y), rd.Theme.Motion.Selection)
		rd.RoundBox(
			float32(tx),
			float32(rd.Bounds.Y-off)+activeY,
			float32(tw),
			float32(th-1),
			rad,
			rasm.CnrAll,
			colors.RGBA(rd.Theme.Tab.InnerSel),
		)
	}

	for _, b := range n.activeButtons {
		rasm.DrawTree(b, rd)
	}

	if ov {
		drawSideChevrons(rd, n, bw)
		rd.ClipPop()
	}

	if page, _, _ := n.PageLayout(); page != nil {
		rasm.DrawTree(page, rd)
	}
}

func (n *Sidetabs) moveStrip(offset int) {
	if n.offset == offset {
		return
	}

	for _, b := range n.activeButtons {
		b.ShiftTree(0, n.offset-offset)
	}

	n.offset = offset
}

func (n *Sidetabs) activeButton(i int) bool {
	return i >= 0 && i < len(n.buttons) && n.buttons[i].Parent() == &n.Base
}

func (n *Sidetabs) activeButtons(yield func(int, *rasm.Base) bool) {
	for i, b := range n.buttons {
		if b.Parent() == &n.Base && !yield(i, b) {
			return
		}
	}
}

func drawSideBackgrounds(rd *rasm.Renderer, n *Sidetabs, tx, tw int, rad float32) {
	for i, b := range n.activeButtons {
		ty, th := b.Box().Y+rd.Offset().Y, b.Box().H

		first := i == 0 || sideGroupStart(n, i)
		last := i == len(n.buttons)-1 || sideGroupStart(n, i+1)
		corners := 0

		if first {
			corners |= rasm.CnrTL | rasm.CnrTR
		}

		if last {
			corners |= rasm.CnrBL | rasm.CnrBR
		}

		c := colors.RGBA(rd.Theme.Tab.Inner)
		rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, corners, c)

		if last { // the widget emboss under the group
			rd.RoundBox(float32(tx), float32(ty+th-1), float32(tw), 1, 0, 0, colors.RGBA(rd.Theme.Emboss))
		}

		hover := rd.Tween(i, float32(scalar.Btoi(b.Hovered() && i != n.Current)), rd.Theme.Motion.Hover)
		if hover > 0 {
			for k := range 3 {
				c[k] = min(1, c[k]+15.0/255)
			}

			c[3] *= hover
			rd.RoundBox(float32(tx), float32(ty), float32(tw), float32(th-1), rad, rasm.CnrAll, c)
		}
	}
}

func drawSideChevrons(rd *rasm.Renderer, n *Sidetabs, bw int) {
	off, mx, ch := sideOff(n), max(0, sideTotal(n)-rd.Bounds.H), sideChevronH(n)
	if off > 0 {
		tabs.DrawChevron(rd, rd.Bounds.X+1, rd.Bounds.Y, bw-1, ch, 't', n.Hot == tabs.Prev)
	}

	if off < mx {
		tabs.DrawChevron(rd, rd.Bounds.X+1, rd.Bounds.Y+rd.Bounds.H-ch, bw-1, ch, 'v', n.Hot == tabs.Next)
	}
}

func (n *Sidetabs) iconAt(i int) icons.Icon {
	if i < 0 || i >= len(n.ItemIcons) {
		return icons.Icon{}
	}

	return n.ItemIcons[i]
}

func (n *Sidetabs) buttonOrder() []*rasm.Base {
	if n.pending != nil {
		return n.pending
	}

	return n.buttons
}

func (n *Sidetabs) clickButton(b *rasm.Base) {
	n.PageCount()
	n.SelectTab(slices.Index(n.buttonOrder(), b))
}

func (n *Sidetabs) addButton(i int) *rasm.Base {
	b := &button.Button{Icon: n.iconAt(i), Tooltip: tooltip.Text(n.Items[i]), Flat: true}

	b.OnClick = func() { n.clickButton(&b.Base) }
	n.AddControl(rasm.InitWidget(b))

	return &b.Base
}

func (n *Sidetabs) reorder(order []int) {
	marks := make([]icons.Icon, len(order))
	groups := make([]string, len(order))
	buttons := make([]*rasm.Base, len(order))
	old := n.buttonOrder()

	for i, j := range order {
		marks[i] = n.iconAt(j)
		if j >= 0 && j < len(n.Groups) {
			groups[i] = n.Groups[j]
		}

		if j >= 0 && j < len(old) {
			buttons[i] = old[j]
		}
	}

	n.pending, n.ItemIcons, n.Groups = buttons, marks, groups
}

func (n *Sidetabs) removeObsoleteButtons() bool {
	kept := make(map[*rasm.Base]bool, len(n.pending))
	for _, b := range n.pending {
		kept[b] = true
	}

	var obsolete []*rasm.Base

	for _, b := range slices.Backward(n.buttons) {
		if !kept[b] {
			obsolete = append(obsolete, b)
		}
	}

	for _, b := range obsolete {
		if slices.Contains(n.buttons, b) {
			n.Remove(b)
		}
	}

	return len(obsolete) > 0
}

func (n *Sidetabs) syncButtons() []string {
	titles := n.Titles()
	if n.pending == nil && len(n.buttons) == len(titles) {
		return titles
	}

	for n.pending != nil && n.removeObsoleteButtons() {
		titles = n.Titles()
	}

	buttons := n.buttonOrder()
	for len(buttons) < len(titles) {
		buttons = append(buttons, nil)
	}

	for i, child := range buttons {
		if child != nil {
			continue
		}

		buttons[i] = n.addButton(i)
	}

	n.buttons, n.pending = buttons, nil
	if !n.orderChildren() {
		n.pending = slices.Clone(buttons)
	}

	return titles
}

func (n *Sidetabs) orderChildren() bool {
	pages := n.Pages()
	for i, page := range pages {
		if n.ChildBase(i) != page && !n.placeChild(page, i) {
			return false
		}
	}

	for i, b := range n.buttons {
		current := n.ChildBase(len(pages) + i)
		if current == b {
			continue
		}

		if n.ChildBase(len(pages)+i+1) == b && current.Parent() == &n.Base {
			if j := slices.Index(n.buttons, current); j > i {
				n.Move(current, len(pages)+j)

				continue
			}
		}

		if !n.placeChild(b, len(pages)+i) {
			return false
		}
	}

	return true
}

func (n *Sidetabs) placeChild(child *rasm.Base, slot int) bool {
	if child.Parent() == &n.Base {
		return n.Move(child, slot)
	}

	// Moving a borrowed child would dismiss its popup, so shift its siblings instead.
	for i := n.ChildIndex(child); i > slot; i-- {
		prev := n.ChildBase(i - 1)
		if prev.Parent() != &n.Base {
			return false
		}

		n.Move(prev, i)
	}

	return true
}
