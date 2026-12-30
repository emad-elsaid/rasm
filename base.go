// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"image"
	"iter"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/input"
)

// Base holds shared widget state. Do not copy it after initialization.
type Base struct {
	widget Widget
	Meta   Metadata
	parent *Base
	list   *ChildList

	ctxRoot   *Context // set on a context's root
	handler   *handlerBinding
	click     *ClickAction
	frame     *frameState
	detached  *anim.Player
	detaching *Base
	visuals   *paintTracks

	LayoutRect               Rect // exact bounds for child placement
	localX, localY           float32
	localW, localH           float32
	constraints              Constraints
	layoutGen                *LayoutEpoch
	natFont, layoutFont      float32
	X, Y, W, H               int             // snapped edges for painting and input
	shown                    image.Rectangle // where the last layout put it (empty: not shown)
	Reach                    int             // how far past its rect it and its kids draw
	natW, natH, natWidth     float32
	basisWidth               float32 // Negative until NaturalW measures the current placement.
	natGen                   *LayoutEpoch
	paintRevision            uint64
	natScale                 float32
	layoutScale              float32
	Corners                  int
	layoutHidden             bool
	Retained                 bool // the host owns the widget after its parent is freed
	Hidden, Disabled         bool // Use SetVisible and SetEnabled after Init to end active interactions.
	Events, ViewEvents       bool // Forward input and view changes.
	arrange, configured      bool
	children                 childMode
	relative                 bool
	freed, fixed             bool
	managed                  bool
	translatable             bool
	measurePending           bool
	damageReady, reuseDamage bool

	CursorOverride int
	FontScale      float32
	HeightUnits    float32
	viewSeen       *[4]float32

	Geom *Geom // requested size and clip

	Accessibility a11y.Links

	// handler receives this node's events (typed). Nil: nobody.
	On func(Event)
}

type childMode uint8

const (
	ordinaryChildren childMode = iota
	initializing
	attachingComponents
	probingChildren
	declaredChildren
)

// Widget flags.
const (
	ClsInteractive = 1 << 0
	ClsValue       = 1 << 1
	ClsPopup       = 1 << 2
	ClsButtons     = 1 << 3
	ClsDrags       = 1 << 4
	ClsCollapsible = 1 << 5 // hides its content while collapsed
	ClsBoundedTree = 1 << 6 // DrawTree stays within the subtree's layout bounds and declared overhang
)

// Visible reports whether both the widget and its parent layout allow it to appear.
func (n *Base) Visible() bool {
	return !n.Hidden && !n.layoutHidden
}

// SetLayoutVisible updates visibility during arrangement without scheduling a second layout.
func (n *Base) SetLayoutVisible(on bool) {
	if n.Hidden == on {
		n.staleDamage()
	}

	if !n.Hidden && !on {
		if ctx := n.Ctx(); ctx != nil {
			ctx.forgetHover(n)
		}
	}

	n.Hidden = !on
}

// EventsEnabled reports whether direct input and configuration events are requested.
func (n *Base) EventsEnabled() bool {
	return n.Events
}

// ViewEventsEnabled reports whether this widget watches its visible range.
func (n *Base) ViewEventsEnabled() bool {
	return n.ViewEvents
}

// SetLayoutHidden reports whether layout suppression changed, independently of widget visibility.
func (n *Base) SetLayoutHidden(hidden bool) bool {
	if n.layoutHidden == hidden {
		return false
	}

	n.layoutHidden = hidden
	n.staleDamage()

	ctx := n.Ctx()
	if !hidden || ctx == nil {
		return true
	}

	// A commit callback can restore the page during a nested layout.
	if focus := ctx.Focus; focus.IsWithin(n) {
		hover := ctx.IME.commitPending()

		if n.layoutHidden && ctx.Focus == focus {
			ctx.EndEdit(true)
		}

		ctx.dismissOriginalHover(hover)
	}

	if n.layoutHidden {
		ctx.forgetInput(n, true)
	}

	return true
}

