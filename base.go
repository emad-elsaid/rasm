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
	widget Widget // owning instance, set by InitBase
	Meta   Metadata
	parent *Base
	kids   []*Base

	ctxRoot   *Context // set on a context's root
	handler   *Handlers
	frame     *frameState
	detached  *anim.Player
	detaching *Base
	visuals   *paintTracks

	LayoutRect                  Rect            // exact bounds for child placement
	X, Y, W, H                  int             // snapped edges for painting and input
	shown                       image.Rectangle // where the last layout put it (empty: not shown)
	Reach                       int             // how far past its rect it and its kids draw
	natW, natH                  float32
	natGen                      *LayoutEpoch
	natScale                    float32
	layoutScale                 float32
	Corners                     int
	layoutHidden                bool
	Retained                    bool // the host owns the widget after its parent is freed
	visible, enabled            bool
	events, arrange, configured bool
	translatable                bool
	measurePending              bool

	CursorOverride int
	FontScale      float32
	HeightUnits    float32
	viewSeen       *[4]float32

	Geom *Geom // requested size and clip

	Accessibility a11y.Links

	// handler receives this node's events (typed). Nil: nobody.
	On func(Event)
}

// Visible reports whether both the widget and its parent layout allow it to appear.
func (n *Base) Visible() bool {
	return n.visible && !n.layoutHidden
}

// SetLayoutVisible updates visibility during arrangement without scheduling a second layout.
func (n *Base) SetLayoutVisible(on bool) {
	if n.visible && !on {
		if ctx := n.Ctx(); ctx != nil {
			ctx.forgetHover(n)
		}
	}

	n.visible = on
}

// EventsEnabled reports whether direct input and configuration events are requested.
func (n *Base) EventsEnabled() bool {
	return n.events
}

// ViewEventsEnabled reports whether this widget watches its visible range.
func (n *Base) ViewEventsEnabled() bool {
	return n.viewSeen != nil
}

// SetLayoutHidden lets a container suppress a child without changing its visibility setting.
func (n *Base) SetLayoutHidden(hidden bool) {
	if n.layoutHidden == hidden {
		return
	}

	n.layoutHidden = hidden
	if ctx := n.Ctx(); hidden && ctx != nil {
		if ctx.Focus != nil && ctx.Focus.IsWithin(n) {
			ctx.EndEdit(true)
		}

		ctx.forgetInput(n)
	}
}

