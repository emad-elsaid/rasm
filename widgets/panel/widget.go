// SPDX-License-Identifier: GPL-3.0-or-later

// Package panel groups widgets under a collapsible, draggable header.
package panel

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/flex"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/panelbody"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// dragPoint records the grip, initial panel position or current drag position.
type dragPoint struct{ X, Y int }

// dragState is a panel's floating drag.
type dragState struct {
	active, trailing bool
	treeIndex, order int
	origin           dragPoint // the panel's place at press
	drawn            dragPoint // where the panel draws while dragged
}

// Panel groups children under a collapsible header with optional reordering.
type Panel struct {
	rasm.AnimationProgress
	rasm.Base

	Header    []rasm.Widget
	OnPin     func(bool)
	OnMove    func(int, int)
	Icon      icons.Icon
	Title     text.Text
	Content   []rasm.Widget
	OnToggle  func(bool)
	DragMode  int
	Collapsed bool
	Pinned    bool

	Body               panelbody.PanelBody
	headers            rasm.ChildList
	Category           string
	drag               dragState
	dragOrig           int
	dragOpen, sweeping bool
}

type itemOwner interface {
	rasm.Widget
	Item(child rasm.Widget) flex.Item
	SetItem(child rasm.Widget, item flex.Item)
}

// Init binds the panel at its final address.
func (n *Panel) Init() {
	if n.Widget() != nil {
		return
	}

	if n.Content != nil {
		n.Body.Content, n.Content = n.Content, nil
	}

	rasm.InitBase(n, &n.headers)
	n.Title.Meta.SetDecorative()

	for _, h := range n.Header {
		n.headers.Add(h)
	}

	n.Header = nil
	rasm.On(n, rasm.Handlers{
		Toggle: func(open bool) {
			if n.OnToggle != nil {
				n.OnToggle(open)
			}
		},
		Pin: func(pin bool) {
			if n.OnPin != nil {
				n.OnPin(pin)
			}
		},
		Move: func(from, to int) {
			if n.OnMove != nil {
				n.OnMove(from, to)
			}
		},
	})
}

// ChildCount includes the fixed body and caption around the header controls.
func (n *Panel) ChildCount() int {
	return 2 + n.headers.ChildCount()
}

// Child returns the body, a header control or the title in paint order.
func (n *Panel) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &n.Body
	case n.ChildCount() - 1:
		return &n.Title
	}

	return n.headers.Child(i - 1)
}

// TextValue returns the panel heading.
func (n *Panel) TextValue() string {
	return n.Title.String
}

// IsCollapsed reports whether the panel is folded.
func (n *Panel) IsCollapsed() bool {
	return n.Collapsed
}

// SetCollapsed folds or opens the panel without sending an input event.
func (n *Panel) SetCollapsed(on bool) {
	n.UpdateStyle(&n.Collapsed, on, true)
}

// Toggle flips the panel without sending an input event.
func (n *Panel) Toggle() {
	n.SetCollapsed(!n.Collapsed)
}

// SetPinned keeps the panel open during group changes.
func (n *Panel) SetPinned(on bool) {
	n.Stale()

	if n.Pinned == on {
		return
	}

	n.Pinned = on
	n.Relayout()
	n.Invalidate()
}

// Metadata identifies a panel with interactive header controls.
func (*Panel) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "panel",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags | rasm.ClsCollapsible,

		DragCursor: input.CursorMove,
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

	return st.drawn.X - n.Box().X, st.drawn.Y - n.Box().Y
}

// panelDragDamage redraws the panel's old and new drawn places.
func panelDragDamage(n *Panel, places ...dragPoint) {
	ctx := n.Ctx()
	if ctx == nil {
		return
	}

	const m = 6 // the panel outline and its text shadow

	for _, p := range places {
		ctx.DirtyRect(rasm.Pixels(p.X-m, p.Y-m, n.Box().W+2*m, n.Box().H+2*m))
	}
}