// Enabled reports whether the widget and all its ancestors are enabled.
func (n *Base) Enabled() bool {
	for p := n; p != nil; p = p.parent {
		if p.Disabled {
			return false
		}
	}

	return true
}

// Lineage yields the node and its parents up to the root.
func (n *Base) Lineage() iter.Seq[*Base] {
	return func(yield func(*Base) bool) {
		for p := n; p != nil; p = p.parent {
			if !yield(p) {
				return
			}
		}
	}
}

// Init rejects direct initialization without a concrete owner.
func (n *Base) Init() {
	if n.widget == nil {
		panic("rasm: implement Init on the concrete widget")
	}
}

// BaseWidget exposes the tree node shared by widgets that embed Base.
func (n *Base) BaseWidget() *Base {
	return n
}

// A11yLinks returns the widget's stable reader identity and subtree links.
func (n *Base) A11yLinks() *a11y.Links {
	if n == nil {
		return nil
	}

	return &n.Accessibility
}

// A11yParent returns the parent or nil at the root.
func (n *Base) A11yParent() a11y.Source {
	return accessible(n.parent)
}

// A11yChild returns a child in tree order or nil past the end.
func (n *Base) A11yChild(i int) a11y.Source {
	return accessible(n.ChildBase(i))
}

// A11yContext returns the window containing the widget.
func (n *Base) A11yContext() a11y.Context {
	if ctx := n.Ctx(); ctx != nil {
		return ctx
	}

	return nil
}

// A11yInfo reports the widget's role, pixel bounds and input capabilities.
func (n *Base) A11yInfo() a11y.Info {
	return a11y.Info{
		Role: n.Meta.A11yRole, X: n.X, Y: n.Y, W: n.W, H: n.H,
		Interactive: n.Meta.Flags&ClsInteractive != 0,
		Value:       n.Meta.Flags&ClsValue != 0,
		Collapsible: n.Meta.Flags&ClsCollapsible != 0,
		Popup:       n.Has(CapPopupOwner),
		Multiline:   n.Has(CapMultilineInput),
	}
}

// A11yControl exposes the concrete widget's optional reader capabilities.
func (n *Base) A11yControl() any {
	return n.widget
}

// A11yFocus gives keyboard focus to an editor requested by the reader.
func (n *Base) A11yFocus() {
	if ctx := n.Ctx(); ctx != nil {
		ctx.FocusNode(n)
	}
}

// A11yKey routes a reader keystroke through the widget's key handler.
func (n *Base) A11yKey(e *input.Event) bool {
	return NodeKey(n, e)
}

// A11yRequest delivers a host action or requests the initial tree for nil.
func (n *Base) A11yRequest(req *a11y.Request) {
	if req == nil {
		Emit(n, EvA11yTree, nil, 0, 0)

		return
	}

	Emit(n, EvA11yAction, req, float64(req.Action), 0)
}

// InitBase binds components and initializes fixed children once; invalid child declarations panic.
func InitBase(w Widget, parts ...Component) *Base {
	n := BaseOf(w)
	if n == nil || n.widget != nil && (n.children != initializing || n.widget != w) {
		return n
	}

	n.widget = w
	n.children = attachingComponents

	if _, ok := w.(Framer); ok {
		n.frame = &frameState{}
	}

	if provider, ok := w.(MetadataProvider); ok {
		n.Meta = provider.Metadata()
	}

	n.arrange = true
	n.Corners = cmp.Or(n.Corners, CnrAll)

	for _, part := range parts {
		part.AttachTo(n)
	}

	n.initChildren()

	return n
}

// BaseOf returns the shared state of w, or nil for a nil widget.
func BaseOf(w Widget) *Base {
	if n, ok := w.(*Base); ok {
		return n
	}

	if w == nil {
		return nil
	}

	// A typed nil panics in the promoted method wrapper before it reaches Base.
	defer func() { _ = recover() }()

	return w.embeddedBase()
}

