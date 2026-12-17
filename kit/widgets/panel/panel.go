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
	kit.Base
	drag     dragState
	dragOrig float64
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

func panelDragState(n *kit.Node) *dragState {
	p, _ := n.Widget.(*Panel)
	if p == nil {
		return nil
	}
	if !p.drag.active {
		return nil
	}

	return &p.drag
}

// panelDragOffset is the draw-time offset from the panel's layout slot.
func panelDragOffset(n *kit.Node) (dx, dy int) {
	st := panelDragState(n)
	ctx := n.Ctx()
	if n.DragMode != 1 || st == nil || ctx == nil || ctx.Grab != n {
		return 0, 0 // a detached panel keeps no float
	}

	return st.drawn.X - n.X, st.drawn.Y - n.Y
}

// panelShift moves a subtree for a draw-time drag offset.
func panelShift(n *kit.Node, dx, dy int) {
	n.X += dx

	n.Y += dy
	for _, c := range n.Kids {
		panelShift(c, dx, dy)
	}
}

// panelReorder moves the kid at self to target, shifting the between.
func panelReorder(p *kit.Node, self, target int) {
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
func panelDragDamage(n *kit.Node, places ...dragPoint) {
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
func panelLiftRect(n *kit.Node) kit.Rect {
	p := dragPoint{n.X, n.Y}
	if st := panelDragState(n); st != nil {
		p = st.drawn
	}
	const m = 6 // the panel outline and its text shadow

	return kit.R(p.X-m, p.Y-m, n.W+2*m, n.H+2*m)
}

// panelLift records the drawn rect the kit damages when the float drops.
func panelLift(n *kit.Node) {
	if ctx := n.Ctx(); ctx != nil && ctx.DragLift == n {
		ctx.LiftRect = panelLiftRect(n)
	}
}

// panelEndDrag drops the drag state and asks for the committed place.
func panelEndDrag(n *kit.Node) {
	st := panelDragState(n)
	var drawn dragPoint
	if st != nil {
		drawn = st.drawn
	}
	if ctx := n.Ctx(); ctx != nil && ctx.DragLift == n {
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

func panelIsSub(n *kit.Node) bool {
	p := n.Parent

	return p != nil && p.Parent != nil && kit.Is[*Panel](p.Parent) &&
		p.Parent.Body == p
}

func panelHeaderH(n *kit.Node) int {
	return kit.IRound(1.25 * float32(kit.RendererOf(n).Unit())) // PNL_HEADER = UI_UNIT_Y * 1.25
}

func panelGripW(n *kit.Node) int {
	if panelIsSub(n) {
		return 0
	}

	return kit.IRound(1.15 * float32(kit.RendererOf(n).Unit())) // from xmax - 1.15 units
}

type panelBodyWidget struct{ kit.Base }

func panelBodyLayout(rd *kit.Renderer, n *kit.Node, place bool) (int, int) {
	p, gap := n.Padding, kit.StackGap(n, false)
	if n.Spacing < 0 && n.Flags&kit.NFAlign == 0 {
		gap = kit.IRound(5 * rd.Scale()) // Blender's panel root uses templatespace.
	}
	y, w := 0, 0
	inContent := false

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := kit.Natural(c, rd)
		if panelIsPanel(c) {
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

// Measure includes margins around content blocks but not adjoining subpanels.
func (b *panelBodyWidget) Measure(rd *kit.Renderer) (int, int) {
	n := b.BaseWidget()

	return panelBodyLayout(rd, n, false)
}

// Arrange insets content rows and gives subpanels the full width.
func (b *panelBodyWidget) Arrange(rd *kit.Renderer) {
	n := b.BaseWidget()
	panelBodyLayout(rd, n, true)
}

// Measure combines the header with the visible body height.
func (widget *Panel) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	body := Body(n)
	bw, bh := kit.Natural(body, rd)

	hw := int(rd.TextWidth(n.Text, false)) + 3*kit.RendererOf(n).Unit()
	for _, c := range n.Kids {
		if c != body {
			w, _ := kit.Natural(c, rd)
			hw += w
		}
	}
	open := float32(0)
	if n.Flags&kit.NFCollapsed == 0 {
		open = 1
	}
	if ctx := n.Ctx(); ctx != nil && ctx.AnimRunning(n) {
		t := n.Anim // smoothstep, like Blender's panel animation
		open = t * t * (3 - 2*t)
	}

	return max(bw, hw), panelHeaderH(n) + int(float32(bh)*open+0.5)
}

// Body is the node that holds a panel's children.
func Body(n *kit.Node) *kit.Node {
	return n.Body
}

// panelHeaderWidgetsW is draw_header's width (Blender's labelofs).
func panelHeaderWidgetsW(rd *kit.Renderer, n *kit.Node) float32 {
	w := float32(0)
	count := 0

	for _, c := range n.Kids {
		if c != Body(n) {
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

func panelTitleX(rd *kit.Renderer, n *kit.Node) float32 {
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
func (widget *Panel) Arrange(rd *kit.Renderer) {
	n := widget.BaseWidget()
	hh := panelHeaderH(n)
	hx := float32(n.X) + 1.0*float32(kit.RendererOf(n).Unit())
	if panelIsSub(n) {
		hx += 0.7 * float32(kit.RendererOf(n).Unit())
	}

	for _, c := range n.Kids {
		if c == Body(n) {
			continue
		}
		w, _ := kit.Natural(c, rd)
		kit.Arrange(c, int(hx), n.Y+(hh-kit.RendererOf(n).Unit())/2, w, kit.RendererOf(n).Unit(), rd)
		hx += float32(w) + 0.4*float32(kit.RendererOf(n).Unit())
	}
	body := Body(n)
	animating := false
	if ctx := n.Ctx(); ctx != nil {
		animating = ctx.AnimRunning(n)
	}
	if n.Flags&kit.NFCollapsed != 0 && !animating {
		body.Flags &^= kit.NFVisible
	} else {
		body.Flags |= kit.NFVisible
	}
	_, bh := kit.Natural(body, rd)
	kit.Arrange(body, n.X, n.Y+hh, n.W, bh, rd) // clipped while animating
	n.Value = kit.Btof(n.Flags&kit.NFCollapsed == 0)
}

// Hit routes pointer hits between header controls and visible content.
func (widget *Panel) Hit(x, y int) *kit.Node {
	n := widget.BaseWidget()
	if y < n.Y+panelHeaderH(n) {
		for _, v := range slices.Backward(n.Kids) {
			if v == Body(n) {
				continue
			}
			if f := kit.Hit(v, x, y); f != nil {
				return f
			}
		}

		return n
	}

	return kit.Hit(Body(n), x, y)
}

func panelYInHeader(n *kit.Node, y int) bool {
	return y < n.Y+panelHeaderH(n)
}

func panelOnGrip(n *kit.Node, x, y int) bool {
	gw := panelGripW(n)

	return gw != 0 && x >= n.X+n.W-gw && y < n.Y+panelHeaderH(n)
}

// panelIconY is the header icon center: y + hh/2.
func panelIconY(n *kit.Node) float32 {
	return float32(n.Y) + float32(panelHeaderH(n))*0.5
}

// CursorAt requests the move cursor only over the drag grip.
func (widget *Panel) CursorAt(x, y int) int {
	n := widget.BaseWidget()
	if panelOnGrip(n, x, y) {
		return kit.CursorMove
	}

	return kit.CursorDefault
}

func panelSetOpen(n *kit.Node, open bool) {
	if open == (n.Flags&kit.NFCollapsed == 0) {
		return
	}
	ctx := n.Ctx()
	if ctx != nil && !ctx.AnimRunning(n) {
		if open {
			n.Anim = 0 // animate from the current state
		} else {
			n.Anim = 1
		}
	}
	if open {
		n.Flags &^= kit.NFCollapsed
	} else {
		n.Flags |= kit.NFCollapsed
	}
	n.Value = kit.Btof(open)
	if ctx != nil {
		ctx.AnimBegin(n)
	}
	kit.Relayout(n)
	kit.Emit(n, kit.EvChange, nil, kit.Btof(open), 0)
}

func panelIndex(n *kit.Node) int {
	if n.Parent == nil {
		return -1
	}

	for i, c := range n.Parent.Kids {
		if c == n {
			return i
		}
	}

	return -1
}

func panelUsePin(n *kit.Node) bool {
	return !panelIsSub(n) && kit.SidebarTabsVisible != nil && kit.SidebarTabsVisible(n.Parent)
}

func panelOnPin(n *kit.Node, x, y int) bool {
	uu := float32(kit.RendererOf(n).Unit())

	return panelUsePin(n) && n.Flags&kit.NFPinned != 0 && y < n.Y+panelHeaderH(n) &&
		x >= n.X+n.W-int(2.2*uu) && x < n.X+n.W-int(1.2*uu)
}

func panelTogglePin(n *kit.Node) {
	n.Flags ^= kit.NFPinned
	kit.Relayout(n.Parent)
	kit.Invalidate(n.Parent)
	kit.Emit(n, kit.EvToggle, nil, -1, kit.Btof(n.Flags&kit.NFPinned != 0))
}

// Press handles header actions and starts grip dragging.
func (widget *Panel) Press(e *kit.InputEvent) int {
	n := widget.BaseWidget()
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
		panelOf(n).dragOrig = float64(panelIndex(n)) // where it was, for EvMove
		at := dragPoint{n.X, n.Y}
		panelOf(n).drag = dragState{active: true, grab: dragPoint{e.X - at.X, e.Y - at.Y}, origin: at, drawn: at}
		if ctx != nil {
			ctx.DragLift = n // drawn above the siblings while it floats
		}
		panelLift(n)

		return 1
	}
	if e.Mods&kit.Ctrl != 0 && n.Parent != nil { // Ctrl+click: collapse all others
		for _, s := range n.Parent.Kids {
			if panelIsPanel(s) {
				panelSetOpen(s, s == n)
			}
		}

		return 1
	}
	panelSetOpen(n, n.Flags&kit.NFCollapsed != 0)
	if ctx != nil {
		ctx.StartDragToggle(kit.DragGroupPanel, int(n.Value))
	}

	return 1
}

func panelDrag(n *kit.Node, e *kit.InputEvent) int {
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
		if s == n {
			self = i
			continue
		}
		if !panelIsPanel(s) || !s.Visible() {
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

func panelRelease(n *kit.Node) int {
	moved := n.DragMode == 1
	to := panelIndex(n)
	panelEndDrag(n) // first: the move's handler may free the panel
	if moved {
		from := int(panelOf(n).dragOrig)
		if from >= 0 && to >= 0 && from != to {
			kit.Emit(n, kit.EvMove, nil, float64(from), float64(to)) // instanced panels reorder their data
		}
	}

	return 1
}

// Cancel restores the original sibling order after a canceled drag.
func (widget *Panel) Cancel() {
	n := widget.BaseWidget()
	if n.DragMode != 1 {
		return
	}
	p := n.Parent
	from := int(panelOf(n).dragOrig)
	if p != nil && from >= 0 {
		if self := panelIndex(n); self != from {
			panelReorder(p, self, from)
			kit.Relayout(n)
		}
	}
	panelEndDrag(n)
}

// Key toggles expansion with Enter, Space or A without Ctrl.
func (widget *Panel) Key(e *kit.InputEvent) int {
	n := widget.BaseWidget()
	enter := kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter")
	toggle := kit.KeysymIs(e.Keysym, "a") && e.Mods&kit.Ctrl == 0
	if enter || kit.KeysymIs(e.Keysym, "space") || toggle {
		panelSetOpen(n, n.Flags&kit.NFCollapsed != 0) // Blender: A over a header toggles it

		return 1
	}

	return 0
}

func panelDraw(rd *kit.Renderer, n *kit.Node) {
	hh := panelHeaderH(n)
	uu := float32(kit.RendererOf(n).Unit())
	sub := panelIsSub(n)
	open := n.Flags&kit.NFCollapsed == 0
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

func panelDrawHeader(rd *kit.Renderer, n *kit.Node, hh int, uu float32, sub, open bool) {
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

	if n.Flags&kit.NFPinned != 0 && panelUsePin(n) {
		// the pin icon: xmax - 2.2 units
		rd.Icon(kit.IconsLookup("PINNED"), float32(n.X+n.W)-2.2*uu+isz*0.5,
			panelIconY(n), &rd.Theme.Text, 1, 0)
	}
}

func panelDrawGripAndBorder(rd *kit.Renderer, n *kit.Node, hh int, uu, rad float32, open bool) {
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
func (widget *Panel) DrawTree(rd *kit.Renderer) {
	n := widget.BaseWidget()
	if !n.Visible() {
		return
	}
	if dx, dy := panelDragOffset(n); dx != 0 || dy != 0 { // the drag floats; layout stays put
		panelShift(n, dx, dy)
		defer panelShift(n, -dx, -dy)
	}
	panelLift(n) // kit damages this rect when the float drops mid-frame
	r := kit.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	panelDraw(rd, n)
	rd.ClipPush(n.X, n.Y, n.W, n.H) // the body slides under the panel edge
	kit.DrawKids(n, rd)
	rd.ClipPop()
}

func panelOf(n *kit.Node) *Panel {
	return n.Widget.(*Panel)
}

// Draw paints the backdrop, title and header controls.
func (widget *Panel) Draw(rd *kit.Renderer) {
	panelDraw(rd, &widget.Base)
}

// Drag updates the panel position during reordering.
func (widget *Panel) Drag(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return panelDrag(n, e)
}

// Release ends the drag before notifying listeners of an index change.
func (widget *Panel) Release(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return panelRelease(n)
}

func panelIsPanel(n *kit.Node) bool {
	return kit.Is[*Panel](n)
}

// A11yDo handles accessibility requests to expand or collapse the panel.
func (widget *Panel) A11yDo(item, action int) int {
	n := widget.BaseWidget()

	switch action {
	case kit.A11yExpand, kit.A11yCollapse:
		panelSetOpen(n, action == kit.A11yExpand)

		return 1
	case kit.A11yClick:
		panelSetOpen(n, n.Flags&kit.NFCollapsed != 0)

		return 1
	}

	return 0
}
