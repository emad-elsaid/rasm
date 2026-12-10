// Accessibility trees (BUI_kit.h "accessibility"). A context's tree is
// built on demand from its nodes: each class says what it is (Class.A11yRole)
// and, for what it draws itself, describes the items (Class.A11yItem); the
// rest comes from the generic node fields. Faithful port of upstream
// kit/intern/a11y/a11y.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"sync/atomic"
	"unicode/utf8"
)

// Roles (BK_ROLE_*): what a node is, as WAI-ARIA and AccessKit have it.
const (
	RoleGeneric = iota
	RoleWindow
	RoleDocument
	RoleGroup
	RolePane
	RoleLabel
	RoleParagraph
	RoleHeading
	RoleLink
	RoleButton
	RoleCheckbox
	RoleRadio
	RoleSwitch
	RoleTextInput
	RoleMultilineTextInput
	RoleSearchInput
	RolePasswordInput
	RoleSpinButton
	RoleSlider
	RoleComboBox
	RoleListBox
	RoleListBoxOption
	RoleList
	RoleListItem
	RoleTree
	RoleTreeItem
	RoleTable
	RoleRow
	RoleCell
	RoleColumnHeader
	RoleRowHeader
	RoleMenu
	RoleMenuBar
	RoleMenuItem
	RoleMenuItemCheckbox
	RoleMenuItemRadio
	RoleTabList
	RoleTab
	RoleTabPanel
	RoleProgress
	RoleMeter
	RoleImage
	RoleColorWell
	RoleScrollBar
	RoleScrollView
	RoleToolbar
	RoleDialog
	RoleAlertDialog
	RoleAlert
	RoleStatus
	RoleLog
	RoleNavigation
	RoleMain
	RoleBanner
	RoleContentInfo
	RoleComplementary
	RoleRegion
	RoleForm
	RoleSearch
	RoleArticle
	RoleFigure
	RoleDetails
	RoleSummary
	RoleCanvas
	RoleVideo
	RoleRadioGroup
	RoleTooltip
	RoleCode
	RoleBlockquote
	RoleCaption
	RoleLegend
	RoleTerm
	RoleDefinition
	RoleDescriptionList
	RoleTime
	RoleCount
)

// States and abilities (BK_A11Y_*). A state needs its ability.
const (
	A11yFocusable = 1 << iota
	A11yFocused
	A11yDisabled
	A11yCheckable
	A11yChecked
	A11yMixed
	A11yExpandable
	A11yExpanded
	A11ySelectable
	A11ySelected
	A11yClickable
	A11yEditable
	A11yNumeric
	A11yReadonly
	A11yRequired
	A11yMultiselectable
	A11yLivePolite
	A11yLiveAssertive
	A11yPopup
	A11yModal
	A11yInvalid
	A11yVisited
	A11yContextMenu
	A11yClips
	A11yDefault
)

// A11yFlagsAll is BK_A11Y_FLAGS_ALL.
const A11yFlagsAll = (1 << 25) - 1

// Actions a reader asks for (BK_A11Y_*).
const (
	A11yClick = iota // the default action
	A11yFocus
	A11ySetValue // Text, else Num
	A11yIncrement
	A11yDecrement
	A11yExpand
	A11yCollapse
	A11yScrollIntoView
	A11yContextMenuShow
	A11yActionCount
)

// A11yNode is BKA11yNode: one node of a flat tree, a parent before its
// children and siblings in reading order.
type A11yNode struct {
	ID          uint64 // a subtree: the host's key, nonzero and unique in it
	Parent      int32  // index of the parent; -1: a child of the subtree's holder
	Role        uint16 // Role*
	Level       uint16 // headings 1..6, tree items' depth; 0: none
	Flags       uint32 // A11y* flags
	Name        string
	Description string
	Value       string
	X, Y, W, H  float32 // bounds in window pixels
	Num         float64
	Min, Max    float64 // NaN: unbounded
	Step        float64
	Widget      *Node // a subtree: a kit node shown here, named as given
}