// panelLiftRect includes floating margins so the whole panel can be redrawn after a move.
func panelLiftRect(n *Panel) image.Rectangle {
	p := dragPoint{n.Box().X, n.Box().Y}
	if st := panelDragState(n); st != nil {
		p = st.drawn
	}

	const m = 6 // the panel outline and its text shadow

	return rasm.Pixels(p.X-m, p.Y-m, n.Box().W+2*m, n.Box().H+2*m)
}

// panelLift records the drawn rect the toolkit damages when the float drops.
func panelLift(n *Panel) {
	if ctx := n.Ctx(); ctx != nil && n.drag.active {
		ctx.SetDragOverlay(rasm.DragOverlay{
			Node: &n.Base, Bounds: panelLiftRect(n),
			X: n.drag.drawn.X, Y: n.drag.drawn.Y,
		})
	}
}

// panelEndDrag drops the drag state and asks for the committed place.
func panelEndDrag(n *Panel) {
	st := panelDragState(n)

	var drawn dragPoint

	if st != nil {
		drawn = st.drawn
	}

	if ctx := n.Ctx(); ctx != nil && ctx.Overlay().Node == &n.Base {
		ctx.SetDragOverlay(rasm.DragOverlay{})
	}

	if st != nil {
		*st = dragState{}
	}

	n.DragMode = 0
	if st != nil {
		panelDragDamage(n, drawn, dragPoint{n.Box().X, n.Box().Y})
	}
}

func panelIsSub(n *Panel) bool {
	p := n.Parent()

	return p != nil && p.Parent() != nil && rasm.Is[*Panel](p.ParentWidget()) &&
		&rasm.As[*Panel](p.ParentWidget()).Body.Base == p
}

func panelHeaderH(n *Panel) int {
	if n.Body.Box().LayoutRect != (rasm.Rect{}) {
		return n.Body.Box().Y - n.Box().Y
	}

	return scalar.IRound(1.25 * rasm.RendererOf(n).LayoutUnit())
}

func panelGripW(n *Panel) int {
	if panelIsSub(n) {
		return 0
	}

	return scalar.IRound(1.15 * float32(rasm.RendererOf(n).Unit())) // from xmax - 1.15 units
}

// Layout combines the header with the visible body height.
func (n *Panel) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	bw, bh := rasm.Layout(&n.Body, rd, rasm.Loose(limits.MaxWidth)).Preferred()
	controls := panelHeaderWidgetsW(rd, n)
	hw := n.Title.Width(
		rd,
		n.Title.String,
	) + picture.IconWidth(
		rd,
		n.Icon,
		n.Title.String,
	) + 3*rd.LayoutUnit() + controls

	open := float32(0)
	if !n.Collapsed {
		open = 1
	}

	if ctx := n.Ctx(); ctx != nil && ctx.AnimRunning(n) {
		open = n.Anim
	}

	u := rd.LayoutUnit()
	hh, hx := 1.25*u, u

	if panelIsSub(n) {
		hx += .7 * u
	}

	width, height = max(bw, hw), hh+bh*open

	cw, _ := limits.Clamp(width, height)

	if limits.MinWidth == limits.MaxWidth {
		header := flex.Layouter{GapUnits: .4, Insets: flex.Insets{Left: hx, Top: (hh - u) / 2, Bottom: (hh - u) / 2}}
		header.Layout(rd, rasm.Tight(cw, hh), n.headerChildren()...)
		rd.Place(rasm.Layout(&n.Body, rd, rasm.Tight(cw, bh)), 0, hh)
	}

	return width, height
}

// Placed updates visibility and drag damage as the panel opens or moves.
func (n *Panel) Placed(rd *rasm.Renderer) {
	animating := false

	if ctx := n.Ctx(); ctx != nil {
		animating = ctx.AnimRunning(n)
		if lift := ctx.Overlay(); lift.Node == &n.Base {
			ctx.DirtyRect(lift.Bounds.Union(panelLiftRect(n)))
			panelLift(n)
		}
	}

	n.Body.SetLayoutVisible(!n.Collapsed || animating)
}

func panelHeaderWidgetsW(rd *rasm.Renderer, n *Panel) float32 {
	width, _ := (&flex.Layouter{GapUnits: 0.4}).Layout(rd, rasm.Loose(0), n.headerChildren()...)

	return width
}