// InitWidget initializes an unbound widget in place and returns nil for a freed or mismatched owner.
func InitWidget(w Widget) *Base {
	n := BaseOf(w)
	if n == nil || n.freed || n.children == initializing {
		return nil
	}

	if n.widget == nil {
		// Reserve the caller's identity so a promoted Init cannot bind an inner widget.
		n.widget, n.children = w, initializing

		w.Init()

		if n.children == initializing {
			n.widget, n.children = nil, ordinaryChildren

			return nil
		}
	}

	if n.freed || n.widget.embeddedBase() != n || w != n && w != n.widget {
		return nil
	}

	return n
}

func accessible(n *Base) a11y.Source {
	if n == nil {
		return nil
	}

	return n
}

// Type returns the widget type name from its metadata.
func (n *Base) Type() string {
	return n.Meta.Name
}

// Ctx returns the context containing the widget, or nil if detached.
func (n *Base) Ctx() *Context {
	for ; n != nil; n = n.parent {
		if n.ctxRoot != nil {
			return n.ctxRoot
		}
	}

	return nil
}

// Widget returns the concrete instance bound by InitBase, or nil for a missing node.
func (n *Base) Widget() Widget {
	if n == nil || n.children == initializing {
		return nil
	}

	return n.widget
}

// Parent returns the parent node, including a popup or hover anchor.
func (n *Base) Parent() *Base {
	return n.parent
}

// ParentWidget returns the owning parent, or nil at the root.
func (n *Base) ParentWidget() Widget {
	return n.parent.Widget()
}

// ChildIndex returns the logical slot, including a borrowed child, or -1 if absent.
func (n *Base) ChildIndex(child *Base) int {
	for i := range n.ChildCount() {
		if n.ChildBase(i) == child {
			return i
		}
	}

	return -1
}

// ChildBase returns the child node at i, or nil outside the child list.
func (n *Base) ChildBase(i int) *Base {
	if n.children == declaredChildren {
		return BaseOf(n.widget.Child(i))
	}

	return n.list.ChildBase(i)
}

// ChildBases visits active children at their logical indices, skipping slots lent to popups.
func (n *Base) ChildBases() iter.Seq2[int, *Base] {
	return func(yield func(int, *Base) bool) {
		for i := range n.ChildCount() {
			child := n.ChildBase(i)
			if child != nil && child.parent == n && !yield(i, child) {
				return
			}
		}
	}
}

// ChildCount returns the number of direct children.
func (n *Base) ChildCount() int {
	if n.children == declaredChildren {
		return n.widget.ChildCount()
	}

	if n.children == probingChildren {
		n.children = ordinaryChildren
	}

	return n.list.ChildCount()
}

// Child returns the widget at index i, or nil outside the child list.
func (n *Base) Child(i int) Widget {
	if n.children == declaredChildren {
		return n.widget.Child(i)
	}

	if n.children == probingChildren {
		n.children = ordinaryChildren
	}

	return n.list.Child(i)
}

// Children visits active children in tree order.
func (n *Base) Children() iter.Seq[Widget] {
	return func(yield func(Widget) bool) {
		for _, child := range n.ChildBases() {
			if !yield(child.widget) {
				return
			}
		}
	}
}

// Detaching reports whether the current parent is removing the widget.
func (n *Base) Detaching() bool {
	return n.parent != nil && n.detaching == n.parent
}

// Invalidate requests paint for the widget's bounds and overhang without changing layout.
func (n *Base) Invalidate() {
	if n == nil {
		return
	}

	var ctx *Context

	for p := n; p != nil; p = p.parent {
		p.paintRevision++
		if p.ctxRoot != nil {
			ctx = p.ctxRoot

			break
		}
	}

	if ctx == nil {
		return
	}

	n = ctx.paintOwner(n)

	if ctx.dragging && ctx.Grab != nil && n.IsWithin(ctx.Grab) {
		n = ctx.Grab
		if ctx.overlay.Node == n {
			ctx.DirtyRect(ctx.overlay.Bounds)
		}
	}

	ctx.damageGrown(NodeRect(n), damageMargin(n, nodeInPopup(n)))
}