// Enabled reports whether the widget is enabled for interaction.
func (n *Base) Enabled() bool {
	return n.enabled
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

// Widget flags.
const (
	ClsInteractive = 1 << 0
	ClsValue       = 1 << 1
	ClsPopup       = 1 << 2
	ClsButtons     = 1 << 3
	ClsDrags       = 1 << 4
	ClsCollapsible = 1 << 5 // hides its content while collapsed

)

// Init panics on an unbound base because only the concrete widget can identify its owner.
func (n *Base) Init() {
	if n.Widget() == nil {
		panic("rasm: use the widget's constructor or implement Init on the concrete widget")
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
	if i < 0 || i >= len(n.kids) {
		return nil
	}

	return n.kids[i]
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

func accessible(n *Base) a11y.Source {
	if n == nil {
		return nil
	}

	return n
}

// InitBase binds the concrete owner and attaches its components on the first call only.
func InitBase(w Widget, parts ...Component) *Base {
	n := BaseOf(w)
	if n == nil || n.widget != nil {
		return n
	}

	n.widget = w
	if _, ok := w.(Framer); ok {
		n.frame = &frameState{}
	}

	if info, ok := w.(WidgetInfoProvider); ok {
		n.Meta = info.WidgetInfo()
	}

	n.visible, n.enabled, n.arrange = true, true, true

	n.Corners = cmp.Or(n.Corners, CnrAll)

	for _, part := range parts {
		part.AttachTo(n)
	}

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

func constructedBase(w Widget) *Base {
	n := BaseOf(w)
	if n == nil || n.widget == nil {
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

// Add appends a child, moving it from its previous parent if necessary.
func (n *Base) Add(child Widget) bool {
	return n.AddAt(child, -1)
}

// AddAt reparents a child at index, with -1 placing it last.
func (n *Base) AddAt(w Widget, index int) bool {
	if n == nil || n.widget == nil {
		return false
	}

	child := constructedBase(w)
	if child == nil || child == n || child.ctxRoot != nil {
		return false
	}

	if n.parent.IsWithin(child) {
		return false // under itself: the tree would be a cycle
	}

	if n.ownsChild(child) {
		return n.Move(child, index)
	}

	if child.anchored() {
		return false
	}

	if c, ok := n.widget.(ChildAcceptor); ok && !c.Accept(child) {
		return false
	}

	if child.parent != nil {
		// keep alive across the move
		nodeDetach(child, n.Ctx())

		if child.parent != nil || child.ctxRoot != nil || n.IsWithin(child) {
			return false
		}
	}

	if index < 0 || index > len(n.kids) {
		index = len(n.kids)
	}

	n.kids = append(n.kids, nil)
	copy(n.kids[index+1:], n.kids[index:])

	n.kids[index] = child
	child.parent = n

	if ctx := n.Ctx(); ctx != nil {
		ctx.mountTree(child)
	}

	n.Relayout()

	return true
}

// Remove detaches w if it is a direct child.
func (n *Base) Remove(w Widget) {
	if n == nil || w == nil {
		return
	}

	child := BaseOf(w)
	if child == nil || !n.ownsChild(child) || child.anchored() {
		return
	}

	// A change handler called by the detach hook may free the child.
	nodeDetach(child, nil)
}

// Move reorders a child without detaching it, dismissing any popup borrowing it first.
func (n *Base) Move(w Widget, index int) bool {
	child := BaseOf(w)
	if n == nil || child == nil || !n.ownsChild(child) {
		return false
	}

	if child.parent != n && returnBody(child.parent, child) != n {
		return false
	}

	from := n.ChildIndex(child)
	if from < 0 {
		return false
	}

	if index < 0 || index >= len(n.kids) {
		index = len(n.kids) - 1
	}

	if from == index {
		return true
	}

	// shift the ones between, in place
	if from < index {
		copy(n.kids[from:index], n.kids[from+1:index+1])
	} else {
		copy(n.kids[index+1:from+1], n.kids[index:from])
	}

	n.kids[index] = child
	// the order is the stacking: overlap pixels change without a rect move
	invalidateReach(child)
	n.Relayout()

	return true
}

// Widget returns the concrete instance bound by InitBase, or nil for a missing node.
func (n *Base) Widget() Widget {
	if n == nil {
		return nil
	}

	return n.widget
}

// Parent returns the parent node, including a popup or hover anchor.
func (n *Base) Parent() *Base {
	return n.parent
}

// ChildIndex returns the direct child's position or -1 if absent.
func (n *Base) ChildIndex(child *Base) int {
	return slices.Index(n.kids, child)
}

// ChildBase returns the child node at i, or nil outside the child list.
func (n *Base) ChildBase(i int) *Base {
	if i < 0 || i >= len(n.kids) {
		return nil
	}

	return n.kids[i]
}

// ChildBases visits child indices and nodes in tree order.
func (n *Base) ChildBases() iter.Seq2[int, *Base] {
	return slices.All(n.kids)
}

// ChildCount returns the number of direct children.
func (n *Base) ChildCount() int {
	return len(n.kids)
}

// Children visits the concrete children in tree order.
func (n *Base) Children() iter.Seq[Widget] {
	return func(yield func(Widget) bool) {
		for _, child := range n.kids {
			if !yield(child.widget) {
				return
			}
		}
	}
}

// ParentWidget returns the owning parent, or nil at the root.
func (n *Base) ParentWidget() Widget {
	return n.parent.Widget()
}

// Child returns the widget at index i, or nil outside the child list.
func (n *Base) Child(i int) Widget {
	return n.ChildBase(i).Widget()
}

// Detaching reports whether the current parent is removing the widget.
func (n *Base) Detaching() bool {
	return n.parent != nil && n.detaching == n.parent
}

// Run the detach hook while still attached, then clear interaction state and redraw the old bounds.
func nodeDetach(child *Base, next *Context) {
	p := child.parent
	if p == nil {
		return
	}

	if p.Has(CapBorrowedBody) {
		p = returnBody(p, child)
		if p == nil {
			return
		}
	}

	previous := child.detaching

	child.detaching = p

	defer func() { child.detaching = previous }()

	if c, ok := p.widget.(ChildDetacher); ok {
		c.Detach(child)
	}

	if child.parent != p {
		return
	}

	ctx := child.Ctx()
	if ctx != nil {
		ctx.dropLift(child) // the dragging panel itself left
		ctx.forget(child)
		ctx.damageForget(child, nodeInPopup(p)) // what it showed goes
		p.Relayout()
	}

	if child.parent != p {
		return
	}

	if i := p.ChildIndex(child); i >= 0 {
		p.kids = slices.Delete(p.kids, i, i+1)
	}

	child.parent = nil
	child.layoutHidden = false

	if ctx != next || next == nil {
		child.detachA11yLinks(child)
	}

	if ctx != nil && ctx != next {
		ctx.stopTreeMotions(child)
	}

	if c, ok := p.widget.(DetachObserver); ok {
		c.Detached(child)
	}
}

// Invalidate requests a redraw of the widget's bounds and overhang.
func (n *Base) Invalidate() {
	if n == nil {
		return
	}

	if ctx := n.Ctx(); ctx != nil {
		if ctx.dragging && ctx.Grab != nil && n.IsWithin(ctx.Grab) {
			n = ctx.Grab
			if ctx.overlay.Node == n {
				ctx.DirtyRect(ctx.overlay.Bounds)
			}
		}

		ctx.damageGrown(NodeRect(n), damageMargin(n, nodeInPopup(n)))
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

// Stale invalidates cached measurements for the widget and its ancestors.
func (n *Base) Stale() {
	for ; n != nil; n = n.parent {
		n.natGen = nil
		n.arrange = true
	}
}

// Free detaches the widget, stops its motions and recursively frees unretained children.
func (n *Base) Free() {
	if n == nil {
		return
	}

	if n.Has(CapBorrowedBody) && n.parent != nil && n.parent.ChildIndex(n.ChildBase(0)) >= 0 {
		dismissPanel(n)

		return
	}

	if p := n.parent; p.Has(CapBorrowedBody) && returnBody(p, n) == nil {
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

	c.wakeAt = earlierDeadline(c.wakeAt, ctx.Now().Add(delay))

	if ctx != nil {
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
}

// SetHeight sets the requested height in widget units.
func (n *Base) SetHeight(u float32) {
	n.Stale()

	n.HeightUnits = u
	n.Relayout()
}

// SetFontScale scales text relative to the default font size.
func (n *Base) SetFontScale(s float32) {
	n.Stale()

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
	n.setInteractive(&n.visible, on, true)
}

// SetEnabled controls whether the widget accepts interaction.
func (n *Base) SetEnabled(on bool) {
	n.setInteractive(&n.enabled, on, false)
}

// SetEvents enables direct input and configuration events on the node.
func (n *Base) SetEvents(on bool) {
	n.UpdateStyle(&n.events, on, false)
}

// SetViewEvents requests notifications when the visible range changes.
func (n *Base) SetViewEvents(on bool) {
	n.Stale()

	if on == n.ViewEventsEnabled() {
		return
	}

	if on {
		if ctx := n.Ctx(); ctx != nil {
			ctx.hasViewListeners = true
		}

		n.viewSeen = new([4]float32)
	} else {
		n.viewSeen = nil
	}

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

	for _, c := range n.kids {
		c.ShiftTree(dx, dy)
	}
}

// CachedSize reports the last measured size without triggering layout.
func (n *Base) CachedSize() (width, height float32) {
	return n.natW, n.natH
}

// ResetMeasurement forces the next Natural call to measure this node at its new width.
func (n *Base) ResetMeasurement() {
	n.natGen = nil
	n.measurePending = true
}

// Reflow requests one more measurement during layout when placement changes the natural size.
func (n *Base) Reflow() {
	n.Stale()

	if ctx := n.Ctx(); ctx != nil {
		ctx.reflow = true
	}
}

func (n *Base) anchored() bool {
	return n.parent != nil && n.parent.ChildIndex(n) < 0
}

func (n *Base) ownsChild(child *Base) bool {
	p := child.parent

	return p == n || p.Has(CapBorrowedBody) && p.parent == n && n.ChildIndex(child) >= 0
}

func (n *Base) freeTree(ctx *Context, hooks *a11y.Hooks) {
	if hooks != nil {
		hooks.NodeFree(n)
	} else {
		n.Accessibility.Release()
	}

	if n.parent != nil {
		nodeDetach(n, nil)
	} else if ctx != nil {
		ctx.forget(n) // parentless: nodeDetach's forget would be skipped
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

	kids := append([]*Base(nil), n.kids...)

	n.kids = nil

	for _, c := range kids {
		c.parent = nil // Clear the parent first to skip detach hooks.
		if c.Retained {
			c.detachA11yLinks(c)

			continue
		}

		c.freeTree(nil, hooks)
	}

	n.frame = nil
	if c, ok := n.widget.(Finalizer); ok {
		c.Destroy()
	}
}

func (n *Base) embeddedBase() *Base {
	return n
}

func (n *Base) detachA11yLinks(root *Base) {
	n.Accessibility.Detach(root)

	for _, child := range n.kids {
		child.detachA11yLinks(root)
	}
}

func (n *Base) setInteractive(field *bool, on, layout bool) {
	n.Stale()

	if *field == on {
		return
	}

	*field = on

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
