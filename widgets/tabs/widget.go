// SPDX-License-Identifier: GPL-3.0-or-later

// Package tabs switches pages using a horizontal tab strip.
package tabs

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Tabs switches pages from a scrollable horizontal strip.
type Tabs struct {
	rasm.Base
	Strip

	Tabs    []Tab
	ScrollX int
	caption text.Text
}

// Tab is one Tabs page.
type Tab struct {
	Title string
	Page  rasm.Widget
}

type tabBounds struct {
	x, width int
}

type tabLayout struct {
	tabs    []tabBounds
	total   int
	natural float32

	labels      []string
	epoch       *rasm.LayoutEpoch
	generation  any
	scale, size float32
	direction   int
	metrics     *byte
}

// Strip tracks selection and scrolling across pages.
type Strip struct {
	rasm.Container

	OnChange func(index int)
	owner    *rasm.Base
	reveal   func(int)
	moved    func(int)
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

// Chevron hit targets use negative indices distinct from empty space.
const (
	Prev = -2
	Next = -3
)

// Init binds the horizontal strip and attaches its initial pages.
func (n *Tabs) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, n.Mixed())
	n.caption.Meta.SetDecorative()
	n.InitFor(&n.Base, func(i int) { tabsReveal(rasm.RendererOf(n), n, i) }, nil, nil)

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
	n.SetStrip(&n.ScrollX, px)
	n.Relayout()
}

// Metadata exposes a tab list with a current page index.
func (*Tabs) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "tabs", A11yRole: a11y.RoleTabList, Flags: rasm.ClsInteractive}
}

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

// Offset clamps a scroll position to the strip extent.
func Offset(off, total, view int) int {
	return scalar.Clamp(off, 0, max(0, total-view))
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

func tabH(n *Tabs) int {
	return scalar.IRound(n.Box().LayoutRect.Ymin+1.25*rasm.RendererOf(n).LayoutUnit()) - n.Box().Y
}

func tabChevronW(n *Tabs) int {
	return tabH(n)
}

func (g *tabLayout) valid(rd *rasm.Renderer, labels []string) bool {
	if g.epoch != rd.LayoutEpoch() || g.generation != rd.TextResources().TextGeneration() ||
		!slices.Equal(g.labels, labels) {
		return false
	}

	return g.scale == rd.Scale() && g.size == rd.FontSize() && g.direction == rd.TextDirection &&
		g.metrics == rd.TextMetricsID()
}

func measureTabs(rd *rasm.Renderer, n *Tabs) *tabLayout {
	strip := n.view()
	labels := strip.Items[:len(strip.order)]
	cache := rasm.Cache[tabLayout](rd.Ctx)

	if cache.valid(rd, labels) {
		return cache
	}

	g := tabLayout{
		tabs:   make([]tabBounds, 0, len(labels)),
		labels: slices.Clone(labels),
		epoch:  rd.LayoutEpoch(), generation: rd.TextResources().TextGeneration(),
		scale: rd.Scale(), size: rd.FontSize(), direction: rd.TextDirection,
		metrics: rd.TextMetricsID(),
	}
	for i, label := range labels {
		if i > 0 {
			g.total += 2
		}

		w := text.PlainWidth(rd, label)
		width := int(w) + 2*rd.Unit()

		g.tabs = append(g.tabs, tabBounds{g.total, width})

		g.total += width
		g.natural += w + 2*rd.LayoutUnit() + 2
	}

	*cache = g

	return cache
}

func (g *tabLayout) offset(n *Tabs) int {
	return Offset(n.DisplayOffset(n.ScrollX), g.total, n.Box().W)
}

func tabsReveal(rd *rasm.Renderer, n *Tabs, i int) {
	if n.Box().W <= 0 || i < 0 {
		return
	}

	g := measureTabs(rd, n)
	if i >= len(g.tabs) {
		return
	}

	tab := g.tabs[i]
	n.SetStrip(&n.ScrollX, n.StripReveal(g.offset(n), g.total, n.Box().W, tab.x, tab.width, tabChevronW(n)))
}

// Layout reserves space for the largest page to avoid resizing on selection.
func (n *Tabs) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	var pw, ph float32

	strip := n.view()
	for _, c := range strip.activePages { // the largest page: switching keeps the size
		w, h := rasm.Layout(c, rd, rasm.Loose(limits.MaxWidth)).Preferred()

		pw = max(pw, w)
		ph = max(ph, h)
	}

	tabsW := measureTabs(rd, n).natural

	th := 1.25 * rd.LayoutUnit()

	width, height = max(min(tabsW, 12*rd.LayoutUnit()), pw), th+ph

	cw, ch := limits.Clamp(width, height)

	if page := strip.CurrentPage(); page != nil {
		rd.Place(rasm.Layout(page, rd, rasm.Tight(cw, max(0, ch-th))), 0, th)
	}

	return width, height
}