func panelTitleX(rd *rasm.Renderer, n *Panel) float32 {
	// Subpanels add 0.7 units to the label inset.
	sub := float32(0)
	if panelIsSub(n) {
		sub = 0.7
	}

	return float32(rd.Bounds.X) + (sub+1.1)*rd.LayoutUnit() + panelHeaderWidgetsW(rd, n)
}

// Hit routes pointer hits between header controls and visible content.
func (n *Panel) Hit(x, y int) *rasm.Base {
	if y < n.Box().Y+panelHeaderH(n) {
		for i := n.headers.ChildCount() - 1; i >= 0; i-- {
			v := n.headers.ChildBase(i)
			if v.Parent() != &n.Base {
				continue
			}

			if f := rasm.Hit(v, x, y); f != nil {
				return f
			}
		}

		return &n.Base
	}

	if n.Collapsed {
		return nil
	}

	return rasm.Hit(&n.Body, x, y)
}

func panelYInHeader(n *Panel, y int) bool {
	return y < n.Box().Y+panelHeaderH(n)
}

func panelOnGrip(n *Panel, x, y int) bool {
	gw := panelGripW(n)

	return gw != 0 && x >= n.Box().X+n.Box().W-gw && y < n.Box().Y+panelHeaderH(n)
}

// panelIconY is the header icon center: y + hh/2.
func panelIconY(n *Panel) float32 {
	return float32(n.Box().Y) + float32(panelHeaderH(n))*0.5
}

// CursorAt requests the move cursor only over the drag grip.
func (n *Panel) CursorAt(x, y int) int {
	if panelOnGrip(n, x, y) {
		return input.CursorMove
	}

	return input.CursorDefault
}

