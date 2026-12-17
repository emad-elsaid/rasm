// Widget tree and common properties from kit/intern/kit_core.c.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"cmp"
	"iter"
	"reflect"
	"slices"
	"sync/atomic"

	"github.com/emad-elsaid/bui-go/kit/anim"
)

// Version reports the library version (BUI_KIT_VERSION), matching the
// upstream API version this port targets.
const Version = "0.6.0"

// VersionParts decomposes the version (BK_version is VersionInt).
func VersionParts() (major, minor, patch int) {
	return 0, 6, 0
}

// VersionInt is BUI_KIT_VERSION: major*10000+minor*100+patch.
func VersionInt() int {
	return 600
}

// VersionAtLeast is BUI_KIT_VERSION_AT_LEAST.
func VersionAtLeast(major, minor, patch int) bool {
	return VersionInt() >= major*10000+minor*100+patch
}

// Event kinds delivered to Base.On and Context.On (BK_EV_*).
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
)

// Modifier / button state bits for input calls (BK_*).
const (
	Shift     = 1
	Ctrl      = 2
	Alt       = 4
	Button1   = 8
	Button2   = 16
	Button3   = 32
	FromTouch = 64
)

// Mouse cursors requested through Host.SetCursor (BK_CURSOR_*).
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

// Rect is BKRect: screen space, y down, max exclusive.
type Rect struct {
	Xmin, Ymin, Xmax, Ymax int
}

// R returns the rect {x, y, x+w, y+h} (bk_rect).
func R(x, y, w, h int) Rect {
	return Rect{x, y, x + w, y + h}
}

// W is the rect's width (bk_rw).
func (r Rect) W() int {
	return r.Xmax - r.Xmin
}

// H is the rect's height (bk_rh).
func (r Rect) H() int {
	return r.Ymax - r.Ymin
}

// Inside is BLI_rcti_isect_pt over the max-exclusive rect.
func (r Rect) Inside(x, y int) bool {
	return x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax
}

// Corner flags (Blender's CNR_*; "top" = screen top).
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

	CtxRoot *Context // set on a context's root
	handler *handler

	X, Y, W, H                  int
	Shown                       Rect // where the last layout put it (empty: not shown)
	Reach                       int  // how far past its rect it and its kids draw
	NatW, NatH                  int
	NatGen                      int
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

	// accessibility (kit/a11y)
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

// Enabled is NODE_ENABLED.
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

// Widget flags (CLS_*).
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
	v := reflect.ValueOf(w)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return nil
	}

	return w.BaseWidget()
}

func constructedBase(w Widget) *Base {
	n := BaseOf(w)
	if n == nil || n.Widget == nil {
		return nil
	}

	return n
}

// Type is BK_node_type.
func (n *Base) Type() string {
	return n.Meta.Name
}

// The natural-size epoch (g_epoch): a node's cached size is valid while
// NatGen equals it; 0 is stale.
var gEpoch atomic.Int32

// The first epoch is 1 so a zero NatGen always means stale.
func init() {
	gEpoch.Store(1)
}

// MeasureReset is bk_measure_reset: every node measures again.
func MeasureReset() {
	gEpoch.Add(1)
}

// Ctx is bk_ctx: the context a node lives in.
func (n *Base) Ctx() *Context {
	for ; n != nil; n = n.Parent {
		if n.CtxRoot != nil {
			return n.CtxRoot
		}
	}

	return nil
}

// Add appends a child (bk_node_add).
func (parent *Base) Add(child Widget) bool {
	return parent.AddAt(child, -1)
}

// AddAt is BK_node_add: child joins at index (-1: the end), moving
// from its current parent when it has one.
func (parent *Base) AddAt(w Widget, index int) bool {
	if parent == nil || parent.Widget == nil {
		return false
	}
	child := constructedBase(w)
	if child == nil || child == parent {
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
		child.Parent.Remove(child)
	}
	if index < 0 || index > len(parent.Kids) {
		index = len(parent.Kids)
	}
	parent.Kids = append(parent.Kids, nil)
	copy(parent.Kids[index+1:], parent.Kids[index:])
	parent.Kids[index] = child
	child.Parent = parent
	Relayout(parent)

	return true
}

// Remove is BK_node_remove.
func (parent *Base) Remove(w Widget) {
	if parent == nil || w == nil {
		return
	}
	child := BaseOf(w)
	if child == nil || child.Parent != parent {
		return
	}
	// the detached hook may tell the host (BK_EV_CHANGE), whose handler
	// may free the child
	nodeDetach(child)
}

// Move is BK_node_move: reorder inside one parent; the child never
// leaves, so it keeps focus, a text edit and its context.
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