// A11yRequest is BKA11yRequest: what a screen reader asks for.
type A11yRequest struct {
	ID     uint64
	Action int     // A11yClick ...
	Num    float64 // A11ySetValue's number
	Text   *string // A11ySetValue's text; nil: Num
}

// a11ySub is BKA11ySub: a host's copied subtree.
type a11ySub struct {
	n     int
	nodes []A11yNode
}

// a11ySrc is BKA11ySrc: where a tree node came from.
type a11ySrc struct {
	node *Node  // the kit node, or the node holding the host's subtree
	key  uint64 // the host's key; 0: not a host node
	item int
}

// a11yCtx is BKA11yCtx: one context's tree and reader state.
type a11yCtx struct {
	nodes   []A11yNode // the last tree, its root first
	src     []a11ySrc
	mapn    []int // while subtrees are added: their node index -> tree index
	title   string
	focus   *Node  // a kit node a reader focused
	focusID uint64 // the tree's focus
	read    bool   // a reader asked: hosts keep their subtrees
	off     bool   // the host turned the reader off
	dirty   bool   // changed since the tree last went out
}

// A11ySupported is BK_a11y_supported: the port always has the feature.
func A11ySupported() bool { return true }

// A11yWanted is BK_a11y_wanted: a reader reads the context `node` is in.
func A11yWanted(node *Node) bool {
	if node == nil {
		return false
	}
	ctx := node.Ctx()
	return ctx != nil && ctx.a11y != nil && ctx.a11y.read && !ctx.a11y.off
}

// A11ySetWanted is the host's switch (the C's reader attaching or not). Off
// makes A11yTree return nothing; on, the root gets EvA11yTree.
func A11ySetWanted(ctx *Context, wanted bool) {
	if ctx == nil {
		return
	}
	a := a11yState(ctx)
	a.off = !wanted
	if wanted {
		a11yRead(a, ctx)
	} else {
		a.read = false
		a.focus = nil
	}
}

// A11ySetTitle is bk_a11y_title: the tree root's name when Tree gets none.
func A11ySetTitle(ctx *Context, title string) {
	if ctx == nil {
		return
	}
	a := a11yState(ctx)
	if a.title != title {
		a.title = title
		a.dirty = true
	}
}

// A11yBridge is the host's accessibility publisher.
type A11yBridge interface {
	Update(nodes []A11yNode, focus uint64)
}

// A11yBridgeFunc adapts a function to A11yBridge.
type A11yBridgeFunc func(nodes []A11yNode, focus uint64)

// Update runs f.
func (f A11yBridgeFunc) Update(nodes []A11yNode, focus uint64) { f(nodes, focus) }

// PublishA11y builds the tree and sends it to the context's bridge, if any.
func (ctx *Context) PublishA11y(title string) {
	if ctx == nil || ctx.A11y == nil {
		return
	}
	nodes, focus := A11yTree(ctx, title)
	if len(nodes) == 0 {
		return
	}
	ctx.A11y.Update(nodes, focus)
}

// A11yTree is BK_a11y_tree: build the context's tree now, its root first. The
// slice and its strings are valid until the next call; focus is the focused
// node's id. Both are zero while the reader is turned off (A11ySetWanted).
func A11yTree(ctx *Context, title string) (nodes []A11yNode, focus uint64) {
	if ctx == nil {
		return nil, 0
	}
	a := a11yState(ctx)
	if a.off {
		return nil, 0
	}
	a11yRead(a, ctx)
	a11yBuild(a, ctx, title)
	return a.nodes, a.focusID
}

