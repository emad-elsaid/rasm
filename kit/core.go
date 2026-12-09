// Package kit is Blender's UI engine: the node tree, the class
// vtables, the property model, and the context. Faithful port of the
// node core of upstream kit/intern/kit_core.c and the structs of
// kit_intern.h. Drawing, layout passes and input classes arrive with
// their files; the foundation here carries the tree and the data.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"

	"github.com/emad-elsaid/bui-go/core"
)

// Version reports the library version (BUI_KIT_VERSION), matching the
// upstream API version this port targets.
const Version = "0.6.0"

// VersionParts decomposes the version (BK_version is VersionInt).
func VersionParts() (major, minor, patch int) { return 0, 6, 0 }

// VersionInt is BUI_KIT_VERSION: major*10000+minor*100+patch.
func VersionInt() int { return 600 }

// VersionAtLeast is BUI_KIT_VERSION_AT_LEAST.
func VersionAtLeast(major, minor, patch int) bool {
	return VersionInt() >= major*10000+minor*100+patch
}

// Event kinds delivered to Node.On and Context.On (BK_EV_*).
const (
	EvChange   = 1 + iota // the node's value changed
	EvClick               // button pressed
	EvCall                // menu item / hotkey: call Ref
	EvRename              // a = row/item index, text via GetStr("edit")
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

// Host is the window integration (BKHost): every callback may be nil.
// The user pointer became closure captures.
type Host struct {
	Data      any    // BK_context_host_data's pointer, returned by Context.HostData
	Request   func() // schedule a render
	SetCursor func(cursor int)
	Warp      func(x, y int) // move the pointer
	ClipGet   func() (text string, ok bool)
	ClipSet   func(text string)
	Schedule  func(ms int, timer int) // call Timer(timer) later
}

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
func R(x, y, w, h int) Rect { return Rect{x, y, x + w, y + h} }

// W is the rect's width (bk_rw).
func (r Rect) W() int { return r.Xmax - r.Xmin }

// H is the rect's height (bk_rh).
func (r Rect) H() int { return r.Ymax - r.Ymin }

// Inside is BLI_rcti_isect_pt over the max-exclusive rect.
func (r Rect) Inside(x, y int) bool { return x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax }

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

// Node is one widget (BKNode). The C's dozens of fields carry in two
// groups: the tree and value data every class reads, and the scratch
// specific classes add. Ext is the class-specific data (the C's ext).
type Node struct {
	Class  *Class
	Parent *Node
	Kids   []*Node

	CtxRoot *Context // set on a context's root
	Ref     any      // host object
	Bref    any      // borrowed host wrapper, retained by the hooks

	X, Y, W, H int
	Shown      Rect // where the last layout put it (empty: not shown)
	Reach      int  // how far past its rect it and its kids draw
	NatW, NatH int
	NatGen     int
	Weight     float32
	Fill       int
	Corners    int
	Radius     float32 // HTML look, CSS px; used when HasRadius
	HasRadius  bool
	Flags      int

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
	ItemIconsS                              Strs
	Shortcuts                               Strs
	ItemIcons                               []int
	Spacing, Padding, Columns, Rows         int
	Tile                                    float32
	HeightUnits                             float32
	Split                                   float32
	Hot, Scroll, Current                    int
	ScrollX                                 int
	CursorOverride                          int
	FontScale                               float32
	TextColor                               [4]uint8
	FieldBg                                 [4]uint8
	SelMode                                 int
	Marks                                   []byte
	Mask                                    [8]byte
	ViewSeen                                [4]float32

	// interaction scratch
	DragStart   float64
	Linked      []*Node
	LinkedStart []float64
	Edit        *TextEdit
	RenameRow   int
	DragMode    int
	DragX0      float64
	DragOrig    float64
	DragF0      float32
	WheelRem    float32
	DragMods    int

	Geom       *Geom // geometry manager info
	Anim       float32
	Image      any // image/image.h reference
	ImageFit   int
	ImageFrame int

	Ext any // type-specific data
	Rgn *Region

	// accessibility (a11y.go)
	a11yID     uint64
	a11ySub    *a11ySub
	a11yHolder *Node

	// handler receives this node's events (typed). Nil: nobody.
	On func(Event)

	// internal C wiring (composites built in kit code)
	OnChange func(n *Node)
	OnClick  func(n *Node)
}

// Visible is NODE_VISIBLE.
func (n *Node) Visible() bool { return n.Flags&NFVisible != 0 }

// Enabled is NODE_ENABLED.
func (n *Node) Enabled() bool { return n.Flags&NFEnabled != 0 }

// Class is the widget vtable (BKClass). The zero Class is a plain
// container; classes fill the slots they need. SetNum/GetNum/SetStr/
// GetStr are consulted before the generic properties.
type Class struct {
	Name string
	// overhang in widget units: what a node draws outside its rect
	Overhang   float32
	Flags      int // CLS_*
	A11yRole   int // Role*: what a reader sees (a11y.go)
	A11yItem   func(n *Node, i int, r *A11yNode) bool
	A11yDo     func(n *Node, item, action int) int
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   float64
	DragGroup  int // drag-toggle group (0 = none)

	Init         func(n *Node)
	Free         func(n *Node)
	Measure      func(rd *Renderer, n *Node) (w, h int)
	Arrange      func(rd *Renderer, n *Node) // place children inside n's rect
	Draw         func(rd *Renderer, n *Node)
	DrawTree     func(rd *Renderer, n *Node)
	Hit          func(n *Node, x, y int) *Node
	Press        func(n *Node, e *InputEvent) int
	Dbl          func(n *Node, e *InputEvent) int
	Drag         func(n *Node, e *InputEvent) int
	Release      func(n *Node, e *InputEvent) int
	Cancel       func(n *Node) // Escape while dragged: restore the value
	Move         func(n *Node, e *InputEvent) int
	Leave        func(n *Node) int
	Key          func(n *Node, e *InputEvent) int
	KeyUp        func(n *Node, e *InputEvent) int
	PopupPick    func(n *Node, data any)
	ContextItems func(n *Node) []MenuItem
	Wheel        func(n *Node, e *InputEvent) int
	Gesture      func(n *Node, e *InputEvent, kind int, amount float32) int
	CursorAt     func(n *Node, x, y int) int
	FinishEdit   func(n *Node, confirm bool)

	// value hooks for the shared shortcuts
	ToText   func(n *Node) (string, bool)
	FromText func(n *Node, s string) bool
	Step     func(n *Node, dir int)
	Reset    func(n *Node)
	Negate   func(n *Node)
	Activate func(n *Node)

	// class-specific properties, consulted before the generic ones
	SetNum  func(n *Node, key string, v float64) bool
	GetNum  func(n *Node, key string) (float64, bool)
	SetStr  func(n *Node, key string, v string) bool
	GetStr  func(n *Node, key string) (string, bool)
	SetStrs func(n *Node, key string, v []string) bool
	GetStrs func(n *Node, key string) ([]string, bool)

	// a scrollable view along an axis (0 = y, 1 = x), in the class's
	// own units: Tk's xview/yview, scrollbars build on this
	View    func(n *Node, axis int) (first, visible, total int)
	SetView func(n *Node, axis, first int)

	// the open/closed animation target for n.Anim
	AnimTarget func(n *Node) float32

	// BK_node_add validation at the boundary
	Accept   func(n *Node, child *Node) bool
	Detach   func(n *Node, child *Node) // child leaving, still a child
	Detached func(n *Node, child *Node) // child gone, parent cleared
}

// Class flags (CLS_*).
const (
	ClsInteractive = 1 << 0
	ClsValue       = 1 << 1
	ClsPopup       = 1 << 2
	ClsButtons     = 1 << 3
	ClsDrags       = 1 << 4
)

// The registered classes (g_classes): Register adds to it.
var classes []*Class

// RegisterClass adds a class to the lookup table.
func RegisterClass(cls *Class) {
	for i, c := range classes {
		if c.Name == cls.Name {
			classes[i] = cls // a re-registration replaces, never silently ignores
			return
		}
	}
	classes = append(classes, cls)
}

// internalClassNames are built by pointer only; the C keeps them out of
// g_classes, so BK_node_new cannot construct them.
var internalClassNames = map[string]bool{
	"picker": true, "eyedropper": true, "hsv_circle": true, "hsv_square": true,
	"hue_strip": true, "value_strip": true, "popover_panel": true,
	"menu": true, "pie": true, "filelist": true, "fsmenu": true,
}

// ClassFind is bk_class_find.
func ClassFind(name string) *Class {
	if internalClassNames[name] {
		return nil
	}
	for _, c := range classes {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// NewNodeOfClass is bk_node_new_cls.
func NewNodeOfClass(cls *Class) *Node {
	n := &Node{
		Class:     cls,
		a11yID:    newA11yID(),
		Flags:     NFVisible | NFEnabled | NFEmboss | NFArrange,
		Weight:    1,
		Corners:   CnrAll,
		Precision: 3,
		Step:      0.1,
		Vmin:      0,
		Vmax:      1,
		Hot:       -1,
		RenameRow: -1,
		Spacing:   -1,
		Rows:      5,
		Split:     0.4,
	}
	n.Color[3] = 1
	if cls.Init != nil {
		cls.Init(n)
	}
	return n
}

// NewNode is BK_node_new: by type name, nil when unknown.
func NewNode(typ string) *Node {
	cls := ClassFind(typ)
	if cls == nil {
		return nil
	}
	return NewNodeOfClass(cls)
}

// Type is BK_node_type.
func (n *Node) Type() string { return n.Class.Name }

// The natural-size epoch (g_epoch): a node's cached size is valid while
// NatGen equals it; 0 is stale.
var gEpoch = 1

// MeasureReset is bk_measure_reset: every node measures again.
func MeasureReset() { gEpoch++ }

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

// nodeRect is bk_node_rect.
func (n *Node) nodeRect() Rect { return R(n.X, n.Y, n.W, n.H) }

// Add appends a child (bk_node_add).
func (parent *Node) Add(child *Node) bool { return parent.AddAt(child, -1) }

// AddAt is BK_node_add: child joins at index (-1: the end), moving
// from its current parent when it has one.
func (parent *Node) AddAt(child *Node, index int) bool {
	if parent == nil || child == nil || child == parent {
		return false
	}
	for p := parent.Parent; p != nil; p = p.Parent {
		if p == child {
			return false // under itself: the tree would be a cycle
		}
	}
	if parent.Class.Accept != nil && child.Parent != parent && !parent.Class.Accept(parent, child) {
		return false
	}
	if child.Parent == parent {
		// a reorder inside one parent never detaches
		parent.Move(child, index)
		return true
	}
	if child.Parent != nil {
		ref := child.Ref
		retain(ref) // keep alive across the move
		child.Parent.Remove(child)
		parent.AddAt(child, index)
		release(ref)
		return true
	}
	if index < 0 || index > len(parent.Kids) {
		index = len(parent.Kids)
	}
	parent.Kids = append(parent.Kids, nil)
	copy(parent.Kids[index+1:], parent.Kids[index:])
	parent.Kids[index] = child
	child.Parent = parent
	retain(child.Ref)
	relayout(parent)
	return true
}

// Remove is BK_node_remove.
func (parent *Node) Remove(child *Node) {
	if child == nil || child.Parent != parent {
		return
	}
	// read first: the detached hook may tell the host (BK_EV_CHANGE),
	// whose handler may free the child
	ref := child.Ref
	nodeDetach(child)
	release(ref)
}

// Move is BK_node_move: reorder inside one parent; the child never
// leaves, so it keeps focus, a text edit and its context.
func (parent *Node) Move(child *Node, index int) bool {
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
	relayout(parent)
	return true
}

// ChildCount is BK_node_child_count.
func (n *Node) ChildCount() int { return len(n.Kids) }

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
	if p.Class.Detach != nil {
		p.Class.Detach(p, child)
	}
	if ctx := child.Ctx(); ctx != nil {
		ctx.forget(child)
		ctx.damageForget(child, nodeInPopup(p)) // what it showed goes
		relayout(p)
	}
	for i, k := range p.Kids {
		if k == child {
			p.Kids = append(p.Kids[:i], p.Kids[i+1:]...)
			break
		}
	}
	child.Parent = nil
	if p.Class.Detached != nil {
		p.Class.Detached(p, child)
	}
}

// Invalidate is BK_node_invalidate: redraw what the node shows.
func (n *Node) Invalidate() { invalidate(n) }

// Relayout is BK_node_relayout: measure it again.
func (n *Node) Relayout() { relayout(n) }

// Free is BK_node_free's observable contract: detach, release refs.
// Go's GC owns the memory; the tree surgery matters because hosts and
// hooks still hold nodes until this returns.
func (n *Node) Free() {
	if n == nil {
		return
	}
	ctx := n.Ctx()
	AnimKillTarget(n, -1) // its motions go with it (bk_anim_kill_target)
	a11yNodeFree(n)       // no accessibility subtree shows it, nor does it hold one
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
		if dirty {
			ctx.LayoutDirty = true // its band no longer exists
			ctx.request()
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
		release(c.Ref)
	}
	if n.Class.Free != nil {
		n.Class.Free(n)
	}
	release(n.Bref)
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

// ref hooks (BK_set_ref_hooks): host objects on nodes are retained and
// released through them. Nil hooks (the default) do nothing.
var (
	retainHook  func(ref any)
	releaseHook func(ref any)
)

// SetRefHooks is BK_set_ref_hooks.
func SetRefHooks(retain, release func(ref any)) {
	retainHook = retain
	releaseHook = release
}

func retain(ref any) {
	if ref != nil && retainHook != nil {
		retainHook(ref)
	}
}

func release(ref any) {
	if ref != nil && releaseHook != nil {
		releaseHook(ref)
	}
}

// SetRef is BK_node_set_ref: the host object, not retained.
func (n *Node) SetRef(ref any) { n.Ref = ref }

// RefOf is BK_node_ref.
func (n *Node) RefOf() any { return n.Ref }

// SetBorrowedRef is BK_node_set_borrowed_ref: retained through the hooks.
func (n *Node) SetBorrowedRef(ref any) {
	if n.Bref == ref {
		return
	}
	retain(ref)
	release(n.Bref)
	n.Bref = ref
}

// BorrowedRef is BK_node_borrowed_ref.
func (n *Node) BorrowedRef() any { return n.Bref }

// emit is bk_emit: the context's host hears the event.
func emit(n *Node, kind int, ref any, a, b float64) {
	if ctx := n.Ctx(); ctx != nil {
		ctx.emit(n, kind, ref, a, b)
	}
}

// changed is bk_changed: invalidate, the kit hook, then the event
// with the new value as its payload.
func changed(n *Node) {
	invalidate(n)
	if n.OnChange != nil {
		n.OnChange(n)
	}
	emit(n, EvChange, nil, n.Value, 0)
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
	relayout(n)
	invalidate(n)
}

// SetValue is bk_set_value: clamp, relayout and notify, only on change.
func (n *Node) SetValue(v float64) {
	v = n.ClampValue(v)
	if v == n.Value {
		return
	}
	recordUndo(n, 0)
	n.Value = v
	relayout(n)
	changed(n)
}

// -- the property model ------------------------------------------------------

// flagProp is g_flag_props: a bool property over a node flag.
type flagProp struct {
	key      string
	flag     int
	relayout bool
}

var flagProps = []flagProp{
	{"visible", NFVisible, true}, {"enabled", NFEnabled, false},
	{"align", NFAlign, true}, {"emboss", NFEmboss, false},
	{"vertical", NFVertical, true}, {"icon_only", NFIconOnly, true},
	{"collapsed", NFCollapsed, true}, {"integer", NFInteger, false},
	{"pinned", NFPinned, true},
	{"live", NFLive, false}, {"alpha", NFAlpha, false},
	{"square", NFSquare, false}, {"directory", NFDirectory, false},
	{"line", NFLine, false}, {"bold", NFBold, true},
	{"events", NFEvents, false}, {"nopropagate", NFNopropagate, true},
	{"viewevents", NFViewEvents, false}, {"noscrollbar", NFNoScrollbar, true},
	{"opaque", NFOpaque, false},
	{"html", NFHTML, true},
	{"bare", NFBare, false},
	{"active_default", NFActiveDefault, false},
	{"select", NFSelect, false},
}

// notifies is the C's notifies: keys that emit their own change.
func notifies(key string) bool { return key == "set_value" }

// SetNum is BK_set_num.
func SetNum(n *Node, key string, v float64) bool {
	if key == "" {
		return false
	}
	if !notifies(key) {
		stale(n)
	}
	return setNum(n, key, v)
}

func setNum(n *Node, key string, v float64) bool {
	if n.Class.SetNum != nil && n.Class.SetNum(n, key, v) {
		return true
	}
	if r := regionSetNum(n, key, v); r != 0 { // an area's region: size, hidden ...
		return r > 0
	}
	if (key[0] == 'x' || key[0] == 'y') && viewSetNum(n, key, v) {
		return true
	}
	if key == "viewevents" && v != 0 { // the C counts the set, before the unchanged test
		viewWatchers++
	}
	for _, fp := range flagProps {
		if key == fp.key {
			on := v != 0
			if (n.Flags&fp.flag != 0) == on {
				return true
			}
			if on {
				n.Flags |= fp.flag
			} else {
				n.Flags &^= fp.flag
			}
			if fp.relayout {
				relayout(n)
			}
			if key == "enabled" || key == "visible" {
				if ctx := n.Ctx(); ctx != nil && !on {
					ctx.forget(n)
				}
			}
			invalidate(n)
			return true
		}
	}
	switch key {
	case "value":
		switch n.Type() { // BK_set_num: "value" is the active index for these
		case "tabs", "sidetabs", "sidebar":
			n.Current = int(v)
			relayout(n)
			invalidate(n)
			return true
		}
		if n.Flags&NFDefaultSet == 0 { // the first value is the default
			n.Defval = v
			n.Flags |= NFDefaultSet
		}
		n.SetValueSilent(v)
		return true
	case "set_value": // the notifying setter
		n.SetValue(v)
		return true
	case "default":
		n.Defval = v
		n.Flags |= NFDefaultSet
		return true
	case "min":
		n.Vmin = v
		n.Flags |= NFHasMin
		return true
	case "max":
		n.Vmax = v
		n.Flags |= NFHasMax
		return true
	case "step":
		n.Step = v
		return true
	case "precision":
		n.Precision = int(v) // no clamp, as the C
		invalidate(n)
		return true
	case "radius": // HTML look; has only when non-negative
		n.HasRadius = v >= 0
		n.Radius = float32(v)
		invalidate(n)
		return true
	case "weight":
		n.Weight = float32(v)
		relayout(n)
		return true
	case "fill":
		if v != 0 {
			n.Fill = 1
		} else {
			n.Fill = 0
		}
		relayout(n)
		return true
	case "factor":
		n.Factor = v
		relayout(n)
		invalidate(n)
		return true
	case "spacing":
		n.Spacing = int(v)
		relayout(n)
		return true
	case "padding":
		n.Padding = int(v)
		relayout(n)
		return true
	case "columns":
		n.Columns = int(v)
		relayout(n)
		return true
	case "rows":
		n.Rows = int(v)
		relayout(n)
		return true
	case "tile":
		n.Tile = float32(v)
		relayout(n)
		invalidate(n)
		return true
	case "height":
		n.HeightUnits = float32(v)
		relayout(n)
		return true
	case "split":
		n.Split = float32(v)
		relayout(n)
		return true
	case "scroll":
		n.Scroll = int(v)
		relayout(n)
		invalidate(n)
		return true
	case "scroll_x":
		n.ScrollX = int(v)
		relayout(n)
		invalidate(n)
		return true
	case "selmode":
		n.SelMode = int(v)
		invalidate(n)
		return true
	case "font_scale":
		n.FontScale = float32(v)
		relayout(n)
		invalidate(n)
		return true
	case "cursor": // < 0: back to the class cursor
		if v < 0 {
			n.CursorOverride = 0
		} else {
			n.CursorOverride = int(v) + 1
		}
		return true
	case "current":
		n.Current = int(v)
		relayout(n)
		invalidate(n)
		return true
	case "icon":
		n.Icon = int(v)
		relayout(n)
		invalidate(n)
		return true
	case "field_bg": // 0xAARRGGBB
		n.FieldBg = argbBytes(v)
		invalidate(n)
		return true
	case "text_color": // 0xAARRGGBB
		n.TextColor = argbBytes(v)
		invalidate(n)
		return true
	}
	return false
}

// GetNum is BK_get_num.
func GetNum(n *Node, key string) float64 {
	if key == "" {
		return 0
	}
	if n.Class.GetNum != nil {
		if v, ok := n.Class.GetNum(n, key); ok {
			return v
		}
	}
	if v, ok := regionGetNum(n, key); ok {
		return v
	}
	for _, fp := range flagProps {
		if key == fp.key {
			if n.Flags&fp.flag != 0 {
				return 1
			}
			return 0
		}
	}
	if key[0] == 'x' || key[0] == 'y' {
		if v, ok := viewGetNum(n, key); ok {
			return v
		}
	}
	switch key {
	case "value":
		switch n.Type() { // BK_get_num: tabs/sidetabs/sidebar keep it in current
		case "tabs", "sidetabs", "sidebar":
			return float64(n.Current)
		}
		return n.Value
	case "default":
		return n.Defval
	case "min":
		return n.Vmin
	case "max":
		return n.Vmax
	case "step":
		return n.Step
	case "factor":
		return n.Factor
	case "weight":
		return float64(n.Weight)
	case "fill":
		return float64(n.Fill)
	case "scroll":
		return float64(n.Scroll)
	case "scroll_x":
		return float64(n.ScrollX)
	case "current":
		return float64(n.Current)
	case "tile":
		return float64(n.Tile)
	case "height":
		return float64(n.HeightUnits)
	case "hot":
		return float64(n.Hot)
	case "editing":
		if n.Edit != nil || n.DragMode == 99 {
			return 1
		}
		return 0
	case "corners":
		return float64(n.Corners)
	case "radius":
		if n.HasRadius {
			return float64(n.Radius)
		}
		return -1
	case "rename_row":
		return float64(n.RenameRow)
	}
	return 0
}

// SetStr is BK_set_str.
func SetStr(n *Node, key, v string) bool {
	if !notifies(key) {
		stale(n)
	}
	return setStr(n, key, v)
}

func setStr(n *Node, key, v string) bool {
	if n.Class.SetStr != nil && n.Class.SetStr(n, key, v) {
		return true
	}
	if r := regionSetStr(n, key, v); r != 0 { // region, side, hotkey
		return r > 0
	}
	switch key {
	case "text", "title":
		n.Text = v
		relayout(n)
		invalidate(n)
		return true
	case "value":
		if n.Class == textareaClass {
			return TextareaSetText(n, v)
		}
		// string-valued nodes
		n.Text = v
		editFollowText(n)
		invalidate(n)
		return true
	case "set_value":
		if n.Text != v {
			recordUndo(n, 1)
			n.Text = v
			editFollowText(n)
			stale(n)
			changed(n)
		}
		return true
	case "label":
		n.Label = v
		relayout(n)
		invalidate(n)
		return true
	case "description":
		n.Desc = v
		return true
	case "placeholder":
		n.Placeholder = v
		invalidate(n)
		return true
	case "mask": // one UTF-8 character, "" = plain
		n.Mask = [8]byte{}
		copy(n.Mask[:7], v)
		if n.Edit != nil {
			n.Edit.Mask = n.Mask
		}
		invalidate(n)
		return true
	case "suffix":
		n.Suffix = v
		invalidate(n)
		return true
	case "category":
		n.Category = v
		relayout(n)
		invalidate(n)
		return true
	case "icon":
		n.Icon = IconsLookup(v)
		relayout(n)
		invalidate(n)
		return true
	case "icon_on":
		n.IconOn = IconsLookup(v)
		invalidate(n)
		return true
	case "text_align":
		n.Align = strAlign(v)
		invalidate(n)
		return true
	}
	return false
}

// GetStr is BK_get_str.
func GetStr(n *Node, key string) (string, bool) {
	if n.Class.GetStr != nil {
		if v, ok := n.Class.GetStr(n, key); ok {
			return v, true
		}
	}
	if v, ok := regionGetStr(n, key); ok {
		return v, true
	}
	switch key {
	case "text", "title":
		return n.Text, true
	case "value":
		if n.Class == textareaClass {
			return TextareaText(n), true
		}
		return n.Text, true
	case "label":
		return n.Label, true
	case "description":
		return n.Desc, true
	case "type":
		return n.Class.Name, true
	case "edit":
		if n.Edit != nil {
			return n.Edit.Text, true
		}
		return "", true
	}
	// placeholder, suffix and category are settable but not gettable in
	// the C, and "display" arrives with the number class
	return "", false
}

// SetColor is BK_set_color.
func SetColor(n *Node, key string, c [4]float32) bool {
	switch key {
	case "color", "value":
		v := c
		if n.Class.Name != "normal" { // the C keeps signed components for the normal ball
			for k := range v {
				v[k] = clampf(c[k], 0, 1)
			}
		}
		n.Color = v
		invalidate(n)
		return true
	case "bg": // fill the node's rect with Color (NFHasBG)
		n.Color = c
		if c[3] > 0 {
			n.Flags |= NFHasBG
		} else {
			n.Flags &^= NFHasBG
		}
		invalidate(n)
		return true
	case "text_color":
		n.ColorText = rgbaBytes(c)
		n.HasColorText = true
		invalidate(n)
		return true
	case "set_value": // the notifying setter, undo kind 2
		var v [4]float32
		for k := range v {
			v[k] = clampf(c[k], 0, 1)
		}
		if v != n.Color {
			recordUndo(n, 2)
			n.Color = v
			changed(n) // bk_changed: invalidate only, no relayout
		}
		return true
	}
	return false
}

// GetColor is BK_get_color.
func GetColor(n *Node, key string) ([4]float32, bool) {
	switch key {
	case "color", "value", "bg": // the C returns n->color for all three
		return n.Color, true
	case "text_color":
		if n.HasColorText {
			return rgbaFloats(n.ColorText), true
		}
	}
	return [4]float32{}, false
}

// SetStrs is BK_set_strs: stale the node even when no key matches, as the
// C does before set_strs.
func SetStrs(n *Node, key string, v []string) bool {
	stale(n)
	if n.Class.SetStrs != nil && n.Class.SetStrs(n, key, v) {
		return true
	}
	switch key {
	case "headers": // tree/table column headers
		n.Shortcuts.V = append([]string(nil), v...)
		relayout(n)
		invalidate(n)
		return true
	case "groups": // side tabs: "1" where a tab group starts
		n.Shortcuts.V = append([]string(nil), v...)
		relayout(n)
		invalidate(n)
		return true
	case "items":
		n.Items.V = append([]string(nil), v...)
		if int(n.Value) >= len(n.Items.V) {
			if len(n.Items.V) > 0 {
				n.Value = float64(len(n.Items.V) - 1)
			} else {
				n.Value = 0
			}
		}
		relayout(n)
		invalidate(n)
		return true
	case "icons":
		n.ItemIconsS.V = append([]string(nil), v...)
		n.ItemIcons = make([]int, maxi(1, len(v)))
		for i, name := range v {
			n.ItemIcons[i] = IconsLookup(name)
		}
		if n.Class == treeClass {
			treeColumnsFromIcons(n) // (off, on) icon pairs per toggle column
		}
		relayout(n)
		invalidate(n)
		return true
	case "shortcuts":
		n.Shortcuts.V = append([]string(nil), v...)
		invalidate(n)
		return true
	}
	return false
}

// StrsCount is BK_strs_count.
func StrsCount(n *Node, key string) int {
	if n.Class.GetStrs != nil {
		if v, ok := n.Class.GetStrs(n, key); ok {
			return len(v)
		}
	}
	switch key {
	case "items":
		return len(n.Items.V)
	case "shortcuts":
		return len(n.Shortcuts.V)
	}
	return 0
}

// StrsAt is BK_strs_get: one string of a list property, false when out of
// range. Headers and groups live in Shortcuts, as set_strs stores them.
func StrsAt(n *Node, key string, index int) (string, bool) {
	if n.Class.GetStrs != nil {
		if v, ok := n.Class.GetStrs(n, key); ok {
			if index >= 0 && index < len(v) {
				return v[index], true
			}
			return "", false
		}
	}
	var v []string
	switch key {
	case "items":
		v = n.Items.V
	case "icons":
		v = n.ItemIconsS.V
	case "shortcuts", "headers", "groups":
		v = n.Shortcuts.V
	}
	if index >= 0 && index < len(v) {
		return v[index], true
	}
	return "", false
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

func rgbaFloats(c [4]uint8) [4]float32 {
	return [4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, float32(c[3]) / 255}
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
	if n.Edit.Caret < fresh.Len {
		fresh.Caret = n.Edit.Caret
	} else {
		fresh.Caret = fresh.Len
	}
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
	Mask   [8]byte
	Scroll float32
	Undo   *core.TextUndo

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
	te.Undo = core.NewTextUndo()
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