// Placed shows only the current page below the strip.
func (n *Tabs) Placed(rd *rasm.Renderer) {
	n.pageOrder()

	n.SyncReveal(&n.ScrollX, measureTabs(rd, n).total, n.Box().W)
	n.SyncPage()
}

func tabsTabAt(rd *rasm.Renderer, n *Tabs, x, y int) int {
	if y < n.Box().Y || y >= n.Box().Y+tabH(n) || x < n.Box().X || x >= n.Box().X+n.Box().W {
		return -1
	}

	g := measureTabs(rd, n)
	off := g.offset(n)

	if arrow := Chevron(x-n.Box().X, off, g.total, n.Box().W, tabChevronW(n)); arrow != 0 {
		return arrow
	}

	pos := x - n.Box().X + off
	for i, tab := range g.tabs {
		if pos >= tab.x && pos < tab.x+tab.width {
			return i
		}
	}

	return -1
}

// Hit routes hits to the tab strip or current page.
func (n *Tabs) Hit(x, y int) *rasm.Base {
	if y < n.Box().Y+tabH(n) {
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
		n.PageStrip(&n.ScrollX, hot, measureTabs(rd, n).total, n.Box().W, tabChevronW(n))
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

	if e.Y >= n.Box().Y+tabH(n) {
		return 0
	}

	g := measureTabs(rasm.RendererOf(n), n)
	if g.total <= n.Box().W {
		return 0
	}

	n.SetStrip(&n.ScrollX, Offset(g.offset(n)-n.StripWheelStep(e), g.total, n.Box().W))

	return 1
}

// Draw paints tab labels and available scroll chevrons.
func (n *Tabs) Draw(rd *rasm.Renderer) {
	th := tabH(n)
	rad := rasm.WidgetRadius(&rd.Theme.Tab)
	layout := measureTabs(rd, n)
	total := layout.total
	off := n.DisplayOffset(Offset(n.ScrollX, total, rd.Bounds.W))
	ov := total > rd.Bounds.W

	if ov {
		rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, th)
	}

	drawTabs(rd, n, layout, off, th, rad)

	if ov {
		mx, cw := total-rd.Bounds.W, tabChevronW(n)
		if off > 0 {
			DrawChevron(rd, rd.Bounds.X, rd.Bounds.Y+2, cw, th-2, 'l', n.Hot == Prev)
		}

		if off < mx {
			DrawChevron(rd, rd.Bounds.X+rd.Bounds.W-cw, rd.Bounds.Y+2, cw, th-2, 'h', n.Hot == Next)
		}

		rd.ClipPop()
	}

	c := colors.RGBA(rd.Theme.PanelBack)
	rd.RoundBox(
		float32(rd.Bounds.X),
		float32(rd.Bounds.Y+th),
		float32(rd.Bounds.W),
		float32(rd.Bounds.H-th),
		rad,
		rasm.CnrAll&^rasm.CnrTL,
		c,
	)
}

func drawTabs(rd *rasm.Renderer, n *Tabs, layout *tabLayout, off, th int, rad float32) {
	const corners = rasm.CnrTL | rasm.CnrTR

	tabs, labels := layout.tabs, layout.labels
	left := rd.Bounds.X - off

	var active tabBounds

	if n.Current >= 0 && n.Current < len(tabs) {
		active = tabs[n.Current]
	}

	x := rd.Tween("active", float32(active.x), rd.Theme.Motion.Selection)
	width := rd.Tween("width", float32(active.width), rd.Theme.Motion.Selection)
	y := float32(rd.Bounds.Y + 2)

	for i, tab := range tabs {
		pos, w := left+tab.x, tab.width
		if i != n.Current || float32(tab.x) != x || float32(w) != width {
			style := rd.Theme.Tab
			hot := i == n.Hot && i != n.Current

			if hot {
				rasm.WidgetActiveColor(&style)
			}

			style = rd.ItemState(i, style, scalar.Btoi(hot)*rasm.STHover)
			rd.RoundBox(float32(pos), y, float32(w), float32(th-2), rad, corners, colors.RGBA(style.Inner))
		}
	}

	if width > 0 {
		rd.RoundBox(float32(left)+x, y, width, float32(th), rad, corners, colors.RGBA(rd.Theme.PanelBack))
	}

	for i, tab := range tabs {
		pos, w := left+tab.x, tab.width
		style := rd.Theme.Tab

		if i == n.Current {
			style.Text = style.TextSel
		}

		style = rd.ItemState(-1-i, style, scalar.Btoi(i == n.Current)*rasm.STSelect)
		n.caption.Paint(
			rd,
			rasm.Pixels(pos, rd.Bounds.Y+2, w, th-2),
			labels[i],
			style.Text,
			rasm.AlignCenter,
			rd.Pad(),
		)
	}
}

