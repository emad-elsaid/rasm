// SPDX-License-Identifier: GPL-3.0-or-later

// Package tabs switches pages using a horizontal tab strip.
package tabs

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Tabs switches pages from a scrollable horizontal strip.
type Tabs struct {
	Tabs []Tab
	rasm.Base
	Strip
	ScrollX int
	caption text.Text
}

// Tab is one Tabs page.
type Tab struct {
	Title string
	Page  rasm.Widget
}

// Init binds the horizontal strip and attaches its initial pages.
func (n *Tabs) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, n.Mixed())
	n.caption.Decorate()
	n.InitFor(&n.Base, func(i int) { tabsReveal(rasm.RendererOf(n), n, i) }, nil)

	pages, current := n.Tabs, n.Current

	n.Tabs = nil
	if n.Items == nil {
		n.Items = make([]string, len(pages))
		for i, p := range pages {
			n.Items[i] = p.Title
		}
	}

	byPage := make(map[*rasm.Base]string, len(pages))
	for _, p := range pages {
		page := rasm.BaseOf(p.Page)
		if page == nil {
			p.Page = &column.Column{}
			page = p.Page.BaseWidget()
		}

		if _, seen := byPage[page]; seen {
			continue
		}

		byPage[page] = p.Title
		if page.Parent() != &n.Base {
			n.Add(p.Page)
		}
	}

	n.Configure(current, func(page *rasm.Base) string { return byPage[page] })
}

// ChildCount includes the caption after the movable children.
func (n *Tabs) ChildCount() int {
	return n.Members().ChildCount() + 1
}

// Child returns a page, a strip control or the trailing caption.
func (n *Tabs) Child(i int) rasm.Widget {
	if i == n.Members().ChildCount() {
		return &n.caption
	}

	return n.Members().Child(i)
}

// SetScrollX sets the horizontal strip offset in pixels.
func (n *Tabs) SetScrollX(px int) {
	n.ScrollX = px
	n.Relayout()
	n.Invalidate()
}

// WidgetInfo exposes a tab list with a current page index.
func (*Tabs) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "tabs", A11yRole: a11y.RoleTabList, Flags: rasm.ClsInteractive}
}

func tabH(n *Tabs) int {
	return scalar.IRound(n.LayoutRect.Ymin+1.25*rasm.RendererOf(n).LayoutUnit()) - n.Y
}

func tabChevronW(n *Tabs) int {
	return tabH(n)
}

func tabWidth(rd *rasm.Renderer, title string) int {
	return int(text.PlainWidth(rd, title)) + 2*rd.Unit()
}

func tabsTotal(rd *rasm.Renderer, n *Tabs) int {
	total := 0

	for k, s := range n.labels() {
		if k > 0 {
			total += 2
		}

		total += tabWidth(rd, s)
	}

	return total
}

func tabsOff(rd *rasm.Renderer, n *Tabs) int {
	return Offset(n.DisplayOffset(n.ScrollX), tabsTotal(rd, n), n.W)
}

func tabsOverflow(rd *rasm.Renderer, n *Tabs) bool {
	return tabsTotal(rd, n) > n.W
}

func tabsReveal(rd *rasm.Renderer, n *Tabs, i int) {
	if n.W <= 0 || i < 0 || i >= len(n.labels()) {
		return
	}

	total := tabsTotal(rd, n)
	x, w := tabGeom(rd, n, i)
	p := x + tabsOff(rd, n) - n.X
	n.SetStrip(&n.ScrollX, n.StripReveal(tabsOff(rd, n), total, n.W, p, w, tabChevronW(n)))
}

func tabsScrollBy(rd *rasm.Renderer, n *Tabs, d int) {
	n.SetStrip(&n.ScrollX, Offset(tabsOff(rd, n)+d, tabsTotal(rd, n), n.W))
}

// tabsChevron is Prev/Next when (x, y) is on a visible chevron, else 0.
func tabsChevron(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if y < n.Y || y >= n.Y+tabH(n) {
		return 0
	}

	total := tabsTotal(rd, n)
	off := Offset(n.DisplayOffset(n.ScrollX), total, n.W)

	return Chevron(x-n.X, off, total, n.W, tabChevronW(n))
}

func tabGeom(rd *rasm.Renderer, n *Tabs, i int) (x, w int) {
	labels := n.labels()
	xx := n.X - tabsOff(rd, n)

	for k, label := range labels {
		tw := tabWidth(rd, label)
		if k == i {
			return xx, tw
		}

		xx += tw + 2
	}

	return xx, 0
}

