// Widget tree and common properties from kit/intern/kit_core.c.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"cmp"
	"iter"
	"math"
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

// Event kinds delivered to Node.On and Context.On (BK_EV_*).
const (
	EvChange   = 1 + iota // the node's value changed
	EvClick               // button pressed
	EvCall                // menu item / hotkey: call Ref
	EvRename              // a = row/item index, text via GetPropStr("edit")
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

// Node flags (NF_*).
const (
	NFVisible = 1 << iota
	NFEnabled
	NFAlign
	NFEmboss
	NFVertical
	NFIconOnly
	NFCollapsed
	NFInteger
	NFLive
	NFAlpha
	NFSquare
	NFDirectory
	NFLine
	NFBold
	NFVector
	NFHasMin
	NFHasMax
	NFEvents
	NFNopropagate
	NFHasBG
	NFSelected
	NFViewEvents
	NFNoScrollbar
	NFConfigured
	NFOpaque
	NFHTML
	NFActiveDefault
	NFDefaultSet
	NFBare
	NFSelect
	NFArrange
)

// NFPinned is above int32's sign bit in C; Go has no such problem.
const NFPinned = 1 << 31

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

// Strs is BKStrs: a string list value.
type Strs struct {
	V []string
}

// Node is the tree's view of an embedded Base.
type Node = Base

// Base holds shared widget state. Do not copy it after initialization.
type Base struct {
	Widget Widget // owning instance, set by InitBase
	Meta   Metadata
	Parent *Node
	Kids   []*Node

	CtxRoot *Context // set on a context's root
	Ref     any      // host object
	User    any      // caller data; kit never reads it
	Facade  any      // caller-owned by ui/core; kit never reads it

	X, Y, W, H   int
	Shown        Rect // where the last layout put it (empty: not shown)
	Reach        int  // how far past its rect it and its kids draw
	NatW, NatH   int
	NatGen       int
	natScale     float32
	layoutScale  float32
	layoutHidden bool
	Weight       float32
	Fill         int
	Corners      int
	Radius       float32 // HTML look, CSS px; used when HasRadius
	HasRadius    bool
	Flags        int

	// common data
	Text         string // label / title / string value
	Label        string // value component label
	Desc         string // tooltip
	Category     string // panels: the tab they show under
	Placeholder  string
	Suffix       string
	Icon         int
	IconOn       int
	Align        int
	ColorText    [4]uint8
	HasColorText bool

	// values
	Value, Defval, Vmin, Vmax, Step, Factor float64
	Precision                               int
	Color                                   [4]float32
	Items                                   Strs
	Shortcuts                               Strs
	Spacing, Padding, Columns, Rows         int
	HeightUnits                             float32
	Split                                   float32
	Hot, Scroll, Current                    int
	ScrollX                                 int
	CursorOverride                          int
	FontScale                               float32
	TextColor                               [4]uint8
	FieldBg                                 [4]uint8
	Mask                                    rune
	ViewSeen                                [4]float32

	// interaction scratch
	Linked      []*Node
	LinkedStart []float64
	Edit        *TextEdit
	DragMode    int

	Geom       *Geom // geometry manager info
	Anim       float32
	Image      any // image/image.h reference
	ImageFit   int
	ImageFrame int

	Body *Node // child node that holds a composite widget's content
	Rgn  any   // region state (screen plugin)

	// accessibility (kit/a11y)
	A11yID     uint64
	A11ySub    any
	A11yHolder *Node

	// handler receives this node's events (typed). Nil: nobody.
	On func(Event)

	// internal C wiring (composites built in kit code)
	OnChange func(n *Node)
	OnClick  func(n *Node)
}

// Visible reports whether both the widget and its parent layout allow it to appear.
func (n *Node) Visible() bool {
	return n.Flags&NFVisible != 0 && !n.layoutHidden
}

// SetLayoutHidden lets a container suppress a child without changing its visibility setting.
func (n *Node) SetLayoutHidden(hidden bool) {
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
func (n *Node) Enabled() bool {
	return n.Flags&NFEnabled != 0
}

// Lineage yields the node and its parents up to the root.
func (n *Node) Lineage() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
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
	ClsCollapsible = 1 << 5 // hides its content while NFCollapsed
	ClsUnclamped   = 1 << 6 // color components may leave 0..1
)

// BaseWidget exposes the tree node shared by widgets that embed Base.
func (b *Base) BaseWidget() *Base {
	return b
}

// InitBase sets common defaults and binds the owner inside a widget constructor.
func InitBase(w Widget) *Base {
	n := baseOf(w)
	if n == nil || n.Widget != nil {
		return n
	}
	n.Widget = w
	if info, ok := w.(WidgetInfoProvider); ok {
		n.Meta = info.WidgetInfo()
	}
	n.A11yID = NewA11yID()
	n.Flags |= NFVisible | NFEnabled | NFEmboss | NFArrange

	n.Weight = cmp.Or(n.Weight, 1)
	n.Corners = cmp.Or(n.Corners, CnrAll)
	n.Precision = cmp.Or(n.Precision, 3)
	n.Step = cmp.Or(n.Step, 0.1)
	n.Vmax = cmp.Or(n.Vmax, 1)
	n.Hot = cmp.Or(n.Hot, -1)

	n.Spacing = cmp.Or(n.Spacing, -1)
	n.Rows = cmp.Or(n.Rows, 5)
	n.Split = cmp.Or(n.Split, 0.4)
	if n.Color == [4]float32{} {
		n.Color[3] = 1
	}

	return n
}

// baseOf returns a widget's embedded base, including for a typed nil widget.
func baseOf(w Widget) *Base {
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
	n := baseOf(w)
	if n == nil || n.Widget == nil {
		return nil
	}

	return n
}

// Type is BK_node_type.
func (n *Node) Type() string {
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

// stale is bk_stale: n and its ancestors measure again.
func stale(n *Node) {
	for ; n != nil; n = n.Parent {
		n.NatGen = 0
		n.Flags |= NFArrange
	}
}

// Ctx is bk_ctx: the context a node lives in.
func (n *Node) Ctx() *Context {
	for ; n != nil; n = n.Parent {
		if n.CtxRoot != nil {
			return n.CtxRoot
		}
	}

	return nil
}

// Add appends a child (bk_node_add).
func (parent *Node) Add(child Widget) bool {
	return parent.AddAt(child, -1)
}

// AddAt is BK_node_add: child joins at index (-1: the end), moving
// from its current parent when it has one.
func (parent *Node) AddAt(w Widget, index int) bool {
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
func (parent *Node) Remove(w Widget) {
	if parent == nil || w == nil {
		return
	}
	child := w.BaseWidget()
	if child == nil || child.Parent != parent {
		return
	}
	// the detached hook may tell the host (BK_EV_CHANGE), whose handler
	// may free the child
	nodeDetach(child)
}

// Move is BK_node_move: reorder inside one parent; the child never
// leaves, so it keeps focus, a text edit and its context.
func (parent *Node) Move(w Widget, index int) bool {
	if w == nil {
		return false
	}
	child := w.BaseWidget()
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
func (n *Node) ChildCount() int {
	return len(n.Kids)
}

// Child is BK_node_child.
func (n *Node) Child(i int) *Node {
	if i >= 0 && i < len(n.Kids) {
		return n.Kids[i]
	}

	return nil
}

// nodeDetach takes a child out of its parent (kit_core.c's node_detach):
// the detach hook runs while it is still a child, the context forgets
// it, what it showed goes, and the parent relayouts.
func nodeDetach(child *Node) {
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
func (n *Node) Invalidate() {
	Invalidate(n)
}

// Relayout is BK_node_relayout: measure it again.
func (n *Node) Relayout() {
	Relayout(n)
}

// Stale is bk_stale: the node and its ancestors measure again.
func (n *Node) Stale() {
	stale(n)
}

// Free is BK_node_free's observable contract: detach, release refs.
// Go's GC owns the memory; the tree surgery matters because hosts and
// hooks still hold nodes until this returns.
func (n *Node) Free() {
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
	kids := append([]*Node(nil), n.Kids...)
	n.Kids = nil

	for _, c := range kids {
		c.Parent = nil // C clears the parent before freeing: no detach hooks
		if c.Ref == nil {
			c.Free() // BK_node_free's ref-less children are freed recursively
			continue
		}
	}
	if c, ok := n.Widget.(Finalizer); ok {
		c.Destroy()
	}
}

// IsWithin is bk_is_within: n is subtree or inside it.
func (n *Node) IsWithin(subtree *Node) bool {
	for ; n != nil; n = n.Parent {
		if n == subtree {
			return true
		}
	}

	return false
}

// SetRef is BK_node_set_ref: the host object, not retained.
func (n *Node) SetRef(ref any) {
	n.Ref = ref
}

// RefOf is BK_node_ref.
func (n *Node) RefOf() any {
	return n.Ref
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

// ClampValue is bk_clamp_value: min/max when the flags say they exist.
func (n *Node) ClampValue(v float64) float64 {
	if n.Flags&NFHasMin != 0 && v < n.Vmin {
		v = n.Vmin
	}
	if n.Flags&NFHasMax != 0 && v > n.Vmax {
		v = n.Vmax
	}
	if n.Flags&NFInteger != 0 {
		v = math.Floor(v + 0.5)
	}

	return v
}

// SetValueSilent is bk_set_value_silent: clamp + store, relayout and
// redraw, no notify.
func (n *Node) SetValueSilent(v float64) {
	v = n.ClampValue(v)
	if v == n.Value {
		return
	}
	n.Value = v
	Relayout(n)
	Invalidate(n)
}

// SetValue is bk_set_value: clamp, relayout and notify, only on change.
func (n *Node) SetValue(v float64) {
	v = n.ClampValue(v)
	if v == n.Value {
		return
	}
	recordUndo(n, 0)
	n.Value = v
	Relayout(n)
	Changed(n)
}

// argbBytes packs a 0xAARRGGBB double into the byte fields.
func argbBytes(v float64) [4]uint8 {
	c := uint32(int64(v))

	return [4]uint8{byte(c >> 16), byte(c >> 8), byte(c), byte(c >> 24)}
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

func strAlign(v string) int {
	switch v {
	case "center":
		return 1
	case "right":
		return 2
	default:
		return 0
	}
}

// editFollowText is the C's edit_follow_text: a field being edited
// shows a programmatic text change.
func editFollowText(n *Node) {
	if n.Edit == nil || n.Edit.Text == n.Text {
		return
	}
	fresh := NewTextEdit(n.Text, false)
	fresh.Mask = n.Edit.Mask
	fresh.Caret = min(n.Edit.Caret, fresh.Len)
	fresh.Anchor = -1
	n.Edit = fresh
}

// recordUndo is bk_undo_record: the undo stack arrives with the undo
// port. A nil default means no undo yet.
var recordUndo = func(n *Node, kind int) {}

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
	Has                        uint
	Reqw, Reqh                 int
	HasClip                    bool
	Clip                       [4]int
}
