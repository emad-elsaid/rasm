// Panels: a header with collapse icon, title, widgets and drag grip,
// a collapsible body with sub-panels, drag-collapse and reorder.
// Faithful port of kit_widgets.c's panel section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import (
	"slices"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// dragPoint is a place during a drag: the grip inside the panel, the
// panel's place at press, or where it draws while dragged.
type dragPoint struct{ X, Y int }

// dragState is a panel's floating drag.
type dragState struct {
	active bool
	grab   dragPoint // the pointer's offset inside the panel
	origin dragPoint // the panel's place at press
	drawn  dragPoint // where the panel draws while dragged
}

// Panel groups children under a collapsible header with optional reordering.
type Panel struct {
	kit.AnimationProgress
	DragMode int
	kit.Base
	kit.Caption
	kit.LeadingIcon
	kit.Disclosure
	Pinned bool

	Body     *Content
	Category string
	drag     dragState
	dragOrig int
}

// WidgetInfo identifies a panel with interactive header controls.
func (*Panel) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:       "panel",
		A11yRole:   kit.RoleGroup,
		Flags:      kit.ClsInteractive | kit.ClsDrags | kit.ClsCollapsible,
		DragGroup:  kit.DragGroupPanel,
		DragCursor: kit.CursorMove,
	}
}

func panelDragState(n *Panel) *dragState {
	if !n.drag.active {
		return nil
	}

	return &n.drag
}

// panelDragOffset is the draw-time offset from the panel's layout slot.
func panelDragOffset(n *Panel) (dx, dy int) {
	st := panelDragState(n)
	ctx := n.Ctx()
	if n.DragMode != 1 || st == nil || ctx == nil || ctx.Grab != &n.Base {
		return 0, 0 // a detached panel keeps no float
	}

	return st.drawn.X - n.X, st.drawn.Y - n.Y
}

// panelShift moves a subtree for a draw-time drag offset.
func panelShift(n *kit.Base, dx, dy int) {
	n.X += dx

	n.Y += dy
	for _, c := range n.Kids {
		panelShift(c, dx, dy)
	}
}

// panelReorder moves the kid at self to target, shifting the between.
func panelReorder(p *kit.Base, self, target int) {
	if p == nil || self == target {
		return
	}
	if min(self, target) < 0 || max(self, target) >= len(p.Kids) {
		return
	}
	n := p.Kids[self]
	if self > target {
		copy(p.Kids[target+1:self+1], p.Kids[target:self])
	} else {
		copy(p.Kids[self:target], p.Kids[self+1:target+1])
	}
	p.Kids[target] = n
}

// panelDragDamage redraws the panel's old and new drawn places.
func panelDragDamage(n *Panel, places ...dragPoint) {
	ctx := n.Ctx()
	if ctx == nil {
		return
	}

	const m = 6 // the panel outline and its text shadow
	for _, p := range places {
		ctx.DirtyRect(kit.R(p.X-m, p.Y-m, n.W+2*m, n.H+2*m))
	}
}

// panelLiftRect is where the panel draws while floating, margins included
// so kit can damage it after the panel leaves its layout slot.
func panelLiftRect(n *Panel) kit.Rect {
	p := dragPoint{n.X, n.Y}
	if st := panelDragState(n); st != nil {
		p = st.drawn
	}
	const m = 6 // the panel outline and its text shadow

	return kit.R(p.X-m, p.Y-m, n.W+2*m, n.H+2*m)
}

// panelLift records the drawn rect the kit damages when the float drops.
func panelLift(n *Panel) {
	if ctx := n.Ctx(); ctx != nil && ctx.DragLift == &n.Base {
		ctx.LiftRect = panelLiftRect(n)
	}
}

// panelEndDrag drops the drag state and asks for the committed place.
func panelEndDrag(n *Panel) {
	st := panelDragState(n)
	var drawn dragPoint
	if st != nil {
		drawn = st.drawn
	}
	if ctx := n.Ctx(); ctx != nil && ctx.DragLift == &n.Base {
		ctx.DragLift = nil
		ctx.LiftRect = kit.Rect{}
	}
	if st != nil {
		*st = dragState{}
	}
	n.DragMode = 0
	if st != nil {
		panelDragDamage(n, drawn, dragPoint{n.X, n.Y})
	}
}

func panelIsSub(n *Panel) bool {
	p := n.Parent

	return p != nil && p.Parent != nil && kit.Is[*Panel](p.Parent) &&
		&kit.As[*Panel](p.Parent).Body.Base == p
}

