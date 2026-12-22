// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"iter"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/anim"
)

// Version is the library version in major.minor form.
const Version = "0.1"

// VersionParts returns the major, minor and patch numbers.
func VersionParts() (major, minor, patch int) {
	return 0, 1, 0
}

// VersionInt encodes the version as major*10000 + minor*100 + patch.
func VersionInt() int {
	major, minor, patch := VersionParts()

	return major*10000 + minor*100 + patch
}

// VersionAtLeast reports whether the library meets the requested minimum version.
func VersionAtLeast(major, minor, patch int) bool {
	return VersionInt() >= major*10000+minor*100+patch
}

// Event kinds delivered to Base.On and Context.On.
const (
	EvChange   = 1 + iota // the node's value changed
	EvClick               // button pressed
	EvCall                // menu item / hotkey: call Ref
	EvRename              // a = row/item index, text in the active edit
	EvActivate            // grid view double-click / Return: a = index
	EvToggle              // tree toggle column: a = column, b = new value
	EvBrowse              // path field browse button
	// raw events for nodes with "events"
	EvPress
	EvRelease
	EvDouble
	EvMotion
	EvEnter
	EvLeave
	EvKey        // Ref = "text\tkeysym", A = mods
	EvWheel      // A = delta
	EvSubmit     // text field confirmed (Return)
	EvView       // scrolled view changed
	EvScroll     // scrollbar request: A = 0 moveto (B = fraction), 1 units, 2 pages
	EvConfigure  // geometry changed: A = width, B = height
	EvKeyRelease // Ref = "\tkeysym", A = mods
	EvArea
	EvMove
	EvResize
	EvA11yTree
	EvA11yAction
	EvGesture // A = the amount
	EvContextClick
	eventKindCount
)

// Modifier / button state bits for input calls.
const (
	Shift     = 1
	Ctrl      = 2
	Alt       = 4
	Button1   = 8
	Button2   = 16
	Button3   = 32
	FromTouch = 64
)

// Mouse cursors requested through Host.SetCursor.
const (
	CursorDefault = iota
	CursorEW
	CursorNS
	CursorText
	CursorCrosshair
	CursorHand
	CursorMove
	CursorNone
	CursorNESW
	CursorNWSE
	CursorNotAllowed
	CursorWait
	CursorProgress
)

// Rect uses screen coordinates with y increasing downward and exclusive maximum edges.
type Rect struct {
	Xmin, Ymin, Xmax, Ymax int
}

// R returns the rectangle from (x, y) up to but excluding (x+w, y+h).
func R(x, y, w, h int) Rect {
	return Rect{x, y, x + w, y + h}
}

// W returns the width in pixels.
func (r Rect) W() int {
	return r.Xmax - r.Xmin
}

// H returns the height in pixels.
func (r Rect) H() int {
	return r.Ymax - r.Ymin
}

// Inside reports whether the point lies within the rectangle, excluding the maximum edges.
func (r Rect) Inside(x, y int) bool {
	return x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax
}

// Sanitize swaps reversed endpoints independently on each axis.
func (r *Rect) Sanitize() {
	if r.Xmin > r.Xmax {
		r.Xmin, r.Xmax = r.Xmax, r.Xmin
	}

	if r.Ymin > r.Ymax {
		r.Ymin, r.Ymax = r.Ymax, r.Ymin
	}
}

// IsValid reports whether both axes are ordered, allowing zero width or height.
func (r Rect) IsValid() bool {
	return r.Xmin <= r.Xmax && r.Ymin <= r.Ymax
}

// IsEmpty reports whether either dimension is zero or negative.
func (r Rect) IsEmpty() bool {
	return r.Xmax <= r.Xmin || r.Ymax <= r.Ymin
}

// Isect returns the intersection, counting a shared edge or corner as a hit.
func (r Rect) Isect(other Rect) (Rect, bool) {
	out := Rect{
		Xmin: max(r.Xmin, other.Xmin), Ymin: max(r.Ymin, other.Ymin),
		Xmax: min(r.Xmax, other.Xmax), Ymax: min(r.Ymax, other.Ymax),
	}
	if out.Xmax < out.Xmin || out.Ymax < out.Ymin {
		return Rect{}, false
	}

	return out, true
}

// IsectPt includes points on all four edges.
func (r Rect) IsectPt(x, y int) bool {
	return x >= r.Xmin && x <= r.Xmax && y >= r.Ymin && y <= r.Ymax
}

