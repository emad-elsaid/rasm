// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"iter"
	"slices"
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
	A11yID     uint64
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

	n.A11yID = NewA11yID()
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

// MeasureReset invalidates all measurements and requests a full layout and redraw.
func (ctx *Context) MeasureReset() {
	ctx.measureEpoch = new(LayoutEpoch)
	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()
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

func (v *TextInput) followEdit() {
	editor := nodeEditing(v.owner)
	if editor == nil {
		return
	}

	old := editor.Edit
	if old == nil || old.Text == v.Text {
		return
	}

	fresh := NewTextEdit(v.Text, false)

	fresh.Mask = old.Mask
	fresh.Caret = min(old.Caret, fresh.Len)
	fresh.Anchor = -1
	editor.Edit = fresh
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