func panelSetOpen(n *Panel, open bool) {
	if n.ApplyDragToggle(open) {
		rasm.Emit(n, rasm.EvChange, nil, scalar.Btof(open), 0)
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

	n.Relayout()

	return true
}

func panelOrder(c *rasm.Base) int {
	if owner := rasm.As[itemOwner](c.ParentWidget()); owner != nil {
		return owner.Item(c).Order
	}

	return 0
}

// Move events index content in stable layout order before axis reversal.
func panelIndex(n *Panel) int {
	if n.Parent() == nil {
		return -1
	}

	index, order := 0, panelOrder(&n.Base)
	before := true

	count, child := n.Parent().ChildCount(), n.Parent().ChildBase
	if owner, ok := n.ParentWidget().(interface{ Members() *rasm.ChildList }); ok {
		if members := owner.Members(); members.ChildCount() > 0 {
			count, child = members.ChildCount(), members.ChildBase
		}
	}

	for i := range count {
		c := child(i)
		if c.Parent() != n.Parent() {
			continue
		}

		if c == &n.Base {
			before = false

			continue
		}

		if other := panelOrder(c); other < order || other == order && before {
			index++
		}
	}

	return index
}

func panelUsePin(n *Panel) bool {
	sidebar, ok := n.ParentWidget().(interface{ TabsVisible() bool })

	return ok && !panelIsSub(n) && sidebar.TabsVisible()
}

func panelOnPin(n *Panel, x, y int) bool {
	uu := float32(rasm.RendererOf(n).Unit())

	return panelUsePin(n) && n.Pinned && y < n.Box().Y+panelHeaderH(n) &&
		x >= n.Box().X+n.Box().W-int(2.2*uu) && x < n.Box().X+n.Box().W-int(1.2*uu)
}

func panelTogglePin(n *Panel) {
	n.Pinned = !n.Pinned
	n.Parent().Relayout()
	n.Parent().Invalidate()
	rasm.Emit(n, rasm.EvToggle, nil, -1, scalar.Btof(n.Pinned))
}

// Press handles header actions and starts grip dragging.
func (n *Panel) Press(e *input.Event) int {
	n.sweeping = false

	if panelUsePin(n) && panelYInHeader(n, e.Y) && (e.Mods&input.Shift != 0 || panelOnPin(n, e.X, e.Y)) {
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

		at := dragPoint{n.Box().X, n.Box().Y}

		n.drag = dragState{active: true, origin: at, drawn: at}
		if p := n.Parent(); p != nil {
			n.drag.treeIndex = p.ChildIndex(&n.Base)
			n.drag.trailing = n.drag.treeIndex == p.ChildCount()-1
			n.drag.order = panelOrder(&n.Base)
		}

		panelLift(n)

		return 1
	}

	if e.Mods&input.Ctrl != 0 && n.Parent() != nil { // Ctrl+click: collapse all others
		for _, s := range n.Parent().ChildBases() {
			if sibling := rasm.As[*Panel](s); sibling != nil {
				panelSetOpen(sibling, sibling == n)
			}
		}

		return 1
	}

	panelSetOpen(n, n.Collapsed)

	n.sweeping = true
	n.dragOpen = !n.Collapsed

	return 1
}

// PanelBody returns the nested content container.
func (n *Panel) PanelBody() *panelbody.PanelBody {
	return &n.Body
}

// TrackPress sweeps headers vertically from the original press.
func (n *Panel) TrackPress(_, y int) bool {
	ctx := n.Ctx()
	if !n.sweeping || ctx == nil {
		return false
	}

	return checkbox.Sweep(&n.Base, ctx.PressX, ctx.PressY, ctx.PressX, y, func(target *rasm.Base) bool {
		other := rasm.As[*Panel](target)

		return other != nil && other.ApplyDragToggle(n.dragOpen)
	})
}

// Drag updates the panel position during reordering.
func (n *Panel) Drag(e *input.Event) int {
	p := n.Parent()
	if n.DragMode != 1 || p == nil {
		return 0
	}

	// Restrict dragging and reordering to the parent's stacking axis.
	horizontal, reverse := flex.Axis(p)
	panelMoveDrag(n, e, horizontal)

	if target := n.crossedPanel(e, horizontal, reverse); target != nil {
		n.moveAcross(target)
	}

	return 1
}

func panelMoveDrag(n *Panel, e *input.Event, horizontal bool) {
	st := panelDragState(n)
	if st == nil {
		return
	}

	prev := st.drawn
	if horizontal {
		st.drawn.X = st.origin.X + e.Dx
	} else {
		st.drawn.Y = st.origin.Y + e.Dy
	}

	panelLift(n)
	panelDragDamage(n, prev, st.drawn)
}

// Release drops the panel before reporting its new index.
func (n *Panel) Release(e *input.Event) int {
	n.sweeping = false

	moved := n.DragMode == 1
	to := panelIndex(n)
	panelEndDrag(n) // first: the move's handler may free the panel

	if moved {
		from := n.dragOrig
		if from >= 0 && to >= 0 && from != to {
			rasm.Emit(n, rasm.EvMove, nil, float64(from), float64(to)) // instanced panels reorder their data
		}
	}

	return 1
}

// Cancel restores the original sibling order after a canceled drag.
func (n *Panel) Cancel() {
	n.sweeping = false
	if n.DragMode != 1 {
		return
	}

	if p := n.Parent(); p != nil && n.dragOrig >= 0 {
		if !n.moveTo(n.drag.treeIndex, n.drag.order) && n.drag.trailing {
			// A new divider can occupy the original slot.
			n.moveTo(p.ChildCount()-1, n.drag.order)
		}
	}

	panelEndDrag(n)
}

// Key toggles expansion with Enter, Space or A without Ctrl.
func (n *Panel) Key(e *input.Event) int {
	enter := input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter")
	toggle := input.KeysymIs(e.Keysym, "a") && e.Mods&input.Ctrl == 0

	if enter || input.KeysymIs(e.Keysym, "space") || toggle {
		panelSetOpen(n, n.Collapsed) // A over a header toggles the panel.

		return 1
	}

	return 0
}

// Draw paints the panel backdrop, title and header controls.
func (n *Panel) Draw(rd *rasm.Renderer) {
	hh := panelHeaderH(n)
	uu := float32(rasm.RendererOf(n).Unit())
	sub := panelIsSub(n)
	open := !n.Collapsed
	rad := rd.Theme.PanelRoundness * 0.5 * uu

	// backdrop: the body (open), then the header for top-level panels
	if open {
		pad := float32(0)
		if sub {
			pad = 0.1 * uu // sub-panels: inset by 0.1 units
		}

		rd.Background = rd.Theme.PanelBack
		if sub {
			rd.Background = rd.Theme.PanelSubBack
		}

		rd.RoundBox(
			float32(rd.Bounds.X)+pad,
			float32(rd.Bounds.Y+hh),
			float32(rd.Bounds.W)-2*pad,
			float32(rd.Bounds.H-hh)-pad,
			rad,
			rasm.CnrBL|rasm.CnrBR,
			colors.RGBA(rd.Background),
		)
	}

	if !sub {
		corners := rasm.CnrAll
		if open {
			corners = rasm.CnrTL | rasm.CnrTR
		}

		rd.RoundBox(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(hh), rad, corners,
			colors.RGBA(rd.Theme.PanelHeader))
	}

	panelDrawHeader(rd, n, hh, uu, sub, open)

	if sub {
		return
	}

	panelDrawGripAndBorder(rd, n, hh, uu, rad, open)
}

func panelDrawHeader(rd *rasm.Renderer, n *Panel, hh int, uu float32, sub, open bool) {
	wx := float32(rd.Bounds.X)
	if sub {
		wx += 0.7 * uu
	}

	alpha := float32(0.8)
	if float32(rd.Bounds.W) < 4*uu { // dim as its space shrinks to nothing
		alpha *= max((float32(rd.Bounds.W)-uu)/(3*uu), 0)
	}

	isz := float32(rasm.RendererOf(n).IconSize())
	icy := float32(rd.Bounds.Y+hh) - float32(hh)*0.17 - isz*0.5

	if open {
		icy = float32(rd.Bounds.Y+hh) - float32(hh)*0.14 - isz*0.5
	}

	rd.DisclosureArrow("panel", open, wx+float32(hh)*0.2+isz*0.5, icy, rd.Theme.Text, alpha, 0)

	tx := panelTitleX(rd, n)
	if n.Title.Visible() && !n.Icon.IsZero() {
		rd.Icon(n.Icon, tx+isz*0.5, float32(rd.Bounds.Y)+float32(hh)*0.5, nil, 1, 0)

		tx += isz + 0.25*uu
	}

	// The title extends two pixels below the header and uses a shadow only for top-level panels.
	end := float32(rd.Bounds.X + rd.Bounds.W)
	if !sub {
		end -= uu
	}

	tr := rasm.Pixels(int(tx)-rasm.RendererOf(n).Pad(), rd.Bounds.Y, int(end)-int(tx)+rasm.RendererOf(n).Pad(), hh+2)
	old := rd.Shadow

	if sub {
		rd.Shadow = 1
	} else {
		rd.Shadow = 3
	}

	n.Title.Paint(rd, tr, n.Title.String, rd.Theme.Text, rasm.AlignLeft, rd.Pad())

	rd.Shadow = old

	if n.Pinned && panelUsePin(n) {
		// the pin icon: xmax - 2.2 units
		rd.Icon(icons.Pinned(), float32(rd.Bounds.X+rd.Bounds.W)-2.2*uu+isz*0.5,
			float32(rd.Bounds.Y)+float32(hh)*0.5, &rd.Theme.Text, 1, 0)
	}
}

func panelDrawGripAndBorder(rd *rasm.Renderer, n *Panel, hh int, uu, rad float32, open bool) {
	isz := float32(rasm.RendererOf(n).IconSize())
	// the grip: x = xmax - 1.15 units, alpha 0.5, the title color
	ga := float32(0.5)
	if float32(rd.Bounds.W) < 5*uu {
		ga *= max((float32(rd.Bounds.W)-uu)/(4*uu), 0)
	}

	rd.Icon(icons.Grip(), float32(rd.Bounds.X+rd.Bounds.W)-1.15*uu+isz*0.5,
		float32(rd.Bounds.Y)+float32(hh)*0.5, &rd.Theme.Text, ga, 0)

	c := colors.RGBA(rd.Theme.PanelOutline)
	if c[3] > 0 {
		bh := float32(rd.Bounds.H)
		if !open {
			bh = float32(hh)
		}

		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), bh},
			Rad:  rad, Radi: rad - 1, Corners: rasm.CnrAll,
			Outline: c, Pixelsize: 1,
		})
	}
}