// A11ySetSubtree is BK_a11y_set_subtree: the host's content of `node` as its
// subtree, copied, shown in place of the node's children (nil removes it).
func A11ySetSubtree(node *Node, nodes []A11yNode) bool {
	if node == nil || !a11yValidate(nodes) {
		return false
	}
	for i := range nodes {
		w := nodes[i].Widget
		if w == nil {
			continue
		}
		if a11yAround(w, node) || a11yTop(w) != a11yTop(node) ||
			(w.a11yHolder != nil && w.a11yHolder != node) {
			return false
		}
	}
	a11ySubRelease(node)
	if len(nodes) > 0 {
		sub := &a11ySub{n: len(nodes), nodes: append([]A11yNode(nil), nodes...)}
		for i := range sub.nodes {
			if w := sub.nodes[i].Widget; w != nil {
				w.a11yHolder = node
			}
		}
		node.a11ySub = sub
	}
	if ctx := node.Ctx(); ctx != nil && ctx.a11y != nil {
		ctx.a11y.dirty = true
		ctx.request()
	}
	return true
}

// A11yAction is BK_a11y_action: perform a reader's request on a tree node.
func A11yAction(ctx *Context, req *A11yRequest) bool {
	if ctx == nil || req == nil || req.Action < 0 || req.Action >= A11yActionCount {
		return false
	}
	a := a11yState(ctx)
	a11yBuild(a, ctx, "") // this frame's nodes: the last tree's may be gone
	i := a11yFind(a, req.ID)
	if i < 0 {
		return false
	}
	src := a.src[i]
	done := false
	if src.key != 0 {
		// the host's node: the host does it
		q := *req
		q.ID = src.key
		emit(src.node, EvA11yAction, &q, float64(req.Action), 0)
		done = true
	} else if src.node != nil {
		done = a11yKitDo(a, ctx, src.node, src.item, req)
	}
	if done {
		a.dirty = true
		ctx.request()
	}
	return done
}

// -- ids --------------------------------------------------------------

const (
	a11yHostBit  = uint64(1) << 63
	a11yRootID   = uint64(1)
	a11yMaxItems = 0xfffe
)

// The C uses the node's address; Go gives every node a creation id, so the
// tree is deterministic while it lives (deviation: no address in ids).
var a11ySeq uint64

func newA11yID() uint64 { return atomic.AddUint64(&a11ySeq, 1) }

func a11yKitID(n *Node) uint64 {
	if n.a11yID == 0 { // a node built without NewNodeOfClass still gets an id
		n.a11yID = newA11yID()
	}
	return n.a11yID << 16
}

func a11yHostID(holder *Node, key uint64) uint64 {
	z := key ^ a11yKitID(holder) // splitmix64
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return (z ^ (z >> 31)) | a11yHostBit
}

// -- building ---------------------------------------------------------

func a11yState(ctx *Context) *a11yCtx {
	if ctx.a11y == nil {
		ctx.a11y = &a11yCtx{}
	}
	return ctx.a11y
}

func a11yRead(a *a11yCtx, ctx *Context) {
	if !a.read {
		a.read = true
		if ctx.Root != nil {
			emit(ctx.Root, EvA11yTree, nil, 0, 0)
		}
	}
}

func a11yPush(a *a11yCtx, node *A11yNode, src a11ySrc) int {
	a.nodes = append(a.nodes, *node)
	a.src = append(a.src, src)
	return len(a.nodes) - 1
}

func a11yTextRole(role int) bool {
	return role == RoleTextInput || role == RoleMultilineTextInput ||
		role == RoleSearchInput || role == RolePasswordInput
}

func a11yNumericRole(role int) bool {
	return role == RoleSpinButton || role == RoleSlider || role == RoleProgress ||
		role == RoleMeter || role == RoleScrollBar
}

// opensPopup: dropdowns, menu buttons, popovers.
func a11yOpensPopup(n *Node) bool {
	return sameClass(n, pickerDropdownClass) || sameClass(n, pickerMenubuttonClass) ||
		sameClass(n, pickerPopoverClass)
}