// Measure reserves space for the largest page to avoid resizing on selection.
func (n *Tabs) Measure(rd *rasm.Renderer) (width, height float32) {
	var pw, ph, tabsW float32

	for _, c := range n.activePages { // the largest page: switching keeps the size
		w, h := rasm.Natural(c, rd)

		pw = max(pw, w)
		ph = max(ph, h)
	}

	for _, s := range n.labels() {
		tabsW += text.PlainWidth(rd, s) + 2*rd.LayoutUnit() + 2
	}

	return max(min(tabsW, 12*rd.LayoutUnit()), pw), 1.25*rd.LayoutUnit() + ph
}

// Arrange shows only the current page below the strip.
func (n *Tabs) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)

	r := n.LayoutRect
	th := 1.25 * rd.LayoutUnit()

	if off := Offset(n.ScrollX, tabsTotal(rd, n), n.W); off != n.ScrollX {
		n.SetStrip(&n.ScrollX, off)
	}

	n.SyncReveal()

	n.ArrangePage(rd, rasm.R(r.Xmin, r.Ymin+th, r.W(), max(0, r.H()-th)))
}

func tabsTabAt(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if y < n.Y || y >= n.Y+tabH(n) || x < n.X || x >= n.X+n.W {
		return -1
	}

	if arrow := tabsChevron(rd, n, x, y); arrow != 0 {
		return arrow
	}

	tx := n.X - tabsOff(rd, n)
	for i, label := range n.labels() {
		tw := tabWidth(rd, label)
		if x >= tx && x < tx+tw {
			return i
		}

		tx += tw + 2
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

// Press selects a tab or pages the strip with a chevron.
func (n *Tabs) Press(e *input.Event) int {
	rd := rasm.RendererOf(n)
	switch hot := tabsTabAt(rd, n, e.X, e.Y); hot {
	case Prev, Next:
		n.PageStrip(&n.ScrollX, hot, tabsTotal(rd, n), n.W, tabChevronW(n))
	default:
		n.SelectTab(hot)
	}

	return 1
}

// PointerMove tracks the hovered tab or scroll chevron.
func (n *Tabs) PointerMove(e *input.Event) int {
	return n.Hover(tabsTabAt(rasm.RendererOf(n), n, e.X, e.Y))
}

// Wheel scrolls an overflowing strip or changes the selected page.
func (n *Tabs) Wheel(e *input.Event) int {
	if e.Mods&input.Ctrl != 0 {
		return n.Cycle(e.Delta)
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
	off := n.PaintOffset(rd, Offset(n.ScrollX, total, n.W))
	ov := total > n.W

	if ov {
		rd.ClipPush(n.X, n.Y, n.W, th)
	}

	drawTabs(rd, n, off, th, rad)

	if ov {
		mx, cw := total-n.W, tabChevronW(n)
		if off > 0 {
			DrawChevron(rd, n.X, n.Y+2, cw, th-2, 'l', n.Hot == Prev)
		}

		if off < mx {
			DrawChevron(rd, n.X+n.W-cw, n.Y+2, cw, th-2, 'h', n.Hot == Next)
		}

		rd.ClipPop()
	}

	c := colors.RGBA(rd.Theme.PanelBack)
	rd.RoundBox(float32(n.X), float32(n.Y+th), float32(n.W), float32(n.H-th), rad, rasm.CnrAll&^rasm.CnrTL, c)
}

func drawTabs(rd *rasm.Renderer, n *Tabs, off, th int, rad float32) {
	const corners = rasm.CnrTL | rasm.CnrTR

	left := n.X - off
	tx, tw := tabGeom(rd, n, n.Current)
	x := rd.Tween("active", float32(tx-left), rd.Theme.Motion.Selection)
	width := rd.Tween("width", float32(tw), rd.Theme.Motion.Selection)
	y := float32(n.Y + 2)
	pos := left

	for i, s := range n.labels() {
		w := tabWidth(rd, s)
		if i != n.Current || float32(pos-left) != x || float32(w) != width {
			style := rd.Theme.Tab
			hot := i == n.Hot && i != n.Current

			if hot {
				rasm.WidgetActiveColor(&style)
			}

			style = rd.ItemState(i, style, scalar.Btoi(hot)*rasm.STHover)
			rd.RoundBox(float32(pos), y, float32(w), float32(th-2), rad, corners, colors.RGBA(style.Inner))
		}

		pos += w + 2
	}

	if width > 0 {
		rd.RoundBox(float32(left)+x, y, width, float32(th), rad, corners, colors.RGBA(rd.Theme.PanelBack))
	}

	if n.caption.Parent() != &n.Base {
		return
	}

	pos = left

	for i, s := range n.labels() {
		w := tabWidth(rd, s)
		style := rd.Theme.Tab

		if i == n.Current {
			style.Text = style.TextSel
		}

		style = rd.ItemState(-1-i, style, scalar.Btoi(i == n.Current)*rasm.STSelect)
		n.caption.Paint(rd, rasm.Pixels(pos, n.Y+2, w, th-2), s, style.Text, rasm.AlignCenter, rd.Pad())

		pos += w + 2
	}
}

// DrawTree paints the tab strip and visible page.
func (n *Tabs) DrawTree(rd *rasm.Renderer) {
	if !n.Visible() {
		return
	}

	r := rasm.Pixels(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	n.Draw(rd)

	th := tabH(n)
	rd.ClipPush(n.X, n.Y+th, n.W, max(0, n.H-th))

	for _, c := range n.activePages {
		rasm.DrawTree(c, rd)
	}

	rd.ClipPop()
}

// A11yItem reports a tab label, selection state and bounds.
func (n *Tabs) A11yItem(i int, r *a11y.Node) bool {
	pages := n.pageOrder()
	if i < 0 || i >= len(n.Items) || i >= len(pages) {
		return false
	}

	tx, tw := tabGeom(rasm.RendererOf(n), n, i)

	r.ID = a11y.ItemID(pages[i], 0)
	r.Role = a11y.RoleTab
	r.Name = n.Items[i]
	r.Flags = a11y.Selectable | a11y.Clickable

	if i == n.Current {
		r.Flags |= a11y.Selected
	}

	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH(n))

	return true
}

// A11yDo selects a tab on an accessibility click.
func (n *Tabs) A11yDo(item, action int) int {
	if action != a11y.Click || item < 0 || item >= n.PageCount() {
		return 0
	}

	n.SelectTab(item)

	return 1
}

// Strip tracks selection and scrolling across pages.
type Strip struct {
	rasm.Container
	OnChange func(index int)
	owner    *rasm.Base
	reveal   func(int)
	order    []*rasm.Base
	incoming *rasm.Base
	reorder  func([]int)

	Current int
	Hot     int
	Items   []string

	controls            map[*rasm.Base]bool
	seen                int
	titlesSet           bool
	revealed            bool
	wheelRem            float32
	shown, goal, paging int
}

// InitFor binds the strip to its owner, reveal operation and optional control reorder operation.
func (n *Strip) InitFor(owner *rasm.Base, reveal func(int), reorder func([]int)) {
	n.owner = owner
	n.reveal = reveal
	n.reorder = reorder
	n.Hot = -1
	n.titlesSet = n.Items != nil
}

// ArrangePage shows only the selected page in the space beside the strip.
func (n *Strip) ArrangePage(rd *rasm.Renderer, r rasm.Rect) {
	for i, c := range n.activePages {
		c.SetLayoutVisible(i == n.Current)
	}

	if page := n.CurrentPage(); page != nil {
		rasm.Arrange(page, r.Xmin, r.Ymin, r.W(), r.H(), rd)
	}
}

// SetCurrent selects an existing page without notifying the change handler.
func (n *Strip) SetCurrent(i int) {
	if i < 0 || i >= n.PageCount() {
		return
	}

	n.Current = i
	n.owner.Relayout()
	n.owner.Invalidate()
}

// HoveredIndex returns the hovered tab or chevron, or -1 for neither.
func (n *Strip) HoveredIndex() int {
	return n.Hot
}

// SetItems copies titles in page order, reserving extra titles for pages added later.
func (n *Strip) SetItems(titles []string) {
	pages := n.pageOrder()

	n.Items = make([]string, max(len(pages), len(titles)))
	copy(n.Items, titles)

	n.titlesSet = true
	n.revealed = false
	n.owner.Relayout()
	n.owner.Invalidate()
}

// ItemText returns the page title or an empty string for an invalid index.
func (n *Strip) ItemText(i int) string {
	if n == nil || i < 0 || i >= len(n.labels()) {
		return ""
	}

	return n.Items[i]
}

// Leave clears the hovered tab or chevron.
func (n *Strip) Leave() int {
	n.Hot = -1

	return 1
}

// Pages returns a snapshot excluding strip controls and the caption.
func (n *Strip) Pages() []*rasm.Base {
	return slices.Clone(n.pageOrder())
}

// PageCount excludes strip controls and the caption.
func (n *Strip) PageCount() int {
	return len(n.pageOrder())
}

// Accept records the initial selection and reserved titles before another child joins.
func (n *Strip) Accept(child *rasm.Base) bool {
	if len(n.order) > 0 && len(n.Items) <= len(n.order) {
		return true
	}

	last := n.incoming
	if last != nil && last.Parent() == n.owner && !n.controls[last] {
		n.order = append(n.order, last)
		n.revealed = false
		n.Hot = -1
	}

	if n.Members().ChildCount() != len(n.order)+len(n.controls) {
		n.pageOrder()
	}

	n.incoming = child

	return true
}

// Detach records the current page order before choosing a replacement.
func (n *Strip) Detach(*rasm.Base) {
	n.pageOrder()
}

// Detached releases strip controls and clears page order when the strip empties.
func (n *Strip) Detached(child *rasm.Base) {
	delete(n.controls, child)

	if n.Members().ChildCount() == len(n.controls) {
		n.pageOrder()
	}
}

// AddControl attaches a strip control outside the page list.
func (n *Strip) AddControl(control *rasm.Base) {
	if n.controls[control] {
		return
	}

	if n.controls == nil {
		n.controls = make(map[*rasm.Base]bool)
	}

	if n.Add(control) {
		n.controls[control] = true
	}
}

// CurrentPage returns the active page base.
func (n *Strip) CurrentPage() *rasm.Base {
	return rasm.BaseOf(n.Page())
}

// SelectTab selects and reveals a page in response to input.
func (n *Strip) SelectTab(i int) {
	if i < 0 || i >= n.PageCount() {
		return
	}

	changed := i != n.Current
	if changed {
		n.Current = i

		n.owner.Relayout()
	}

	n.revealTab(i)

	if changed {
		rasm.ChangeEvent{N: n.owner, A: float64(i)}.Deliver()
	}
}

// Chevron hit targets use negative indices distinct from empty space.
const (
	Prev = -2
	Next = -3
)

// Chevron returns the visible scroll arrow at a strip-relative coordinate, or zero.
func Chevron(pos, offset, total, view, size int) int {
	if pos < 0 || pos >= view || total <= view {
		return 0
	}

	if offset > 0 && pos < size {
		return Prev
	}

	if offset < total-view && pos >= view-size {
		return Next
	}

	return 0
}

// Hover updates the highlighted tab or arrow.
func (n *Strip) Hover(hot int) int {
	if n.Hot == hot {
		return 0
	}

	n.Hot = hot
	n.owner.Invalidate()

	return 1
}

// Cycle selects the adjacent page in the wheel direction.
func (n *Strip) Cycle(delta int) int {
	n.pageOrder()

	if delta > 0 {
		n.SelectTab(n.Current - 1)
	} else {
		n.SelectTab(n.Current + 1)
	}

	return 1
}

// Offset clamps a scroll position to the strip extent.
func Offset(off, total, view int) int {
	return scalar.Clamp(off, 0, max(0, total-view))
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
	n.owner.Invalidate()
}

// DisplayOffset returns the last painted position while a chevron scroll is running.
func (n *Strip) DisplayOffset(off int) int {
	if n.paging != 0 && n.goal == off && n.owner.Ctx() != nil {
		return n.shown
	}

	return off
}

// PaintOffset samples chevron motion, snapping wheel, layout and direct changes.
func (n *Strip) PaintOffset(rd *rasm.Renderer, off int) int {
	var timing theme.Transition

	if n.paging != 0 && n.goal == off {
		timing = rd.Theme.Motion.Selection
	}

	visual := rd.Tween("scroll", float32(off), timing)

	n.shown = scalar.IRound(visual)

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

	return scalar.Clamp(off, 0, mx)
}

// StripWheelStep converts wheel input to a pixel distance.
func (n *Strip) StripWheelStep(e *input.Event) int {
	if e.WheelY != 0 {
		return rasm.ScrollTake(&n.wheelRem, e.WheelY)
	}

	return e.Delta * 2 * rasm.RendererOf(n.owner).Unit()
}

// SyncReveal reveals a newly selected page during layout.
func (n *Strip) SyncReveal() {
	n.pageOrder()

	if !n.revealed || n.seen != n.Current {
		n.revealTab(n.Current)

		n.revealed = true
	}
}

// SetStrip invalidates the strip when its offset changes.
func (n *Strip) SetStrip(field *int, v int) {
	if *field == v && n.paging == 0 {
		return
	}

	n.paging = 0
	*field = v

	n.owner.Invalidate()
}

// DrawChevron paints a scroll button.
func DrawChevron(rd *rasm.Renderer, x, y, w, h int, dir byte, hot bool) {
	wc := rd.Theme.Tab
	if hot {
		rasm.WidgetActiveColor(&wc)
	}

	wc = rd.ItemState(dir, wc, scalar.Btoi(hot)*rasm.STHover)
	rd.RoundBox(float32(x), float32(y), float32(w), float32(h), 0, 0, colors.RGBA(wc.Inner))

	size := rd.Tween(dir, float32(scalar.Btoi(hot)), rd.Theme.Motion.Hover)
	rd.Tria(
		float32(x)+float32(w)*0.5,
		float32(y)+float32(h)*0.5,
		dir,
		colors.RGBA(wc.Text),
		(.18+.03*size)*float32(rd.Unit()),
	)
}

// Configure applies the initial selection and default titles to the attached pages.
func (n *Strip) Configure(current int, title func(*rasm.Base) string) {
	pages := n.pageOrder()
	if !n.titlesSet {
		n.Items = n.Items[:len(pages)]
		for i, page := range pages {
			n.Items[i] = title(page)
		}
	}

	if current != 0 {
		n.Current = current
	}

	if n.Current < 0 || n.Current >= len(pages) {
		n.Current = 0
	}

	rasm.On(n.owner.Widget(), rasm.Handlers{Change: func(rasm.Widget) {
		if n.OnChange != nil {
			n.OnChange(n.Current)
		}
	}})
}

// Titles returns a copy of the page titles.
func (n *Strip) Titles() []string {
	return slices.Clone(n.labels())
}

// Page returns the active page or nil if there is none.
func (n *Strip) Page() rasm.Widget {
	pages := n.pageOrder()
	if n.Current >= 0 && n.Current < len(pages) && pages[n.Current].Parent() == n.owner {
		return pages[n.Current].Widget()
	}

	return nil
}

// Select shows a different valid page and notifies its change handler.
func (n *Strip) Select(i int) {
	if i < 0 || i >= n.PageCount() || i == n.Current {
		return
	}

	n.SetCurrent(i)

	rasm.ChangeEvent{N: n.owner, A: float64(i)}.Deliver()
}

func (n *Strip) labels() []string {
	count := n.PageCount()

	return n.Items[:count]
}

func (n *Strip) pageOrder() []*rasm.Base {
	n.incoming = nil

	matched := 0

	for page := range n.eachPage {
		if matched >= len(n.order) || n.order[matched] != page {
			matched = -1

			break
		}

		matched++
	}

	if matched != len(n.order) {
		pages := make([]*rasm.Base, 0, n.Members().ChildCount())
		for page := range n.eachPage {
			pages = append(pages, page)
		}

		n.syncPages(pages)
	}

	for len(n.Items) < len(n.order) {
		n.Items = append(n.Items, "")
	}

	return n.order
}

func (n *Strip) syncPages(pages []*rasm.Base) {
	old := n.order

	n.order = pages
	n.revealed = false
	n.Hot = -1

	if len(pages) >= len(old) && slices.Equal(old, pages[:len(old)]) {
		return
	}

	indices := make(map[*rasm.Base]int, len(old))
	for i, page := range old {
		indices[page] = i
	}

	// Clamp the old index if neither the selected page nor a successor survives.
	current := scalar.Clamp(n.Current, 0, max(0, len(pages)-1))
	best := len(old)

	pending := n.Items[min(len(old), len(n.Items)):]
	titles := make([]string, len(pages)+len(pending))
	order := make([]int, len(pages))

	for i, page := range pages {
		j, ok := indices[page]
		if !ok {
			order[i] = -1
			if len(pending) > 0 {
				titles[i], pending = pending[0], pending[1:]
			}

			continue
		}

		order[i] = j
		if j < len(n.Items) {
			titles[i] = n.Items[j]
		}

		if j >= n.Current && j < best {
			current, best = i, j
		}
	}

	copy(titles[len(pages):], pending)

	n.Items, n.Current = titles[:len(pages)+len(pending)], current
	if n.reorder != nil {
		n.reorder(order)
	}
}

func (n *Strip) stripPeek() int {
	return rasm.RendererOf(n.owner).Unit() / 2
}

func (n *Strip) revealTab(i int) {
	n.seen = i
	n.reveal(i)
}

func (n *Strip) eachPage(yield func(*rasm.Base) bool) {
	members := n.Members()
	for slot := range members.ChildCount() {
		page := members.ChildBase(slot)
		if !n.controls[page] && !yield(page) {
			return
		}
	}
}

func (n *Strip) activePages(yield func(int, *rasm.Base) bool) {
	for i, page := range n.pageOrder() {
		if page.Parent() == n.owner && !yield(i, page) {
			return
		}
	}
}