func panelHeaderH(n *Panel) int {
	return kit.IRound(1.25 * float32(kit.RendererOf(n).Unit())) // PNL_HEADER = UI_UNIT_Y * 1.25
}

func panelGripW(n *Panel) int {
	if panelIsSub(n) {
		return 0
	}

	return kit.IRound(1.15 * float32(kit.RendererOf(n).Unit())) // from xmax - 1.15 units
}

// Content lays out a panel’s body below its header.
type Content struct {
	kit.Base
	kit.StackLayout
}

// Measure includes margins around content blocks but not adjoining subpanels.
func (b *Content) Measure(rd *kit.Renderer) (int, int) {
	return b.layout(rd, false)
}

// Arrange insets content rows and gives subpanels the full width.
func (b *Content) Arrange(rd *kit.Renderer) {
	b.layout(rd, true)
}

func (n *Content) layout(rd *kit.Renderer, place bool) (int, int) {
	p, gap := n.Padding, n.Gap(false)
	if n.Spacing < 0 && !n.Align {
		gap = kit.IRound(5 * rd.Scale()) // Blender's panel root uses templatespace.
	}
	y, w := 0, 0
	inContent := false

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := kit.Natural(c, rd)
		if kit.Is[*Panel](c) {
			if inContent {
				y += p // the content's bottom margin
				inContent = false
			}
			if place {
				kit.Arrange(c, n.X, n.Y+y, n.W, ch, rd)
			}
			w = max(w, cw)
			y += ch
			continue
		}

		if inContent {
			y += gap // the gap between rows
		} else {
			y += p // the top margin
		}
		inContent = true
		if place {
			kit.Arrange(c, n.X+p, n.Y+y, n.W-2*p, ch, rd)
		}
		w = max(w, cw+2*p)
		y += ch
	}
	if inContent {
		y += p
	}

	return w, y
}

// Measure combines the header with the visible body height.
func (n *Panel) Measure(rd *kit.Renderer) (int, int) {
	body := &n.Body.Base
	bw, bh := kit.Natural(body, rd)

	hw := int(rd.TextWidth(n.Text, false)) + 3*kit.RendererOf(n).Unit()
	for _, c := range n.Kids {
		if c != body {
			w, _ := kit.Natural(c, rd)
			hw += w
		}
	}
	open := float32(0)
	if !n.Collapsed {
		open = 1
	}
	if ctx := n.Ctx(); ctx != nil && ctx.AnimRunning(n) {
		t := n.Anim // smoothstep, like Blender's panel animation
		open = t * t * (3 - 2*t)
	}

	return max(bw, hw), panelHeaderH(n) + int(float32(bh)*open+0.5)
}

// panelHeaderWidgetsW is draw_header's width (Blender's labelofs).
func panelHeaderWidgetsW(rd *kit.Renderer, n *Panel) float32 {
	w := float32(0)
	count := 0

	for _, c := range n.Kids {
		if c != &n.Body.Base {
			cw, _ := kit.Natural(c, rd)
			w += float32(cw)
			if count > 0 {
				w += 0.4 * float32(kit.RendererOf(n).Unit()) // buttonspacex between items
			}
			count++
		}
	}

	return w
}

func panelTitleX(rd *kit.Renderer, n *Panel) float32 {
	// xmin (+0.7 units for sub-panels) + labelofs + 1.1 units
	sub := float32(0)
	if panelIsSub(n) {
		sub = 0.7
	}

	return float32(
		n.X,
	) + sub*float32(
		kit.RendererOf(n).Unit(),
	) + 1.1*float32(
		kit.RendererOf(n).Unit(),
	) + panelHeaderWidgetsW(
		rd,
		n,
	)
}

// Arrange positions the header controls and body within the panel.
func (n *Panel) Arrange(rd *kit.Renderer) {
	hh := panelHeaderH(n)
	hx := float32(n.X) + 1.0*float32(kit.RendererOf(n).Unit())
	if panelIsSub(n) {
		hx += 0.7 * float32(kit.RendererOf(n).Unit())
	}

	for _, c := range n.Kids {
		if c == &n.Body.Base {
			continue
		}
		w, _ := kit.Natural(c, rd)
		kit.Arrange(c, int(hx), n.Y+(hh-kit.RendererOf(n).Unit())/2, w, kit.RendererOf(n).Unit(), rd)
		hx += float32(w) + 0.4*float32(kit.RendererOf(n).Unit())
	}
	body := &n.Body.Base
	animating := false
	if ctx := n.Ctx(); ctx != nil {
		animating = ctx.AnimRunning(n)
	}
	if n.Collapsed && !animating {
		body.SetLayoutVisible(false)
	} else {
		body.SetLayoutVisible(true)
	}
	_, bh := kit.Natural(body, rd)
	kit.Arrange(body, n.X, n.Y+hh, n.W, bh, rd) // clipped while animating
}