func a11yOwnsPopup(ctx *Context, n *Node) bool {
	if ctx == nil {
		return false
	}
	for _, p := range ctx.Popups {
		if p.Parent == n {
			return true
		}
	}
	return false
}

func a11yMaskString(m rune) string {
	if m == 0 {
		return ""
	}
	return string(m)
}

// a11yDescribe is describe: a kit node as a reader sees it.
func a11yDescribe(ctx *Context, n *Node, r *A11yNode) {
	role := n.Class.A11yRole
	*r = A11yNode{}
	r.ID = a11yKitID(n)
	r.Role = uint16(role)
	r.Min, r.Max = math.NaN(), math.NaN()
	r.X, r.Y, r.W, r.H = float32(n.X), float32(n.Y), float32(n.W), float32(n.H)
	// the name: its label, else its text (unless that is its value), else its tooltip
	name := n.Label
	if name == "" && !a11yTextRole(role) {
		name = n.Text
	}
	if name == "" && a11yTextRole(role) {
		name = n.Placeholder
	}
	desc := n.Desc
	if name == "" {
		name, desc = desc, ""
	}
	r.Name = name
	r.Description = desc
	if a11yTextRole(role) {
		var t string
		switch {
		case n.Edit != nil:
			t = n.Edit.Text
		case sameClass(n, textareaClass):
			t = TextareaText(n)
		default:
			t = n.Text
		}
		if n.Mask != 0 { // a password: what it shows
			r.Value = MaskText(t, len(t), a11yMaskString(n.Mask))
		} else {
			r.Value = t
		}
		r.Flags |= A11yEditable
	} else if role == RoleSpinButton || role == RoleSlider {
		r.Value = BKNumberDisplay(n)
	} else if n.Class.CanToText() && (role == RoleComboBox || role == RoleColorWell) {
		if s, ok := n.Class.ToText(n); ok {
			r.Value = s
		}
	}
	if a11yNumericRole(role) {
		r.Flags |= A11yNumeric
		r.Num = n.Value
		ranged := role != RoleSpinButton
		if ranged || n.Flags&NFHasMin != 0 {
			r.Min = n.Vmin
		}
		if ranged || n.Flags&NFHasMax != 0 {
			r.Max = n.Vmax
		}
		if !(r.Max > r.Min) {
			r.Min, r.Max = math.NaN(), math.NaN()
		}
		r.Step = n.Step
		if role == RoleProgress || role == RoleMeter {
			r.Flags |= A11yReadonly
		}
	}
	// states
	if !n.Enabled() {
		r.Flags |= A11yDisabled
	}
	if n.Class.Flags&ClsInteractive != 0 {
		r.Flags |= A11yFocusable | A11yClickable
	}
	if n.Class.Flags&ClsValue != 0 {
		r.Flags |= A11yContextMenu
	}
	// checkboxes, radios, and buttons that hold a value (toggles, decorators)
	if role == RoleCheckbox || role == RoleRadio || role == RoleSwitch ||
		(role == RoleButton && n.Class.Flags&ClsValue != 0) {
		r.Flags |= A11yCheckable
		if n.Value != 0 {
			r.Flags |= A11yChecked
		}
	}
	if a11yOpensPopup(n) {
		r.Flags |= A11yPopup | A11yExpandable
		if a11yOwnsPopup(ctx, n) {
			r.Flags |= A11yExpanded
		}
	}
	if sameClass(n, panelClass) {
		r.Flags |= A11yExpandable
		if n.Flags&NFCollapsed == 0 {
			r.Flags |= A11yExpanded
		}
	}
	if n.Flags&NFActiveDefault != 0 {
		r.Flags |= A11yDefault
	}
	if role == RoleListBox && n.SelMode != 0 {
		r.Flags |= A11yMultiselectable
	}
	if ctx.Focus == n {
		r.Flags |= A11yFocusable | A11yFocused
	}
}