// DrawTree paints the panel and clips its children during transitions.
func (n *Panel) DrawTree(rd *rasm.Renderer) {
	if !n.Visible() {
		return
	}

	if dx, dy := panelDragOffset(n); dx != 0 || dy != 0 { // the drag floats; layout stays put
		rd.Translate(dx, dy)
		defer rd.Translate(-dx, -dy)
	}

	r := rasm.Pixels(rd.Bounds.X-3, rd.Bounds.Y-3, rd.Bounds.W+6, rd.Bounds.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	n.Draw(rd)
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H) // the body slides under the panel edge
	rasm.DrawFilteredKids(&n.Base, rd, func(c *rasm.Base) bool { return c != &n.Title.Base })
	rd.ClipPop()
}

// A11yDo handles accessibility requests to expand or collapse the panel.
func (n *Panel) A11yDo(item, action int) int {
	switch action {
	case a11y.Expand, a11y.Collapse:
		panelSetOpen(n, action == a11y.Expand)

		return 1
	case a11y.Click:
		panelSetOpen(n, n.Collapsed)

		return 1
	}

	return 0
}

// SetCategory moves the panel to the named sidebar tab.
func (n *Panel) SetCategory(name string) {
	n.Category = name
	n.Relayout()
}

// SidebarCategory identifies the sidebar tab containing this panel.
func (n *Panel) SidebarCategory() string {
	return n.Category
}