// Hit routes pointer hits between header controls and visible content.
func (n *Panel) Hit(x, y int) *kit.Base {
	if y < n.Y+panelHeaderH(n) {
		for _, v := range slices.Backward(n.Kids) {
			if v == &n.Body.Base {
				continue
			}
			if f := kit.Hit(v, x, y); f != nil {
				return f
			}
		}

		return &n.Base
	}

	return kit.Hit(n.Body, x, y)
}

func panelYInHeader(n *Panel, y int) bool {
	return y < n.Y+panelHeaderH(n)
}

func panelOnGrip(n *Panel, x, y int) bool {
	gw := panelGripW(n)

	return gw != 0 && x >= n.X+n.W-gw && y < n.Y+panelHeaderH(n)
}

// panelIconY is the header icon center: y + hh/2.
func panelIconY(n *Panel) float32 {
	return float32(n.Y) + float32(panelHeaderH(n))*0.5
}

// CursorAt requests the move cursor only over the drag grip.
func (n *Panel) CursorAt(x, y int) int {
	if panelOnGrip(n, x, y) {
		return kit.CursorMove
	}

	return kit.CursorDefault
}

func panelSetOpen(n *Panel, open bool) {
	if n.ApplyDragToggle(open) {
		kit.Emit(n, kit.EvChange, nil, kit.Btof(open), 0)
	}
}

// ApplyDragToggle animates a change crossed during a drag without firing a click.
func (n *Panel) ApplyDragToggle(open bool) bool {
	if n.Collapsed == !open {
		return false
	}
	ctx := n.Ctx()
	if ctx != nil && !ctx.AnimRunning(n) {
		if open {
			n.Anim = 0 // animate from the current state
		} else {
			n.Anim = 1
		}
	}
	n.Collapsed = !open
	if ctx != nil {
		ctx.AnimBegin(n)
	}
	kit.Relayout(n)

	return true
}

func panelIndex(n *Panel) int {
	if n.Parent == nil {
		return -1
	}

	for i, c := range n.Parent.Kids {
		if c == &n.Base {
			return i
		}
	}

	return -1
}

func panelUsePin(n *Panel) bool {
	sidebar, ok := n.ParentWidget().(interface{ TabsVisible() bool })

	return ok && !panelIsSub(n) && sidebar.TabsVisible()
}

func panelOnPin(n *Panel, x, y int) bool {
	uu := float32(kit.RendererOf(n).Unit())

	return panelUsePin(n) && n.Pinned && y < n.Y+panelHeaderH(n) &&
		x >= n.X+n.W-int(2.2*uu) && x < n.X+n.W-int(1.2*uu)
}

func panelTogglePin(n *Panel) {
	n.Pinned = !n.Pinned
	kit.Relayout(n.Parent)
	kit.Invalidate(n.Parent)
	kit.Emit(n, kit.EvToggle, nil, -1, kit.Btof(n.Pinned))
}

// Press handles header actions and starts grip dragging.
func (n *Panel) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if panelUsePin(n) && panelYInHeader(n, e.Y) && (e.Mods&kit.Shift != 0 || panelOnPin(n, e.X, e.Y)) {
		n.DragMode = 0 // first: the toggle's handler may free the panel
		panelTogglePin(n)

		return 1
	}
	n.DragMode = 0
	if panelOnGrip(n, e.X, e.Y) {
		n.DragMode = 1
	}
	if n.DragMode != 0 {
		n.dragOrig = panelIndex(n) // where it was, for EvMove
		at := dragPoint{n.X, n.Y}
		n.drag = dragState{active: true, grab: dragPoint{e.X - at.X, e.Y - at.Y}, origin: at, drawn: at}
		if ctx != nil {
			ctx.DragLift = &n.Base // drawn above the siblings while it floats
		}
		panelLift(n)

		return 1
	}
	if e.Mods&kit.Ctrl != 0 && n.Parent != nil { // Ctrl+click: collapse all others
		for _, s := range n.Parent.Kids {
			if sibling := kit.As[*Panel](s); sibling != nil {
				panelSetOpen(sibling, sibling == n)
			}
		}

		return 1
	}
	panelSetOpen(n, n.Collapsed)
	if ctx != nil {
		ctx.StartDragToggle(kit.DragGroupPanel, kit.Btoi(!n.Collapsed))
	}

	return 1
}