// a11yAddKit is add_kit: a kit node, its items and its children under parent.
func a11yAddKit(a *a11yCtx, ctx *Context, n *Node, parent int, name string, named bool) int {
	var r A11yNode
	a11yDescribe(ctx, n, &r)
	if named {
		r.Name = name
	}
	r.Parent = int32(parent)
	at := a11yPush(a, &r, a11ySrc{node: n, item: -1})
	for i := 0; n.Class.CanA11yItem() && i < a11yMaxItems; i++ {
		var it A11yNode
		it.Min, it.Max = math.NaN(), math.NaN()
		if !n.Class.A11yItem(n, i, &it) {
			break
		}
		if it.Role == RoleGeneric { // separators and the like
			continue
		}
		it.ID = a11yKitID(n) | uint64(i+1)
		it.Parent = int32(at)
		if !n.Enabled() {
			it.Flags |= A11yDisabled
		}
		a11yPush(a, &it, a11ySrc{node: n, item: i})
	}
	for _, k := range n.Kids {
		a11yWalk(a, ctx, k, at)
	}
	return at
}

// a11yAddSubtree is add_subtree: the subtree holder shows, under parent.
func a11yAddSubtree(a *a11yCtx, ctx *Context, holder *Node, parent int) {
	sub := holder.a11ySub
	// a widget in it may hold a subtree too: each takes its own part of map
	base := len(a.mapn)
	need := base + sub.n
	if len(a.mapn) < need {
		a.mapn = append(a.mapn, make([]int, need-len(a.mapn))...)
	}
	a.mapn = a.mapn[:need]
	for i := 0; i < sub.n; i++ {
		h := &sub.nodes[i]
		up := parent
		if h.Parent >= 0 {
			up = a.mapn[base+int(h.Parent)]
		}
		var at int
		switch {
		case h.Widget != nil:
			// the kit widget, named as the host names it (an HTML <label>)
			at = a11yAddKit(a, ctx, h.Widget, up, h.Name, h.Name != "")
			if h.Flags&A11yFocused != 0 {
				a.nodes[at].Flags |= A11yFocusable | A11yFocused
			}
		case h.Role == RoleGeneric && h.Name == "" && h.Flags&^A11yClips == 0:
			at = up // a plain container: looked through
		default:
			r := *h // its strings copied: the host may replace the subtree
			r.ID = a11yHostID(holder, h.ID)
			r.Parent = int32(up)
			at = a11yPush(a, &r, a11ySrc{node: holder, key: h.ID, item: -1})
		}
		a.mapn[base+i] = at
	}
	a.mapn = a.mapn[:base]
}

func a11yWalk(a *a11yCtx, ctx *Context, n *Node, parent int) {
	if !n.Visible() || n.a11yHolder != nil {
		return // hidden, or shown in its holder's subtree
	}
	if n.a11ySub != nil {
		a11yAddSubtree(a, ctx, n, parent)
		return
	}
	if n.Class.A11yRole == RoleGeneric {
		for _, k := range n.Kids {
			a11yWalk(a, ctx, k, parent)
		}
		return
	}
	a11yAddKit(a, ctx, n, parent, "", false)
}

func a11yFind(a *a11yCtx, id uint64) int {
	for i := range a.nodes {
		if a.nodes[i].ID == id {
			return i
		}
	}
	return -1
}

// a11yFocusOf is focus_of: the open menu's row, else the field being edited,
// else what the host focused, else what a reader focused, else the window.
func a11yFocusOf(a *a11yCtx, ctx *Context) uint64 {
	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		row := a11yKitID(top) | uint64(top.Hot+1)
		if top.Hot >= 0 && a11yFind(a, row) >= 0 {
			return row
		}
		return a11yKitID(top)
	}
	if ctx.Focus != nil {
		return a11yKitID(ctx.Focus)
	}
	for i := range a.nodes {
		if a.nodes[i].Flags&A11yFocused != 0 {
			return a.nodes[i].ID
		}
	}
	if a.focus != nil && a11yFind(a, a11yKitID(a.focus)) >= 0 {
		return a11yKitID(a.focus)
	}
	return a11yRootID
}