// Redraw requests fresh layout and paint for the widget and its descendants.
func (n *Base) Redraw() {
	ctx := n.Ctx()
	if !n.redrawTree(ctx) {
		return
	}

	n.Relayout()
	invalidateReach(n)

	if ctx != nil && ctx.dragging && n.IsWithin(ctx.Grab) {
		ctx.Grab.Invalidate()
	}
}

// Relayout invalidates measurements and requests a layout pass.
func (n *Base) Relayout() {
	n.Stale()

	if ctx := n.Ctx(); ctx != nil {
		ctx.LayoutDirty = true
		ctx.Request()
	}
}

// PaintRevision includes descendant invalidations and damage without a known widget.
func (n *Base) PaintRevision() uint64 {
	if ctx := n.Ctx(); ctx != nil {
		return n.paintRevision + ctx.externalPaint
	}

	return n.paintRevision
}

// Stale propagates placement to the root and measurement up to an independent size boundary.
func (n *Base) Stale() {
	var child *Base

	measure := true
	for ; n != nil; n = n.parent {
		if measure && child != nil && n.natGen != nil {
			if owner, ok := n.widget.(interface{ IndependentSize(child *Base) bool }); ok {
				measure = !owner.IndependentSize(child)
			}
		}

		if measure {
			n.natGen = nil
		}

		n.arrange = true
		n.layoutGen = nil
		n.damageReady = false
		n.paintRevision++

		child = n
	}
}

// Free releases a tree; fixed fields and managed children can only be released by their owner.
func (n *Base) Free() {
	if n == nil || n.freed || n.fixed {
		return
	}

	if n.parent != nil && n.ordinaryList() == nil {
		if ctx := n.Ctx(); ctx != nil {
			ctx.releaseLayer(n)
		}

		return
	}

	if n.parent != nil && !returnBody(n) {
		return
	}

	var hooks *a11y.Hooks

	ctx := n.Ctx()
	if ctx != nil {
		hooks = ctx.a11yHooks.Load()
	}

	n.freeTree(ctx, hooks)
}

// IsWithin reports whether the widget is subtree or one of its descendants.
func (n *Base) IsWithin(subtree *Base) bool {
	for ; n != nil; n = n.parent {
		if n == subtree {
			return true
		}
	}

	return false
}

// AnimationVisible excludes hidden widgets and descendants of collapsed containers.
func (n *Base) AnimationVisible() bool {
	for p := range n.Lineage() {
		if !p.Visible() || (p.Meta.Flags&ClsCollapsible != 0 && p != n && collapsed(p)) {
			return false
		}
	}

	return true
}

// AnimationPlayer returns a widget scope that follows the current context or a detached clock.
func (n *Base) AnimationPlayer() anim.Scope {
	return anim.Follow(n)
}

// AnimationClock returns the current context or detached playback clock.
func (n *Base) AnimationClock() *anim.Player {
	if ctx := n.Ctx(); ctx != nil && ctx.Playback != nil {
		return ctx.Playback
	}

	if n.detached == nil {
		n.detached = anim.NewPlayerWithOwners(animationOwner)
	}

	return n.detached
}

func animationOwner(owner any) any {
	if n, ok := owner.(*Base); ok && n != nil && n.widget != nil {
		return n.widget
	}

	return owner
}

// UpdateStyle sets a style flag and invalidates drawing or layout on change.
func (n *Base) UpdateStyle(field *bool, on, layout bool) {
	n.Stale()

	if *field == on {
		return
	}

	*field = on

	if layout {
		n.Relayout()
	}

	n.Invalidate()
}