// Drag updates the panel position during reordering.
func (n *Panel) Drag(e *kit.InputEvent) int {
	p := n.Parent
	if n.DragMode != 1 || p == nil {
		return 0
	}
	// reorder among sibling panels by the axis the parent stacks on;
	// the float follows the pointer on that same axis only
	horizontal := kit.IsHorizontalStack(p)
	if st := panelDragState(n); st != nil {
		prev := st.drawn
		if horizontal {
			st.drawn.X = st.origin.X + e.Dx
		} else {
			st.drawn.Y = st.origin.Y + e.Dy
		}
		panelLift(n)
		panelDragDamage(n, prev, st.drawn)
	}
	self, lastPanel, before := -1, -1, -1

	for i, s := range p.Kids {
		if s == &n.Base {
			self = i
			continue
		}
		if !kit.Is[*Panel](s) || !s.Visible() {
			continue // only the panels shown take part
		}
		lastPanel = i
		pos, mid := e.Y, s.Y+s.H/2
		if horizontal {
			pos, mid = e.X, s.X+s.W/2
		}
		if before < 0 && pos < mid {
			before = i
		}
	}
	if self < 0 || lastPanel < 0 {
		return 1
	}
	target := lastPanel + 1
	if before >= 0 {
		target = before
	}
	if target > self {
		target--
	}
	if target == self {
		return 1
	}
	panelReorder(p, self, target)
	kit.Relayout(n)

	return 1
}

// Release drops the panel before reporting its new index.
func (n *Panel) Release(e *kit.InputEvent) int {
	moved := n.DragMode == 1
	to := panelIndex(n)
	panelEndDrag(n) // first: the move's handler may free the panel
	if moved {
		from := n.dragOrig
		if from >= 0 && to >= 0 && from != to {
			kit.Emit(n, kit.EvMove, nil, float64(from), float64(to)) // instanced panels reorder their data
		}
	}

	return 1
}

// Cancel restores the original sibling order after a canceled drag.
func (n *Panel) Cancel() {
	if n.DragMode != 1 {
		return
	}
	p := n.Parent
	from := n.dragOrig
	if p != nil && from >= 0 {
		if self := panelIndex(n); self != from {
			panelReorder(p, self, from)
			kit.Relayout(n)
		}
	}
	panelEndDrag(n)
}

// Key toggles expansion with Enter, Space or A without Ctrl.
func (n *Panel) Key(e *kit.InputEvent) int {
	enter := kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter")
	toggle := kit.KeysymIs(e.Keysym, "a") && e.Mods&kit.Ctrl == 0
	if enter || kit.KeysymIs(e.Keysym, "space") || toggle {
		panelSetOpen(n, n.Collapsed) // Blender: A over a header toggles it

		return 1
	}

	return 0
}

// Draw paints the panel backdrop, title and header controls.
func (n *Panel) Draw(rd *kit.Renderer) {
	hh := panelHeaderH(n)
	uu := float32(kit.RendererOf(n).Unit())
	sub := panelIsSub(n)
	open := !n.Collapsed
	rad := rd.Theme.PanelRoundness * 0.5 * uu

	// backdrop: the body (open), then the header for top-level panels
	if open {
		pad := float32(0)
		if sub {
			pad = 0.1 * uu // sub-panels: inset by 0.1 units
		}
		col := rd.Theme.PanelBack
		if sub {
			col = rd.Theme.PanelSubBack
		}
		rd.RoundBox(float32(n.X)+pad, float32(n.Y+hh), float32(n.W)-2*pad, float32(n.H-hh)-pad, rad,
			kit.CnrBL|kit.CnrBR, kit.RGBA(col))
	}
	if !sub {
		corners := kit.CnrAll
		if open {
			corners = kit.CnrTL | kit.CnrTR
		}
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, corners,
			kit.RGBA(rd.Theme.PanelHeader))
	}

	panelDrawHeader(rd, n, hh, uu, sub, open)
	if sub {
		return
	}
	panelDrawGripAndBorder(rd, n, hh, uu, rad, open)
}