func a11yBuild(a *a11yCtx, ctx *Context, title string) {
	a.nodes = a.nodes[:0]
	a.src = a.src[:0]
	root := A11yNode{
		ID: a11yRootID, Parent: -1, Role: RoleWindow,
		W: float32(ctx.WinW), H: float32(ctx.WinH),
	}
	root.Min, root.Max = math.NaN(), math.NaN()
	if title != "" {
		root.Name = title
	} else {
		root.Name = a.title
	}
	a11yPush(a, &root, a11ySrc{item: -1})
	a.mapn = a.mapn[:0]
	if ctx.Header != nil {
		a11yWalk(a, ctx, ctx.Header, 0)
	}
	if ctx.Root != nil {
		a11yWalk(a, ctx, ctx.Root, 0)
	}
	for _, p := range ctx.Popups {
		a11yWalk(a, ctx, p, 0)
	}
	a.focusID = a11yFocusOf(a, ctx)
}

// -- requests ---------------------------------------------------------

// a11yKitDo is kit_do: a request on a kit node (item -1) or one of its items.
func a11yKitDo(a *a11yCtx, ctx *Context, n *Node, item int, q *A11yRequest) bool {
	if !n.Enabled() && q.Action != A11yFocus {
		return false
	}
	if n.Class.CanA11yDo() && n.Class.A11yDo(n, item, q.Action) != 0 {
		return true
	}
	if item >= 0 {
		return false
	}
	cx, cy := n.X+n.W/2, n.Y+n.H/2
	role := n.Class.A11yRole
	switch q.Action {
	case A11yExpand:
		if a11yOpensPopup(n) && a11yOwnsPopup(ctx, n) {
			return true
		}
		fallthrough // opening is its default action
	case A11yClick:
		// what Return does to it, as for a keyboard user; else a click on its middle
		e := InputEvent{X: cx, Y: cy, Lx: cx - n.X, Ly: cy - n.Y, Text: "", Keysym: "Return", Inside: true}
		if NodeKey(n, &e) {
			return true
		}
		if n.Class.Flags&ClsInteractive != 0 {
			ctx.Press(cx, cy, 0)
			ctx.Release(cx, cy, 0)
			return true
		}
		return false
	case A11yCollapse:
		if a11yOwnsPopup(ctx, n) {
			ctx.ClosePopups()
			return true
		}
		return false
	case A11yFocus:
		a.focus = n
		if a11yTextRole(role) || role == RoleSpinButton {
			ctx.FocusNode(n)
		}
		return true
	case A11ySetValue:
		if ctx.Focus == n {
			ctx.endEdit(false) // the value is the reader's, not what was being typed
		}
		if q.Text != nil {
			if sameClass(n, textareaClass) {
				return TextareaSetText(n, *q.Text)
			}
			if n.Class.CanFromText() {
				return n.Class.FromText(n, *q.Text)
			}
			return false
		}
		if n.Class.Flags&ClsValue != 0 && math.IsNaN(q.Num) == false && math.IsInf(q.Num, 0) == false {
			n.SetValue(q.Num)
			return true
		}
		return false
	case A11yIncrement, A11yDecrement:
		if n.Class.CanStep() {
			dir := 1
			if q.Action == A11yDecrement {
				dir = -1
			}
			n.Class.Step(n, dir)
			return true
		}
		return false
	case A11yContextMenuShow:
		return ctx.ContextMenu(cx, cy, 0) != 0
	}
	return false
}

// -- subtree validation -----------------------------------------------