// Union grows r to include other.
func (r *Rect) Union(other Rect) {
	r.Xmin = min(r.Xmin, other.Xmin)
	r.Ymin = min(r.Ymin, other.Ymin)
	r.Xmax = max(r.Xmax, other.Xmax)
	r.Ymax = max(r.Ymax, other.Ymax)
}

// SizeX returns the horizontal extent, equivalent to W.
func (r Rect) SizeX() int {
	return r.W()
}

// SizeY returns the vertical extent, equivalent to H.
func (r Rect) SizeY() int {
	return r.H()
}

// Translate shifts both corners by the given offsets.
func (r *Rect) Translate(x, y int) {
	r.Xmin += x
	r.Ymin += y
	r.Xmax += x
	r.Ymax += y
}

// CentX returns the horizontal midpoint truncated toward zero.
func (r Rect) CentX() int {
	return (r.Xmin + r.Xmax) / 2
}

// CentY returns the vertical midpoint truncated toward zero.
func (r Rect) CentY() int {
	return (r.Ymin + r.Ymax) / 2
}

// Resize sets width x and height y around the current integer center.
func (r *Rect) Resize(x, y int) {
	r.Xmin = r.CentX() - x/2
	r.Ymin = r.CentY() - y/2
	r.Xmax = r.Xmin + x
	r.Ymax = r.Ymin + y
}

// Corner flags use screen coordinates, with top at the smaller y value.
const (
	CnrTL  = 1
	CnrTR  = 2
	CnrBR  = 4
	CnrBL  = 8
	CnrAll = 15
)

// Base holds shared widget state. Do not copy it after initialization.
type Base struct {
	Widget Widget // owning instance, set by InitBase
	Meta   Metadata
	Parent *Base
	Kids   []*Base

	CtxRoot  *Context // set on a context's root
	handler  *handler
	frame    *frameState
	detached *anim.Player
	visuals  *paintTracks

	X, Y, W, H                  int
	Shown                       Rect // where the last layout put it (empty: not shown)
	Reach                       int  // how far past its rect it and its kids draw
	NatW, NatH                  int
	NatGen                      *LayoutEpoch
	natScale                    float32
	layoutScale                 float32
	layoutHidden                bool
	Weight                      float32
	Fill                        int
	Corners                     int
	Radius                      float32 // HTML look, CSS px; used when HasRadius
	HasRadius                   bool
	Retained                    bool // the host owns the widget after its parent is freed
	visible, enabled            bool
	events, arrange, configured bool

	Desc           string
	HeightUnits    float32
	CursorOverride int
	FontScale      float32
	viewSeen       *[4]float32

	Geom *Geom // geometry manager info

	// accessibility (a11y)
	a11yToken  *byte
	A11ySub    *A11ySub
	A11yHolder *Base

	// handler receives this node's events (typed). Nil: nobody.
	On func(Event)
}

// Visible reports whether both the widget and its parent layout allow it to appear.
func (n *Base) Visible() bool {
	return n.visible && !n.layoutHidden
}

// SetLayoutVisible updates visibility during arrangement without scheduling a second layout.
func (n *Base) SetLayoutVisible(on bool) {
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

		ctx.contextInput.forget(n)
		ctx.contextPopup.forget(ctx, n)
	}
}

// Enabled reports whether the widget is enabled for interaction.
func (n *Base) Enabled() bool {
	return n.enabled
}