func panelDrawHeader(rd *kit.Renderer, n *Panel, hh int, uu float32, sub, open bool) {
	wx := float32(n.X)
	if sub {
		wx += 0.7 * uu
	}
	alpha := float32(0.8)
	if float32(n.W) < 4*uu { // dim as its space shrinks to nothing
		alpha *= max((float32(n.W)-uu)/(3*uu), 0)
	}
	isz := float32(kit.RendererOf(n).IconSize())
	icy := float32(n.Y+hh) - float32(hh)*0.17 - isz*0.5
	if open {
		icy = float32(n.Y+hh) - float32(hh)*0.14 - isz*0.5
	}
	arrow := "RIGHTARROW"
	if open {
		arrow = "DOWNARROW_HLT"
	}
	rd.Icon(kit.IconsLookup(arrow), wx+float32(hh)*0.2+isz*0.5, icy, &rd.Theme.Text, alpha, 0)

	tx := panelTitleX(rd, n)
	if n.Icon != 0 {
		rd.Icon(n.Icon, tx+isz*0.5, panelIconY(n), nil, 1, 0)
		tx += isz + 0.25*uu
	}

	// title: panel-title shadow for panels, widget style for sub-panels;
	// its rect reaches 2 px below the header
	end := float32(n.X + n.W)
	if !sub {
		end -= uu
	}
	tr := kit.R(int(tx)-kit.RendererOf(n).Pad(), n.Y, int(end)-int(tx)+kit.RendererOf(n).Pad(), hh+2)
	old := rd.Shadow
	if sub {
		rd.Shadow = 1
	} else {
		rd.Shadow = 3
	}
	rd.TextIn(tr, n.Text, rd.Theme.Text, kit.AlignLeft, false)
	rd.Shadow = old

	if n.Pinned && panelUsePin(n) {
		// the pin icon: xmax - 2.2 units
		rd.Icon(kit.IconsLookup("PINNED"), float32(n.X+n.W)-2.2*uu+isz*0.5,
			panelIconY(n), &rd.Theme.Text, 1, 0)
	}
}

func panelDrawGripAndBorder(rd *kit.Renderer, n *Panel, hh int, uu, rad float32, open bool) {
	isz := float32(kit.RendererOf(n).IconSize())
	// the grip: x = xmax - 1.15 units, alpha 0.5, the title color
	ga := float32(0.5)
	if float32(n.W) < 5*uu {
		ga *= max((float32(n.W)-uu)/(4*uu), 0)
	}
	rd.Icon(kit.IconsLookup("GRIP"), float32(n.X+n.W)-1.15*uu+isz*0.5,
		panelIconY(n), &rd.Theme.Text, ga, 0)

	// panel_draw_border: the outline around the panel
	c := kit.RGBA(rd.Theme.PanelOutline)
	if c[3] > 0 {
		bh := float32(n.H)
		if !open {
			bh = float32(hh)
		}
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(n.X), float32(n.Y), float32(n.W), bh},
			Rad:  rad, Radi: rad - 1, Corners: kit.CnrAll,
			Outline: c, Pixelsize: 1,
		})
	}
}

// DrawTree paints the panel and clips its children during transitions.
func (n *Panel) DrawTree(rd *kit.Renderer) {
	if !n.Visible() {
		return
	}
	if dx, dy := panelDragOffset(n); dx != 0 || dy != 0 { // the drag floats; layout stays put
		panelShift(&n.Base, dx, dy)
		defer panelShift(&n.Base, -dx, -dy)
	}
	panelLift(n) // kit damages this rect when the float drops mid-frame
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	n.Draw(rd)
	rd.ClipPush(n.X, n.Y, n.W, n.H) // the body slides under the panel edge
	kit.DrawKids(n, rd)
	rd.ClipPop()
}

// A11yDo handles accessibility requests to expand or collapse the panel.
func (n *Panel) A11yDo(item, action int) int {
	switch action {
	case kit.A11yExpand, kit.A11yCollapse:
		panelSetOpen(n, action == kit.A11yExpand)

		return 1
	case kit.A11yClick:
		panelSetOpen(n, n.Collapsed)

		return 1
	}

	return 0
}

// SetCategory moves the panel to the named sidebar tab.
func (p *Panel) SetCategory(name string) {
	p.Category = name
	kit.Relayout(p)
}

// SidebarCategory identifies the sidebar tab containing this panel.
func (p *Panel) SidebarCategory() string {
	return p.Category
}