// DrawTree paints the tab strip and visible page.
func (n *Tabs) DrawTree(rd *rasm.Renderer) {
	if !n.Visible() {
		return
	}

	r := rasm.Pixels(rd.Bounds.X-3, rd.Bounds.Y-3, rd.Bounds.W+6, rd.Bounds.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	n.Draw(rd)

	th := tabH(n)
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y+th, rd.Bounds.W, max(0, rd.Bounds.H-th))

	for _, c := range n.order {
		if c.Parent() != &n.Base {
			continue
		}

		rasm.DrawTree(c, rd)
	}

	rd.ClipPop()
}

// A11yItem reports a tab label, selection state and bounds.
func (n *Tabs) A11yItem(i int, r *a11y.Node) bool {
	pages := n.pageOrder()
	g := measureTabs(rasm.RendererOf(n), n)

	if i < 0 || i >= len(pages) {
		return false
	}

	tab := g.tabs[i]
	tx, tw := n.Box().X-g.offset(n)+tab.x, tab.width

	r.ID = a11y.ItemID(pages[i], 0)
	r.Role = a11y.RoleTab
	r.Name = n.Items[i]
	r.Flags = a11y.Selectable | a11y.Clickable

	if i == n.Current {
		r.Flags |= a11y.Selected
	}

	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Box().Y), float32(tw), float32(tabH(n))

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

// InitFor binds the strip to its owner, reveal operation and optional control reorder operation.
func (n *Strip) InitFor(owner *rasm.Base, reveal func(int), reorder func([]int), moved func(int)) {
	n.moved = moved
	n.owner = owner
	n.reveal = reveal
	n.reorder = reorder
	n.Hot = -1
	n.titlesSet = n.Items != nil
}

// SyncPage suppresses inactive pages and commits edits on the departing page.
func (n *Strip) SyncPage() {
	pages := n.pageOrder()
	revision := n.ChildRevision()
	current := n.Current
	hidPage := false

	// A departing editor's commit can focus the selected page.
	if current >= 0 && current < len(pages) && pages[current].Parent() == n.owner {
		pages[current].SetLayoutHidden(false)
	}

	for i, c := range pages {
		if i == current || c.Parent() != n.owner || !c.SetLayoutHidden(true) {
			continue
		}

		hidPage = true

		if n.Current != current || n.ChildRevision() != revision {
			n.owner.Reflow()

			return
		}
	}

	// Suppression callbacks can invalidate already arranged siblings during nested layout.
	if hidPage || n.Current != current || n.ChildRevision() != revision {
		n.owner.Reflow()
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

// PageLayout reports the active page and the previous index of each reordered page.
func (n *Strip) PageLayout() (page *rasm.Base, count int, order []int) {
	view := *n

	view.reorder = func(indices []int) { order = indices }
	view.Items = slices.Clip(n.Items)
	page = view.CurrentPage()

	return page, len(view.order), order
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

	ctx := n.owner.Ctx()
	if ctx == nil {
		n.SetStrip(field, next)

		return
	}

	n.shown = n.DisplayOffset(*field)
	n.goal, *field, n.paging = next, next, arrow
	n.owner.Invalidate()

	n.animateStrip(ctx, field, next)
}

// DisplayOffset returns the last painted position while a chevron scroll is running.
func (n *Strip) DisplayOffset(off int) int {
	if n.paging != 0 && n.goal == off && n.owner.Ctx() != nil {
		return n.shown
	}

	return off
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

// SyncReveal reconciles scrolling and reveals a newly selected page after placement.
func (n *Strip) SyncReveal(field *int, total, view int) {
	off := Offset(*field, total, view)
	if off != *field || n.paging != 0 && (n.goal != off || Offset(n.shown, total, view) != n.shown) {
		n.SetStrip(field, off)
	}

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

	if ctx := n.owner.Ctx(); ctx != nil && n.paging != 0 {
		ctx.Playback.CancelKey(n)
	}

	n.paging = 0
	*field = v

	if n.moved != nil {
		n.moved(v)
	}

	n.owner.Invalidate()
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

func (n *Strip) animateStrip(ctx *rasm.Context, field *int, next int) {
	timing := ctx.ThemeSnapshot().Motion.Selection

	var curve anim.Curve = anim.EaseOut

	if timing.Smooth {
		curve = anim.EaseFunc(func(t float32) float32 { return t * t * (3 - 2*t) })
	}

	set := func(value int) {
		if n.paging == 0 || n.goal != next || *field != next || n.shown == value {
			return
		}

		n.shown = value
		n.owner.Invalidate()

		if n.moved != nil {
			n.moved(value)
		}
	}
	options := anim.DefaultMotionVars()

	options.Cleanup = func() {
		if n.goal == next {
			set(next)

			n.paging = 0
		}
	}
	anim.Setter(set).Options(options).From(n.shown).To(next).
		Duration(timing.Duration).Ease(curve).
		Key(n).
		Play(n.owner.AnimationPlayer()).
		Release()
}

func (n *Strip) view() Strip {
	view := *n

	view.reorder = nil
	view.Items = slices.Clip(n.Items)
	view.pageOrder()

	return view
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