// Lineage yields the node and its parents up to the root.
func (n *Base) Lineage() iter.Seq[*Base] {
	return func(yield func(*Base) bool) {
		for p := n; p != nil; p = p.Parent {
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
	ClsUnclamped   = 1 << 6 // color components may leave 0..1
)

// BaseWidget exposes the tree node shared by widgets that embed Base.
func (b *Base) BaseWidget() *Base {
	return b
}

// InitBase initializes the widget and each supplied pointer to an embedded component.
func InitBase(w Widget, parts ...Component) *Base {
	n := BaseOf(w)
	if n == nil || n.Widget != nil {
		return n
	}

	n.Widget = w
	if _, ok := w.(Framer); ok {
		n.frame = &frameState{}
	}

	if info, ok := w.(WidgetInfoProvider); ok {
		n.Meta = info.WidgetInfo()
	}

	n.visible, n.enabled, n.arrange = true, true, true

	n.Weight = cmp.Or(n.Weight, 1)
	n.Corners = cmp.Or(n.Corners, CnrAll)

	for _, part := range parts {
		part.attachTo(n)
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
	if n == nil || n.Widget == nil {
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
	for ; n != nil; n = n.Parent {
		if n.CtxRoot != nil {
			return n.CtxRoot
		}
	}

	return nil
}

// Add appends a child, moving it from its previous parent if necessary.
func (parent *Base) Add(child Widget) bool {
	return parent.AddAt(child, -1)
}

// AddAt reparents a child at index, with -1 placing it last.
func (parent *Base) AddAt(w Widget, index int) bool {
	if parent == nil || parent.Widget == nil {
		return false
	}

	child := constructedBase(w)
	if child == nil || child == parent || child.CtxRoot != nil {
		return false
	}

	if parent.Parent.IsWithin(child) {
		return false // under itself: the tree would be a cycle
	}

	if c, ok := parent.Widget.(ChildAcceptor); ok && child.Parent != parent && !c.Accept(child) {
		return false
	}

	if child.Parent == parent {
		// a reorder inside one parent never detaches
		parent.Move(child, index)

		return true
	}

	if child.Parent != nil {
		// keep alive across the move
		nodeDetach(child, parent.Ctx())

		if child.Parent != nil || child.CtxRoot != nil || parent.IsWithin(child) {
			return false
		}
	}

	if index < 0 || index > len(parent.Kids) {
		index = len(parent.Kids)
	}

	parent.Kids = append(parent.Kids, nil)
	copy(parent.Kids[index+1:], parent.Kids[index:])

	parent.Kids[index] = child
	child.Parent = parent

	if ctx := parent.Ctx(); ctx != nil {
		ctx.mountTree(child)
	}

	Relayout(parent)

	return true
}

// Remove detaches w if it is a direct child.
func (parent *Base) Remove(w Widget) {
	if parent == nil || w == nil {
		return
	}

	child := BaseOf(w)
	if child == nil || child.Parent != parent {
		return
	}

	// A change handler called by the detach hook may free the child.
	nodeDetach(child, nil)
}

// Move reorders a child within its parent without interrupting focus or text editing.
func (parent *Base) Move(w Widget, index int) bool {
	if w == nil {
		return false
	}

	child := BaseOf(w)
	if parent == nil || child == nil || child.Parent != parent {
		return false
	}

	from := 0
	for from < len(parent.Kids) && parent.Kids[from] != child {
		from++
	}

	if from == len(parent.Kids) {
		return false
	}

	if index < 0 || index >= len(parent.Kids) {
		index = len(parent.Kids) - 1
	}

	if from == index {
		return true
	}

	// shift the ones between, in place
	if from < index {
		copy(parent.Kids[from:index], parent.Kids[from+1:index+1])
	} else {
		copy(parent.Kids[index+1:from+1], parent.Kids[index:from])
	}

	parent.Kids[index] = child
	// the order is the stacking: overlap pixels change without a rect move
	invalidateReach(child)
	Relayout(parent)

	return true
}

// ChildCount returns the number of direct children.
func (n *Base) ChildCount() int {
	return len(n.Kids)
}

// Children visits the concrete children in tree order.
func (n *Base) Children() iter.Seq[Widget] {
	return func(yield func(Widget) bool) {
		for _, child := range n.Kids {
			if !yield(child.Widget) {
				return
			}
		}
	}
}

// ParentWidget returns the owning parent, or nil at the root.
func (n *Base) ParentWidget() Widget {
	if n.Parent == nil {
		return nil
	}

	return n.Parent.Widget
}

// Child returns the widget at index i, or nil outside the child list.
func (n *Base) Child(i int) Widget {
	if i >= 0 && i < len(n.Kids) {
		return n.Kids[i].Widget
	}

	return nil
}

// Run the detach hook while still attached, then clear interaction state and redraw the old bounds.
func nodeDetach(child *Base, next *Context) {
	p := child.Parent
	if p == nil {
		return
	}

	if c, ok := p.Widget.(ChildDetacher); ok {
		c.Detach(child)
	}

	if child.Parent != p {
		return
	}

	ctx := child.Ctx()
	if ctx != nil {
		ctx.dropLift(child) // the dragging panel itself left
		ctx.forget(child)
		ctx.damageForget(child, nodeInPopup(p)) // what it showed goes
		Relayout(p)
	}

	if child.Parent != p {
		return
	}

	if i := slices.Index(p.Kids, child); i >= 0 {
		p.Kids = slices.Delete(p.Kids, i, i+1)
	}

	child.Parent = nil
	child.layoutHidden = false

	if ctx != next || next == nil {
		child.detachA11yLinks(child)
	}

	if ctx != nil && ctx != next {
		ctx.stopTreeMotions(child)
	}

	if c, ok := p.Widget.(DetachObserver); ok {
		c.Detached(child)
	}
}

// Invalidate requests a redraw of the widget's bounds and overhang.
func (n *Base) Invalidate() {
	Invalidate(n)
}

// Relayout invalidates measurements and requests a layout pass.
func (n *Base) Relayout() {
	Relayout(n)
}

// Stale invalidates cached measurements for the widget and its ancestors.
func (n *Base) Stale() {
	for ; n != nil; n = n.Parent {
		n.NatGen = nil
		n.arrange = true
	}
}

// Free detaches the widget, stops its motions and recursively frees unretained children.
func (n *Base) Free() {
	if n == nil {
		return
	}

	var hooks *A11yHooks

	ctx := n.Ctx()
	if ctx != nil {
		hooks = ctx.a11yHooks.Load()
	}

	n.freeTree(ctx, hooks)
}

// IsWithin reports whether the widget is subtree or one of its descendants.
func (n *Base) IsWithin(subtree *Base) bool {
	for ; n != nil; n = n.Parent {
		if n == subtree {
			return true
		}
	}

	return false
}

// A11yID identifies an item by index or the widget itself for -1, even across context moves.
func (n *Base) A11yID(item int) A11yID {
	if n.a11yToken == nil {
		n.a11yToken = new(byte)
	}

	return A11yID{token: n.a11yToken, item: item}
}

// ReleaseA11ySubtree unlinks the widgets held by this node.
func (n *Base) ReleaseA11ySubtree() {
	if n.A11ySub == nil {
		return
	}

	for i := range n.A11ySub.Nodes {
		if w := n.A11ySub.Nodes[i].Widget; w != nil && w.A11yHolder == n {
			w.A11yHolder = nil
		}
	}

	n.A11ySub = nil
}

// ReleaseA11y removes both directions of a widget's accessibility links.
func (n *Base) ReleaseA11y() {
	n.ReleaseA11ySubtree()

	if holder := n.A11yHolder; holder != nil && holder.A11ySub != nil {
		nodes := holder.A11ySub.Nodes
		for i := range nodes {
			if nodes[i].Widget == n {
				nodes[i].Widget = nil
			}
		}
	}

	n.A11yHolder = nil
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

// AnimationPlayer returns the owning context's player or a private clock until mounted.
func (n *Base) AnimationPlayer() *anim.Player {
	if ctx := n.Ctx(); ctx != nil && ctx.Playback != nil {
		return ctx.Playback
	}

	if n.detached == nil {
		n.detached = anim.NewPlayer()
	}

	return n.detached
}

// AnimationTarget returns the shared widget motion target, or nil in noanim builds.
func (n *Base) AnimationTarget() anim.Target {
	if !anim.Available() {
		return nil
	}

	if owner, ok := n.owner().(anim.Target); ok {
		return owner
	}

	return n
}

// AnimationValue returns RGBA or a scalar in the first component, its unit and read status.
func (n *Base) AnimationValue(prop int) ([4]float32, int, bool) {
	return animationValue(n, prop)
}

// SetAnimationValue treats four components as RGBA and any other nonempty input as a scalar.
func (n *Base) SetAnimationValue(prop int, value []float32, unit int) {
	setAnimationValue(n, prop, value, unit)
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
	return IsHovered(n.Widget)
}

// Pressed reports whether the widget is both grabbed and hovered.
func (n *Base) Pressed() bool {
	return IsPressed(n.Widget)
}

// SetGeometry replaces frame layout settings, preserving any screen region on the child.
func (n *Base) SetGeometry(g Geom) {
	g.Rowspan = max(1, g.Rowspan)
	g.Columnspan = max(1, g.Columnspan)

	if n.Geom != nil {
		if g.Region == nil {
			g.Region = n.Geom.Region
		}

		if *n.Geom == g {
			return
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

	now := ctx.Now()
	at := now + min(delay, math.MaxInt64-now)

	if c.wakeAt == 0 || at < c.wakeAt {
		c.wakeAt = at
	}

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

	if MotionOf(n) != nil {
		anim.KillTarget(n, -1)
	}

	n.On, src.On = src.On, nil
	n.handler, src.handler = src.handler, nil

	if m := MotionOf(n); m != nil {
		anim.KillTarget(src, -1)
		mountMotion(n, m)
	}
}

// SetDescription supplies the text shown in the widget's tooltip.
func (n *Base) SetDescription(s string) {
	n.Stale()

	n.Desc = s
}

// SetWeight sets the relative share of available layout space.
func (n *Base) SetWeight(w float32) {
	n.Stale()

	n.Weight = w
	Relayout(n)
}

// SetFill controls whether the widget fills its allotted space.
func (n *Base) SetFill(on bool) {
	n.Stale()

	n.Fill = Btoi(on)
	Relayout(n)
}

// SetHeight sets the requested height in widget units.
func (n *Base) SetHeight(u float32) {
	n.Stale()

	n.HeightUnits = u
	Relayout(n)
}

// SetFontScale scales text relative to the default font size.
func (n *Base) SetFontScale(s float32) {
	n.Stale()

	n.FontScale = s
	Relayout(n)
	Invalidate(n)
}

// SetRadius overrides the corner radius; a negative value restores the default.
func (n *Base) SetRadius(r float32) {
	n.Stale()

	n.HasRadius = r >= 0
	n.Radius = r
	Invalidate(n)
}

// SetCursor overrides the hover cursor; a negative value restores the widget default.
func (n *Base) SetCursor(c int) {
	n.Stale()

	n.CursorOverride = max(c+1, 0)
	if ctx := n.Ctx(); ctx != nil && (ctx.Hover == n || ctx.Grab == n) {
		ctx.UpdateCursor()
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

// HeightValue returns the requested height in widget units, not the allocated pixel height.
func (n *Base) HeightValue() float64 {
	return float64(n.HeightUnits)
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
	n.X += dx
	n.Y += dy

	if g := n.Geom; g != nil && g.HasClip {
		g.Clip[0] += dx
		g.Clip[1] += dy
	}

	for _, c := range n.Kids {
		c.ShiftTree(dx, dy)
	}
}

func (n *Base) freeTree(ctx *Context, hooks *A11yHooks) {
	if hooks != nil {
		hooks.NodeFree(n)
	} else {
		n.ReleaseA11y()
	}

	if n.Parent != nil {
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

		n.CtxRoot = nil
		ctx.stopTreeMotions(n)
	}

	if n.detached != nil {
		n.detached.Reset()

		n.detached = nil
	}

	kids := append([]*Base(nil), n.Kids...)

	n.Kids = nil

	for _, c := range kids {
		c.Parent = nil // Clear the parent first to skip detach hooks.
		if c.Retained {
			c.detachA11yLinks(c)

			continue
		}

		c.freeTree(nil, hooks)
	}

	n.frame = nil
	if c, ok := n.Widget.(Finalizer); ok {
		c.Destroy()
	}
}

// ClampD limits v to [lo, hi], leaving a NaN value unchanged.
func ClampD(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}

func rgbaBytes(c [4]float32) [4]uint8 {
	var out [4]uint8

	for i, f := range c {
		if f < 0 {
			f = 0
		}

		if f > 1 {
			f = 1
		}

		out[i] = uint8(f*255 + 0.5)
	}

	return out
}

// TextEdit holds text, selection, composition and undo state for an active edit.
type TextEdit struct {
	Text   string
	Len    int
	Caret  int
	Anchor int
	Mask   rune
	Scroll float32
	Undo   *TextUndo

	Ime ImeComp // the composition at the caret

	blinkT0              time.Duration
	blinkCaret, blinkLen int
}

// NewTextEdit seeds undo history with text and optionally selects it all.
func NewTextEdit(text string, selectAll bool) *TextEdit {
	te := &TextEdit{Text: text, Len: len(text), Anchor: -1}
	if selectAll {
		te.Caret = len(text)
		te.Anchor = 0
	} else {
		te.Caret = len(text)
	}

	te.Undo = NewTextUndo()
	te.Undo.Push(te.Text, te.Caret)

	return te
}

// Geom stores a child's pack, grid or place layout settings.
type Geom struct {
	Region                     *Region
	Manager                    int
	Side, Fill, Expand, Anchor int
	Padx, Pady                 [2]int
	Ipadx, Ipady               int
	Row, Column                int
	Rowspan, Columnspan        int
	Sticky                     int
	X, Y                       float32
	Relx, Rely                 float32
	Width, Height              float32
	Relwidth, Relheight        float32
	HasWidth, HasHeight        bool
	Reqw, Reqh                 int
	HasClip                    bool
	Clip                       [4]int
}

func (n *Base) embeddedBase() *Base {
	return n
}

func (n *Base) owner() Widget {
	if n == nil {
		return nil
	}

	return n.Widget
}

func (n *Base) detachA11yLinks(root *Base) {
	if holder := n.A11yHolder; holder != nil && !holder.IsWithin(root) {
		holder.unlinkCrossingWidgets(root)
	}

	n.unlinkCrossingWidgets(root)

	for _, child := range n.Kids {
		child.detachA11yLinks(root)
	}
}

func (n *Base) unlinkCrossingWidgets(root *Base) {
	if n.A11ySub == nil {
		return
	}

	holderInside := n.IsWithin(root)
	for i := range n.A11ySub.Nodes {
		entry := &n.A11ySub.Nodes[i]
		if entry.Widget == nil || entry.Widget.IsWithin(root) == holderInside {
			continue
		}

		entry.Widget.A11yHolder = nil
		// Keep parent indices stable without turning the widget into a host action.
		*entry = A11yNode{ID: entry.ID, Parent: entry.Parent}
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
		if w, ok := n.Widget.(interface{ CancelInteraction() }); ok {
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

	return g != nil && g.HasClip &&
		(x < g.Clip[0] || y < g.Clip[1] || x >= g.Clip[0]+g.Clip[2] || y >= g.Clip[1]+g.Clip[3])
}

// nodeKey uses value shortcuts only when the widget has no key handler.
func (n *Base) nodeKey(e *InputEvent) bool {
	return NodeKey(n, e)
}

// DeleteSelection removes the selected text and reports whether there was a selection.
func (te *TextEdit) DeleteSelection() bool {
	a, b, ok := te.selection()
	if !ok {
		return false
	}

	te.deleteRange(a, b)

	return true
}

// TeCaretVisible reports the blink state, restarting the cycle after movement or a length change.
func (te *TextEdit) TeCaretVisible() bool {
	now := Now()
	if te.blinkT0 <= 0 || te.Caret != te.blinkCaret || te.Len != te.blinkLen {
		te.blinkT0 = now
		te.blinkCaret = te.Caret
		te.blinkLen = te.Len
	}

	return int((now-te.blinkT0)/caretBlink)&1 == 0
}

// TeNextToggle returns the deadline of the next caret blink.
func (te *TextEdit) TeNextToggle() time.Duration {
	now := Now()
	base := te.blinkT0 // Zero before the first blink.

	return base + (now - base).Truncate(caretBlink) + caretBlink
}

func (te *TextEdit) selection() (a, b int, ok bool) {
	if te.Anchor < 0 || te.Anchor == te.Caret {
		return 0, 0, false
	}

	a, b = te.Anchor, te.Caret
	if a > b {
		a, b = b, a
	}

	return a, b, true
}

func (te *TextEdit) deleteRange(a, b int) {
	te.Text = te.Text[:a] + te.Text[b:]
	te.Len = len(te.Text)
	te.Caret = a
	te.Anchor = -1
}

func (te *TextEdit) insert(s string) {
	te.DeleteSelection()

	// no line breaks in single-line fields
	s = strings.NewReplacer("\n", " ", "\r", " ").Replace(s)
	te.Text = te.Text[:te.Caret] + s + te.Text[te.Caret:]
	te.Len = len(te.Text)

	te.Caret += len(s)

	te.Anchor = -1
}

func (te *TextEdit) moveTo(to int, extend bool) {
	if extend {
		if te.Anchor < 0 {
			te.Anchor = te.Caret
		}
	} else {
		te.Anchor = -1
	}

	te.Caret = ClampI(to, 0, te.Len)
}

func (te *TextEdit) selectionShortcut(ctx *Context, ks string) bool {
	switch {
	case KeysymIs(ks, "a"):
		te.Anchor, te.Caret = 0, te.Len
	case KeysymIs(ks, "c"), KeysymIs(ks, "x"):
		a, b, selected := te.selection()
		if !selected {
			return true
		}

		if ctx != nil {
			ctx.ClipboardSet(te.Text[a:b])
		}

		if KeysymIs(ks, "x") {
			te.DeleteSelection()
		}
	case KeysymIs(ks, "v"):
		if ctx != nil {
			te.insert(ctx.ClipboardGet()) // Even an empty paste replaces the selection.
		}
	default:
		return false
	}

	return true
}

func (te *TextEdit) maskString() string {
	if te.Mask == 0 {
		return ""
	}

	return string(te.Mask)
}