// Contains reports whether the point lies inside the widget, excluding the right and bottom edges.
func (n *Base) Contains(x, y int) bool {
	return x >= n.X && x < n.X+n.W && y >= n.Y && y < n.Y+n.H
}

// Hovered reports whether the widget is enabled and under the pointer.
func (n *Base) Hovered() bool {
	ctx := n.Ctx()

	return ctx != nil && ctx.Hover == n && n.Enabled()
}

// Pressed reports whether the widget is both grabbed and hovered.
func (n *Base) Pressed() bool {
	ctx := n.Ctx()

	return ctx != nil && ctx.Grab == n && ctx.Hover == n
}

// SetGeometry updates the requested size and clip.
func (n *Base) SetGeometry(g Geom) {
	if n.Geom != nil && *n.Geom == g {
		return
	}

	if ctx := n.Ctx(); ctx != nil && (g.HasClip || n.Geom != nil && n.Geom.HasClip) {
		bounds := ctx.drawingReach(n)
		old, next := n.Geom.clip(bounds), g.clip(bounds)

		if old != next {
			ctx.DirtyRect(old.Union(next))
		}
	}

	n.Geom = &g
	n.Relayout()
}

// RequestFrame schedules a frame after delay, or immediately for nonpositive delays.
func (n *Base) RequestFrame(delay time.Duration) {
	c := n.frame
	if c == nil {
		return
	}

	ctx := n.Ctx()

	if delay <= 0 {
		c.wantFrame = true

		if ctx != nil {
			ctx.Request()
		}

		return
	}

	if c.remaining > 0 {
		c.remaining = min(c.remaining, delay)

		return
	}

	due := ctx.Now().Add(delay)
	if !c.wakeAt.IsZero() && !due.Before(c.wakeAt) {
		return
	}

	c.wakeAt = due
	c.virtual = ctx != nil && ctx.virtualTime()

	if ctx != nil && ctx.trackFrame(n) {
		ctx.armTimer()
	}
}

// MoveHandlers transfers callbacks and their attached state when a widget takes over a template.
func (n *Base) MoveHandlers(from Widget) {
	src := BaseOf(from)
	if src == nil || n == src {
		return
	}

	n.On, src.On = src.On, nil
	n.handler, src.handler = src.handler, nil
	n.click, src.click = src.click, nil

	if n.handler != nil {
		n.handler.owner = n
	}
}

// SetHeight sets the requested height in widget units.
func (n *Base) SetHeight(u float32) {
	n.Stale()

	n.HeightUnits = u
	n.Relayout()
}

// SetFontScale scales text relative to the default font size. Zero inherits the parent's scale.
func (n *Base) SetFontScale(s float32) {
	n.FontScale = s
	n.Relayout()
	n.Invalidate()
}

// SetCursor overrides the hover cursor; a negative value restores the widget default.
func (n *Base) SetCursor(c int) {
	n.Stale()

	n.CursorOverride = max(c+1, 0)
	if ctx := n.Ctx(); ctx != nil && (ctx.Hover == n || ctx.Grab == n) {
		ctx.updateCursor()
	}
}

// SetVisible includes or excludes the widget from layout and drawing.
func (n *Base) SetVisible(on bool) {
	n.setInteractive(&n.Hidden, on, true)
}

// SetEnabled controls whether the widget accepts interaction.
func (n *Base) SetEnabled(on bool) {
	if n.Disabled == !on {
		return
	}

	n.setInteractive(&n.Disabled, on, false)

	if n.ChildCount() > 0 {
		invalidateReach(n)
	}
}

// SetEvents enables direct input and configuration events on the node.
func (n *Base) SetEvents(on bool) {
	n.UpdateStyle(&n.Events, on, false)
}

// SetViewEvents requests notifications when the visible range changes.
func (n *Base) SetViewEvents(on bool) {
	n.ViewEvents = on
	n.watchView()
	n.Invalidate()
}