// a11yValidate is bui_a11y_validate for a subtree: ids, parents, roles, flags,
// UTF-8. Widgets are checked by A11ySetSubtree (they need the tree).
func a11yValidate(nodes []A11yNode) bool {
	ids := make(map[uint64]struct{}, len(nodes))
	for i := range nodes {
		if nodes[i].ID == 0 {
			return false
		}
		if _, dup := ids[nodes[i].ID]; dup {
			return false
		}
		ids[nodes[i].ID] = struct{}{}
		p := nodes[i].Parent
		if p != -1 && (p < 0 || int(p) >= i) {
			return false
		}
		if int(nodes[i].Role) >= RoleCount {
			return false
		}
		if !a11yFlagsValid(nodes[i].Flags) {
			return false
		}
		if !utf8.ValidString(nodes[i].Name) || !utf8.ValidString(nodes[i].Description) ||
			!utf8.ValidString(nodes[i].Value) {
			return false
		}
	}
	return true
}

func a11yLacks(f, state, ability uint32) bool { return f&state != 0 && f&ability == 0 }

func a11yFlagsValid(f uint32) bool {
	if f&^uint32(A11yFlagsAll) != 0 {
		return false
	}
	return !a11yLacks(f, A11yChecked|A11yMixed, A11yCheckable) &&
		f&(A11yChecked|A11yMixed) != A11yChecked|A11yMixed &&
		!a11yLacks(f, A11yExpanded, A11yExpandable) &&
		!a11yLacks(f, A11ySelected, A11ySelectable) &&
		!a11yLacks(f, A11yFocused, A11yFocusable) &&
		f&(A11yLivePolite|A11yLiveAssertive) != A11yLivePolite|A11yLiveAssertive
}

func a11yAround(w, holder *Node) bool {
	for p := holder; p != nil; p = p.Parent {
		if p == w {
			return true
		}
	}
	return false
}

func a11yTop(n *Node) *Node {
	for n.Parent != nil {
		n = n.Parent
	}
	return n
}

func a11ySubRelease(holder *Node) {
	sub := holder.a11ySub
	if sub == nil {
		return
	}
	for i := range sub.nodes {
		if w := sub.nodes[i].Widget; w != nil && w.a11yHolder == holder {
			w.a11yHolder = nil
		}
	}
	holder.a11ySub = nil
}

// -- kit internals ----------------------------------------------------

func a11yNodeFree(n *Node) {
	a11ySubRelease(n)
	holder := n.a11yHolder
	if holder != nil && holder.a11ySub != nil { // its holder's subtree no longer shows it
		for i := range holder.a11ySub.nodes {
			if holder.a11ySub.nodes[i].Widget == n {
				holder.a11ySub.nodes[i].Widget = nil
			}
		}
	}
	n.a11yHolder = nil
}

func a11yCtxFree(ctx *Context) {
	// holders and widgets must not keep a stale holder after the context goes,
	// even when the reader never built its tree
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		a11yNodeFree(n)
		for _, k := range n.Kids {
			walk(k)
		}
	}
	walk(ctx.Root)
	walk(ctx.Header)
	a := ctx.a11y
	if a == nil {
		return
	}
	a.nodes, a.src, a.mapn = nil, nil, nil
	a.focus = nil
	ctx.a11y = nil
}

func a11yForget(ctx *Context, subtree *Node) {
	a := ctx.a11y
	if a != nil && a.focus != nil && a.focus.IsWithin(subtree) {
		a.focus = nil
	}
}

// -- class hooks ------------------------------------------------------

// Panel: a reader opens or closes it (clicking its header toggles).
func a11yPanelDo(n *Node, item, action int) int {
	switch action {
	case A11yExpand, A11yCollapse:
		panelSetOpen(n, action == A11yExpand)
		return 1
	case A11yClick:
		panelSetOpen(n, n.Flags&NFCollapsed != 0)
		return 1
	}
	return 0
}