// ChildCount is BK_node_child_count.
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

// nodeDetach takes a child out of its parent (kit_core.c's node_detach):
// the detach hook runs while it is still a child, the context forgets
// it, what it showed goes, and the parent relayouts.
func nodeDetach(child *Base) {
	p := child.Parent
	if p == nil {
		return
	}
	if c, ok := p.Widget.(ChildDetacher); ok {
		c.Detach(child)
	}
	if ctx := child.Ctx(); ctx != nil {
		ctx.dropLift(child) // the dragging panel itself left
		ctx.forget(child)
		ctx.damageForget(child, nodeInPopup(p)) // what it showed goes
		Relayout(p)
	}
	if i := slices.Index(p.Kids, child); i >= 0 {
		p.Kids = slices.Delete(p.Kids, i, i+1)
	}
	child.Parent = nil
	child.layoutHidden = false
	if c, ok := p.Widget.(DetachObserver); ok {
		c.Detached(child)
	}
}

// Invalidate is BK_node_invalidate: redraw what the node shows.
func (n *Base) Invalidate() {
	Invalidate(n)
}

// Relayout is BK_node_relayout: measure it again.
func (n *Base) Relayout() {
	Relayout(n)
}

// Stale is bk_stale: the node and its ancestors measure again.
func (n *Base) Stale() {
	for ; n != nil; n = n.Parent {
		n.NatGen = 0
		n.arrange = true
	}
}

// Free is BK_node_free's observable contract: detach, release refs.
// Go's GC owns the memory; the tree surgery matters because hosts and
// hooks still hold nodes until this returns.
func (n *Base) Free() {
	if n == nil {
		return
	}
	ctx := n.Ctx()
	anim.KillTarget(n, -1) // its motions go with it (bk_anim_kill_target)
	if hooks := a11yHooks.Load(); hooks != nil && hooks.NodeFree != nil {
		hooks.NodeFree(n)
	}
	if n.Parent != nil {
		nodeDetach(n)
	} else if ctx != nil {
		ctx.forget(n) // parentless: nodeDetach's forget would be skipped
	}
	if ctx != nil {
		dirty := false
		if ctx.Root == n {
			ctx.Root = nil
			dirty = true
		}
		if ctx.Header == n {
			ctx.Header = nil
			dirty = true
		}
		ctx.dropLift(n) // a root freed without a detach still drops its float
		if dirty {
			ctx.LayoutDirty = true // its band no longer exists
			ctx.Request()
		}
		n.CtxRoot = nil
	}
	kids := append([]*Base(nil), n.Kids...)
	n.Kids = nil

	for _, c := range kids {
		c.Parent = nil // C clears the parent before freeing: no detach hooks
		if !c.Retained {
			c.Free() // BK_node_free's ref-less children are freed recursively
			continue
		}
	}
	if c, ok := n.Widget.(Finalizer); ok {
		c.Destroy()
	}
}

// IsWithin is bk_is_within: n is subtree or inside it.
func (n *Base) IsWithin(subtree *Base) bool {
	for ; n != nil; n = n.Parent {
		if n == subtree {
			return true
		}
	}

	return false
}

// ClampD is BK_CLAMP for float64: NaN keeps v.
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
	e, ok := v.owner.Widget.(interface{ editingState() *Editing })
	if !ok {
		return
	}
	editor := e.editingState()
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

// recordUndo is bk_undo_record: the undo stack arrives with the undo
// port. A nil default means no undo yet.
var recordUndo = func(n *Base, kind int) {}

// TextEdit, Geom, Region and Context are defined with their ports;
// placeholders keep the foundation compiling until then.

// TextEdit is the state of an active text edit (BKTextEdit, kit_edit.c).
type TextEdit struct {
	Text   string
	Len    int
	Caret  int
	Anchor int
	Mask   rune
	Scroll float32
	Undo   *TextUndo

	Ime ImeComp // the composition at the caret

	blinkT0              float64
	blinkCaret, blinkLen int
}

// NewTextEdit is bk_te_new.
func NewTextEdit(text string, selectAll bool) *TextEdit {
	te := &TextEdit{Text: text, Len: len(text), Anchor: -1}
	if selectAll {
		te.Caret = len(text)
		te.Anchor = 0
	} else {
		te.Caret = len(text)
	}
	// ui_textedit_begin: create the stack and push the initial string
	te.Undo = NewTextUndo()
	te.Undo.Push(te.Text, te.Caret)

	return te
}

// Geom is BKGeom: a child's geometry-manager info (pack, grid, place).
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

func (n *Base) owner() Widget {
	if n == nil {
		return nil
	}

	return n.Widget
}