// ForgetTween releases a removed part's paint tracks even if the widget is clipped.
func (n *Base) ForgetTween(key any) {
	if n.visuals != nil {
		delete(n.visuals.values, key)
		delete(n.visuals.styles, key)
	}
}

// Has reports whether the widget has any requested capability; nil nodes have none.
func (n *Base) Has(want Capability) bool {
	return n != nil && n.Meta.Has(want)
}

// ShiftTree translates a subtree for painting; undo the shift before returning from DrawTree.
func (n *Base) ShiftTree(dx, dy int) {
	n.LayoutRect.Translate(float32(dx), float32(dy))

	n.X += dx
	n.Y += dy

	if g := n.Geom; g != nil && g.HasClip {
		g.Clip = g.Clip.Add(image.Pt(dx, dy))
	}

	for _, c := range n.ChildBases() {
		c.ShiftTree(dx, dy)
	}
}

// CachedSize reports the last measured size without triggering layout.
func (n *Base) CachedSize() (width, height float32) {
	return n.natW, n.natH
}

// MeasuredForPlacement reports whether the last measurement used the assigned width.
func (n *Base) MeasuredForPlacement() bool {
	r := n.LayoutRect

	return n.natGen != nil && (n.natWidth == r.W() || r.Xmin+n.natWidth == r.Xmax)
}

// ResetMeasurement forces the next Natural call to measure this node at its new width.
func (n *Base) ResetMeasurement() {
	n.natGen = nil
	n.measurePending = true

	for ; n != nil; n = n.parent {
		n.layoutGen = nil
	}
}

// Reflow requests one more measurement during layout when placement changes the natural size.
func (n *Base) Reflow() {
	n.Stale()

	if ctx := n.Ctx(); ctx != nil {
		ctx.reflow = true
	}
}

func (n *Base) watchView() {
	if !n.ViewEvents {
		n.viewSeen = nil

		return
	}

	if n.viewSeen == nil {
		if ctx := n.Ctx(); ctx != nil {
			ctx.hasViewListeners = true
		}
	}
}

func (n *Base) deliver(ctx *Context, e Event) {
	on := n.On
	if _, ok := e.(ClickEvent); ok && n.handler == nil && n.click != nil {
		n.click.invoke()
	}

	if !ctx.closed && on != nil {
		on(e)
	}
}

func (n *Base) initChildren() {
	// Detect promoted Base readers once, before enabling dispatch to the owner.
	n.children = probingChildren

	count := n.widget.ChildCount()
	mode := n.children

	n.children = probingChildren

	if count < 0 || n.widget.Child(count) != nil || mode != n.children || n.widget.Child(-1) != nil {
		panic("rasm: define Child and ChildCount together with dense, zero-based indices")
	}

	if mode == ordinaryChildren {
		if count != 0 {
			panic("rasm: use a named ChildList for dynamic children alongside fixed fields")
		}

		return
	}

	n.children = declaredChildren
	for i := range count {
		n.initChild(i)
	}
}

func (n *Base) initChild(i int) {
	w := n.widget.Child(i)
	child := BaseOf(w)

	if child == nil || child.parent != nil || child.ctxRoot != nil || n.IsWithin(child) {
		panic("rasm: declared children must be distinct, detached widgets")
	}

	if child.freed || child.widget != nil && child.widget != w {
		panic("rasm: declared children must retain their concrete owner")
	}

	child.parent, child.fixed = n, true

	if InitWidget(w) != child || child.parent != n || n.widget.Child(i) != w {
		panic("rasm: initialize each declared child at its final address")
	}
}

func (n *Base) unplacedLeaf() bool {
	return n.LayoutRect == (Rect{}) && !n.relative && n.layoutGen == nil && n.ChildCount() == 0
}

func (n *Base) logicalParent() *Base {
	if n.parent != nil && n.parent.borrowedBody() == n {
		return n.parent.parent
	}

	return n.parent
}

func (n *Base) fontScale(rd *Renderer) float32 {
	for ; n != nil; n = n.parent {
		if n.FontScale > 0 {
			return n.FontScale
		}
	}

	return rd.TextScale
}