// Tabs: the tabs as items, and a reader picking one.
func a11yTabsItem(n *Node, i int, r *A11yNode) bool {
	if i >= len(n.Items.V) {
		return false
	}
	tx, tw := nodeRD(n).tabGeom(n, i)
	r.Role = RoleTab
	r.Name = n.Items.V[i]
	r.Flags = A11ySelectable | A11yClickable
	if i == n.Current {
		r.Flags |= A11ySelected
	}
	r.X, r.Y, r.W, r.H = float32(tx), float32(n.Y), float32(tw), float32(tabH())
	return true
}

func a11yTabsDo(n *Node, item, action int) int {
	if item < 0 || action != A11yClick {
		return 0
	}
	tabsSelect(n, item)
	return 1
}

// Enum: the segments as radio buttons, and a reader picking one.
func a11yEnumItem(n *Node, i int, r *A11yNode) bool {
	if i >= len(n.Items.V) {
		return false
	}
	s := nodeRD(n).pickerEnumSegment(n, i)
	r.Role = RoleRadio
	r.Name = n.Items.V[i]
	r.Flags = A11yCheckable | A11yClickable
	if int(n.Value) == i {
		r.Flags |= A11yChecked
	}
	r.X, r.Y, r.W, r.H = float32(s.Xmin), float32(s.Ymin), float32(s.W()), float32(s.H())
	return true
}

func a11yEnumDo(n *Node, item, action int) int {
	if item < 0 || action != A11yClick {
		return 0
	}
	n.SetValue(float64(item))
	return 1
}

// Row views: the rows in view, as options of a list box or items of a tree.
func a11yRowItem(n *Node, i int, r *A11yNode) bool {
	ops := rowOpsOf(n)
	row := n.Scroll + i
	if i >= rvVisible(n) || row >= ops.count(n) {
		return false
	}
	if sameClass(n, treeClass) {
		r.Role = RoleTreeItem
	} else {
		r.Role = RoleListBoxOption
	}
	r.Name = ops.text(n, row)
	r.Flags = A11ySelectable | A11yClickable
	if rvSelectedRow(n, row, ops.selected(n)) {
		r.Flags |= A11ySelected
	}
	r.X = float32(n.X)
	r.Y = float32(rvRowY(n, row))
	r.W = float32(n.W - rvBarW(n))
	r.H = float32(rvRowH(n))
	return true
}

func a11yRowDo(n *Node, item, action int) int {
	if item < 0 || action != A11yClick {
		return 0
	}
	rvClickSelect(n, n.Scroll+item, &InputEvent{})
	return 1
}

// Menu: the rows as menu items, and a reader picking or focusing one.
func a11yMenuItem(n *Node, i int, r *A11yNode) bool {
	items := menuItems(n)
	if i >= len(items) {
		return false
	}
	it := &items[i]
	if menuSpecIsSep(it) {
		return true // generic: not shown
	}
	r.Role = RoleMenuItem
	if it.Checked >= 0 {
		r.Role = RoleMenuItemCheckbox
	}
	r.Name = it.Text
	r.Description = it.Shortcut
	r.Flags = A11yClickable | A11yFocusable
	if it.Enabled == 0 {
		r.Flags |= A11yDisabled
	}
	if it.Checked >= 0 {
		r.Flags |= A11yCheckable
		if it.Checked != 0 {
			r.Flags |= A11yChecked
		}
	}
	if len(it.Sub) > 0 {
		r.Flags |= A11yPopup | A11yExpandable
		if menuChildRow(n) == i {
			r.Flags |= A11yExpanded
		}
	}
	rr := MenuRowRect(n, i)
	r.X, r.Y, r.W, r.H = float32(rr.Xmin), float32(rr.Ymin), float32(rr.W()), float32(rr.H())
	return true
}

func a11yMenuDo(n *Node, item, action int) int {
	if item < 0 {
		return 0
	}
	if action == A11yClick || action == A11yExpand {
		menuPick(n, item)
		return 1
	}
	if action == A11yFocus {
		n.Hot = item
		invalidate(n)
		return 1
	}
	return 0
}