// Compare the pointer to rendered midpoints, but use the current layout order
// to decide which siblings were crossed. Motion can precede the next frame.
func (n *Panel) crossedPanel(e *input.Event, horizontal, reverse bool) *rasm.Base {
	pos := e.Y
	if horizontal {
		pos = e.X
	}

	var target *rasm.Base

	order := panelOrder(&n.Base)
	before := true
	distance := 0

	for _, c := range n.Parent().ChildBases() {
		if c == &n.Base {
			before = false

			continue
		}

		if !c.Visible() || !rasm.Is[*Panel](c) {
			continue
		}

		mid := c.Box().Y + c.Box().H/2
		if horizontal {
			mid = c.Box().X + c.Box().W/2
		}

		other := panelOrder(c)
		earlier := other < order || other == order && before
		insertBefore := (pos < mid) != reverse
		delta := scalar.AbsInt(pos - mid)

		if earlier == insertBefore && (target == nil || delta < distance) {
			target = c
			distance = delta
		}
	}

	return target
}

func (n *Panel) moveAcross(target *rasm.Base) {
	p := n.Parent()
	from, to := p.ChildIndex(&n.Base), p.ChildIndex(target)
	order, other := panelOrder(&n.Base), panelOrder(target)
	// Join the target's order group on the far side of the crossed sibling.
	if order < other && from > to {
		to++
	} else if order > other && from < to {
		to--
	}

	n.moveTo(to, other)
}

func (n *Panel) moveTo(index, order int) bool {
	parent, ok := n.ParentWidget().(interface {
		Move(child rasm.Widget, index int) bool
	})
	if !ok || !parent.Move(n, index) {
		return false
	}

	if owner, ok := parent.(itemOwner); ok {
		item := owner.Item(n)
		if item.Order != order {
			item.Order = order
			owner.SetItem(n, item)
		}
	}

	return true
}

func (n *Panel) headerChildren() []*rasm.Base {
	var controls []*rasm.Base

	for i := range n.headers.ChildCount() {
		if c := n.headers.ChildBase(i); c.Parent() == &n.Base {
			controls = append(controls, c)
		}
	}

	return controls
}