func (n *Base) borrowedBody() *Base {
	if n.list != nil && n.list.owner == nil {
		return n.list.ChildBase(0)
	}

	return nil
}

func (n *Base) ordinaryList() *ChildList {
	p := n.logicalParent()
	if p == nil || n.fixed || p.managed || !p.list.bound() {
		return nil
	}

	if !slices.Contains(p.list.nodes, n) {
		return nil
	}

	return p.list
}

func (n *Base) staleDamage() {
	if n.unplacedLeaf() {
		n.Invalidate()
	}

	for ; n != nil && n.damageReady; n = n.parent {
		n.damageReady = false
	}
}

func (n *Base) redrawTree(ctx *Context) bool {
	if ctx != nil && ctx.closed {
		return false
	}

	if n == nil {
		return true
	}

	n.natGen = nil
	n.arrange = true
	n.paintRevision++
	n.watchView()

	if cache, ok := n.widget.(interface{ InvalidateContent() }); ok {
		cache.InvalidateContent()

		if ctx != nil && ctx.closed || n.Ctx() != ctx {
			return false
		}
	}

	for _, child := range n.ChildBases() {
		if !child.redrawTree(ctx) {
			return false
		}
	}

	return true
}

func (n *Base) freeTree(ctx *Context, hooks *a11y.Hooks) {
	n.freed = true

	if hooks != nil {
		hooks.NodeFree(n)
	} else {
		n.Accessibility.Release()
	}

	if n.parent != nil && !n.fixed {
		if _, ok := n.parent.list.detach(n, nil, nil); !ok {
			return
		}
	} else if ctx != nil {
		ctx.forget(n)
	}

	if ctx != nil {
		dirty := false

		if ctx.Root == n {
			ctx.Root = nil
			dirty = true
		}

		if ctx.Header() == n {
			ctx.viewport.header = nil
			dirty = true
		}

		ctx.dropLift(n) // a root freed without a detach still drops its float

		if dirty {
			ctx.LayoutDirty = true // its band no longer exists
			ctx.Request()
		}

		n.ctxRoot = nil
		ctx.stopTreeMotions(n)
	}

	if n.detached != nil {
		n.detached.Reset()

		n.detached = nil
	}

	n.freeChildren(hooks)

	n.frame = nil
	if c, ok := n.widget.(Finalizer); ok {
		c.Destroy()
	}
}

func (n *Base) freeChildren(hooks *a11y.Hooks) {
	for i := range n.ChildCount() {
		c := n.ChildBase(i)
		if !c.fixed {
			c.parent = nil
			c.relative = false

			if c.Retained {
				c.detachA11yLinks(c)

				continue
			}
		}

		c.freeTree(nil, hooks)
	}

	if n.list != nil {
		n.list.nodes = nil
		n.list.revision++
	}
}

func (n *Base) embeddedBase() *Base {
	return n
}

func (n *Base) detachA11yLinks(root *Base) {
	n.Accessibility.Detach(root)

	for _, child := range n.ChildBases() {
		child.detachA11yLinks(root)
	}
}

func (n *Base) setInteractive(off *bool, on, layout bool) {
	n.Stale()

	if *off == !on {
		return
	}

	*off = !on

	if layout {
		n.Relayout()
	}

	if !on {
		if w, ok := n.widget.(interface{ CancelInteraction() }); ok {
			w.CancelInteraction()
		}

		if ctx := n.Ctx(); ctx != nil {
			ctx.forget(n)
		}
	}

	n.Invalidate()
}

func (n *Base) clipExcludes(x, y int) bool {
	g := n.Geom

	return g != nil && g.HasClip && !image.Pt(x, y).In(g.Clip)
}

// nodeKey uses value shortcuts only when the widget has no key handler.
func (n *Base) nodeKey(e *input.Event) bool {
	return NodeKey(n, e)
}
