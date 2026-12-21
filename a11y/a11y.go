// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import (
	"cmp"
	"math"
	"slices"
	"sync"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
)

// shared: accessibility hooks locate each tree by its owning context.
var trees sync.Map

func peek(ctx *rasm.Context) *a11yCtx {
	v, _ := trees.Load(ctx)
	a, _ := v.(*a11yCtx)

	return a
}

// a11ySrc identifies the widget or host entry behind a tree node.
type a11ySrc struct {
	node *rasm.Base // the toolkit node, or the node holding the host's subtree
	key  uint64     // the host's key; 0: not a host node
	item int
}

// a11yCtx tracks a context's accessibility tree and reader state.
type a11yCtx struct {
	itemPages map[*rasm.Base][]uint64
	nodes     []rasm.A11yNode // the last tree, its root first
	src       []a11ySrc
	mapn      []int // while subtrees are added: their node index -> tree index
	title     string
	focus     *rasm.Base // a Rasm node a reader focused
	focusID   uint64     // the tree's focus
	read      bool       // a reader asked: hosts keep their subtrees
	off       bool       // the host turned the reader off
	dirty     bool       // changed since the tree last went out
}

// Supported always reports tree support, regardless of the host's accessibility bridge.
func Supported() bool {
	return true
}

// Wanted reports whether a reader has requested the node's context tree.
func Wanted(node *rasm.Base) bool {
	if node == nil {
		return false
	}

	ctx := node.Ctx()
	a := peek(ctx)

	return a != nil && a.read && !a.off
}

// SetWanted notifies the root with EvA11yTree on attachment or disables Tree on detachment.
func SetWanted(ctx *rasm.Context, wanted bool) {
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

// SetTitle sets the root name used when Tree receives an empty title.
func SetTitle(ctx *rasm.Context, title string) {
	if ctx == nil {
		return
	}

	a := a11yState(ctx)
	if a.title != title {
		a.title = title
		a.dirty = true
	}
}

// Publish builds the tree and sends it to the context's bridge, if any.
func Publish(ctx *rasm.Context, title string) {
	if ctx == nil || ctx.A11y == nil {
		return
	}

	nodes, focus := Tree(ctx, title)
	if len(nodes) == 0 {
		return
	}

	ctx.A11y(nodes, focus)
}

// Tree returns root-first nodes valid until the next call and the focused ID, or nil and zero when disabled.
func Tree(ctx *rasm.Context, title string) (nodes []rasm.A11yNode, focus uint64) {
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

// SetSubtree copies nodes to replace the widget's children in the tree; nil restores them.
func SetSubtree(widget rasm.Widget, nodes []rasm.A11yNode) bool {
	node := rasm.BaseOf(widget)
	if node == nil || !a11yValidate(nodes) {
		return false
	}

	for i := range nodes {
		w := nodes[i].Widget
		if w == nil {
			continue
		}

		if a11yAround(w, node) || a11yTop(w) != a11yTop(node) ||
			(w.A11yHolder != nil && w.A11yHolder != node) {
			return false
		}
	}

	a11ySubRelease(node)

	if len(nodes) > 0 {
		sub := &rasm.A11ySub{Nodes: slices.Clone(nodes)}
		for i := range sub.Nodes {
			if w := sub.Nodes[i].Widget; w != nil {
				w.A11yHolder = node
			}
		}

		node.A11ySub = sub
	}

	if ctx := node.Ctx(); ctx != nil && peek(ctx) != nil {
		peek(ctx).dirty = true
		ctx.Request()
	}

	return true
}

// Action reports whether the target handled the reader's request.
func Action(ctx *rasm.Context, req *rasm.A11yRequest) bool {
	if ctx == nil || req == nil || req.Action < 0 || req.Action >= rasm.A11yActionCount {
		return false
	}

	a := a11yState(ctx)
	if a.off {
		return false // the reader is turned off: Tree offers nothing to act on
	}

	a11yBuild(a, ctx, "") // this frame's nodes: the last tree's may be gone

	i := a11yFind(a, req.ID)
	if i < 0 {
		return false
	}

	if a.nodes[i].Flags&rasm.A11yDisabled != 0 && req.Action != rasm.A11yFocus {
		return false
	}

	src := a.src[i]
	done := false

	if src.key != 0 {
		// the host's node: the host does it
		q := *req

		q.ID = src.key
		rasm.Emit(src.node, rasm.EvA11yAction, &q, float64(req.Action), 0)

		done = true
	} else if src.node != nil {
		done = a11yNodeDo(a, ctx, src.node, src.item, req)
	}

	if done {
		a.dirty = true

		ctx.Request()
	}

	return done
}

// -- ids --------------------------------------------------------------

const (
	a11yHostBit = uint64(1) << 63
	a11yRootID  = uint64(1)
)

func a11yNodeID(n *rasm.Base) uint64 {
	if n.A11yID == 0 { // a node built without NewNode still gets an id
		n.A11yID = rasm.NewA11yID()
	}

	return n.A11yID << 16
}

// A separate creation ID for each overflow page keeps row IDs stable and disjoint.
func (a *a11yCtx) itemID(n *rasm.Base, index int) uint64 {
	const pageSize = 1<<16 - 1

	page := index / pageSize

	if page == 0 {
		return a11yNodeID(n) | uint64(index+1)
	}

	if a.itemPages == nil {
		a.itemPages = make(map[*rasm.Base][]uint64)
	}

	for len(a.itemPages[n]) < page {
		a.itemPages[n] = append(a.itemPages[n], rasm.NewA11yID()<<16)
	}

	return a.itemPages[n][page-1] | uint64(index%pageSize+1)
}

func a11yHostID(holder *rasm.Base, key uint64) uint64 {
	z := key ^ a11yNodeID(holder) // splitmix64

	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb

	return (z ^ (z >> 31)) | a11yHostBit
}

// -- building ---------------------------------------------------------

func a11yState(ctx *rasm.Context) *a11yCtx {
	a := peek(ctx)
	if a == nil {
		a = &a11yCtx{}
		trees.Store(ctx, a)
		ctx.OnFree(func() { trees.Delete(ctx) })
	}

	return a
}

func a11yRead(a *a11yCtx, ctx *rasm.Context) {
	if !a.read {
		a.read = true

		if ctx.Root != nil {
			rasm.Emit(ctx.Root, rasm.EvA11yTree, nil, 0, 0)
		}
	}
}

func a11yPush(a *a11yCtx, node *rasm.A11yNode, src a11ySrc) int {
	a.nodes = append(a.nodes, *node)
	a.src = append(a.src, src)

	return len(a.nodes) - 1
}

func a11yTextRole(role int) bool {
	return role == rasm.RoleTextInput || role == rasm.RoleMultilineTextInput ||
		role == rasm.RoleSearchInput || role == rasm.RolePasswordInput
}

func a11yNumericRole(role int) bool {
	return role == rasm.RoleSpinButton || role == rasm.RoleSlider || role == rasm.RoleProgress ||
		role == rasm.RoleMeter || role == rasm.RoleScrollBar
}

// opensPopup: dropdowns, menu buttons, popovers.
func a11yOpensPopup(n *rasm.Base) bool {
	return n.Has(rasm.CapPopupOwner)
}

func a11yOwnsPopup(ctx *rasm.Context, n *rasm.Base) bool {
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

// a11yDescribe describes a widget to a screen reader.
func a11yDescribe(ctx *rasm.Context, n *rasm.Base) rasm.A11yNode {
	role := n.Meta.A11yRole

	var r rasm.A11yNode

	r.ID = a11yNodeID(n)
	r.Role = uint16(role)
	r.Min, r.Max = math.NaN(), math.NaN()
	r.X, r.Y, r.W, r.H = float32(n.X), float32(n.Y), float32(n.W), float32(n.H)

	var label, text string

	if c, ok := n.Widget.(interface{ LabelValue() string }); ok {
		label = c.LabelValue()
	}

	if c, ok := n.Widget.(interface{ DisplayText() string }); ok {
		text = c.DisplayText()
	}

	if a11yTextRole(role) {
		setTextState(&r, n, label, text)
	} else {
		r.Name = cmp.Or(label, text)
		r.Value = a11yValue(n, role)
	}

	if r.Name == "" {
		r.Name = n.Desc
	} else {
		r.Description = n.Desc
	}

	if a11yNumericRole(role) {
		setNumericState(&r, n, role)
	}

	r.Flags |= a11yStates(ctx, n, role)

	return r
}

func setTextState(r *rasm.A11yNode, n *rasm.Base, label, text string) {
	r.Flags |= rasm.A11yEditable

	r.Name = label
	r.Value = a11yText(n, text)

	if field, ok := n.Widget.(interface{ InputStyle() (string, rune) }); ok {
		placeholder, mask := field.InputStyle()

		r.Name = cmp.Or(label, placeholder)

		if mask != 0 {
			r.Value = rasm.MaskText(r.Value, len(r.Value), string(mask))
		}
	}
}

func setNumericState(r *rasm.A11yNode, n *rasm.Base, role int) {
	value, ok := n.Widget.(interface {
		ScalarValue() float64
		Bounds() (float64, float64, float64, bool, bool)
	})
	if !ok {
		return
	}

	r.Flags |= rasm.A11yNumeric

	r.Num = value.ScalarValue()

	lo, hi, step, hasMin, hasMax := value.Bounds()
	ranged := role != rasm.RoleSpinButton

	if ranged || hasMin {
		r.Min = lo
	}

	if ranged || hasMax {
		r.Max = hi
	}

	if !(r.Max > r.Min) {
		r.Min, r.Max = math.NaN(), math.NaN()
	}

	r.Step = step
	if role == rasm.RoleProgress || role == rasm.RoleMeter {
		r.Flags |= rasm.A11yReadonly
	}
}

func a11yText(n *rasm.Base, text string) string {
	if editor, ok := n.Widget.(interface{ ActiveEdit() *rasm.TextEdit }); ok {
		if edit := editor.ActiveEdit(); edit != nil {
			return edit.Text
		}
	}

	if n.Meta.Has(rasm.CapMultilineInput) {
		if getter, ok := n.Widget.(interface{ TextValue() string }); ok {
			return getter.TextValue()
		}

		return ""
	}

	return text
}

func a11yValue(n *rasm.Base, role int) string {
	if role == rasm.RoleSpinButton || role == rasm.RoleSlider {
		if getter, ok := n.Widget.(interface{ Display() string }); ok {
			return getter.Display()
		}

		return ""
	}

	if provider, ok := n.Widget.(rasm.TextProvider); ok && (role == rasm.RoleComboBox || role == rasm.RoleColorWell) {
		if s, ok := provider.ToText(); ok {
			return s
		}
	}

	return ""
}

func a11yStates(ctx *rasm.Context, n *rasm.Base, role int) uint32 {
	var flags uint32

	if !n.Enabled() {
		flags |= rasm.A11yDisabled
	}

	if n.Meta.Flags&rasm.ClsInteractive != 0 {
		flags |= rasm.A11yFocusable | rasm.A11yClickable
	}

	if n.Meta.Flags&rasm.ClsValue != 0 {
		flags |= rasm.A11yContextMenu
	}

	// checkboxes, radios, and buttons that hold a value (toggles, decorators)
	toggle := role == rasm.RoleButton && n.Meta.Flags&rasm.ClsValue != 0
	if role == rasm.RoleCheckbox || role == rasm.RoleRadio || role == rasm.RoleSwitch || toggle {
		flags |= rasm.A11yCheckable
		if s, ok := n.Widget.(interface{ ScalarValue() float64 }); ok && s.ScalarValue() != 0 {
			flags |= rasm.A11yChecked
		}
	}

	if a11yOpensPopup(n) {
		flags |= rasm.A11yPopup | rasm.A11yExpandable
		if a11yOwnsPopup(ctx, n) {
			flags |= rasm.A11yExpanded
		}
	}

	if n.Meta.Flags&rasm.ClsCollapsible != 0 {
		flags |= rasm.A11yExpandable
		if d, ok := n.Widget.(interface{ IsCollapsed() bool }); !ok || !d.IsCollapsed() {
			flags |= rasm.A11yExpanded
		}
	}

	if button, ok := n.Widget.(interface{ IsActiveDefault() bool }); ok && button.IsActiveDefault() {
		flags |= rasm.A11yDefault
	}

	if list, ok := n.Widget.(interface{ SelectionMode() int }); ok && role == rasm.RoleListBox &&
		list.SelectionMode() != 0 {
		flags |= rasm.A11yMultiselectable
	}

	if ctx.Focus == n {
		flags |= rasm.A11yFocusable | rasm.A11yFocused
	}

	return flags
}

// a11yAddKit appends the widget, its items and its children under parent.
func a11yAddKit(a *a11yCtx, ctx *rasm.Context, n *rasm.Base, parent int, name string, named bool) int {
	r := a11yDescribe(ctx, n)
	if named {
		r.Name = name
	}

	r.Parent = int32(parent)

	at := a11yPush(a, &r, a11ySrc{node: n, item: -1})

	items, hasItems := n.Widget.(rasm.AccessibleItems)
	for i := 0; hasItems; i++ {
		var it rasm.A11yNode

		it.Min, it.Max = math.NaN(), math.NaN()

		if !items.A11yItem(i, &it) {
			break
		}

		if it.Role == rasm.RoleGeneric { // separators and the like
			continue
		}

		it.ID = a.itemID(n, i)
		it.Parent = int32(at)

		if !n.Enabled() {
			it.Flags |= rasm.A11yDisabled
		}

		a11yPush(a, &it, a11ySrc{node: n, item: i})
	}

	for _, k := range n.Kids {
		a11yWalk(a, ctx, k, at)
	}

	return at
}

// a11yAddSubtree appends the holder's visible subtree under parent.
func a11yAddSubtree(a *a11yCtx, ctx *rasm.Context, holder *rasm.Base, parent int) {
	sub := holder.A11ySub.Nodes
	// a widget in it may hold a subtree too: each takes its own part of map
	base := len(a.mapn)
	need := base + len(sub)

	if len(a.mapn) < need {
		a.mapn = append(a.mapn, make([]int, need-len(a.mapn))...)
	}

	a.mapn = a.mapn[:need]

	for i := range sub {
		h := &sub[i]
		up := parent

		if h.Parent >= 0 {
			up = a.mapn[base+int(h.Parent)]
		}

		var at int

		switch {
		case h.Widget != nil:
			// the toolkit widget, named as the host names it (an HTML <label>)
			at = a11yAddKit(a, ctx, h.Widget, up, h.Name, h.Name != "")
			if h.Flags&rasm.A11yFocused != 0 {
				a.nodes[at].Flags |= rasm.A11yFocusable | rasm.A11yFocused
			}
		case h.Role == rasm.RoleGeneric && h.Name == "" && h.Flags&^rasm.A11yClips == 0:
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

func a11yWalk(a *a11yCtx, ctx *rasm.Context, n *rasm.Base, parent int) {
	if !n.Visible() || n.A11yHolder != nil {
		return // hidden, or shown in its holder's subtree
	}

	if n.A11ySub != nil {
		a11yAddSubtree(a, ctx, n, parent)

		return
	}

	if n.Meta.A11yRole == rasm.RoleGeneric {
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

// Focus priority: menu row, active edit, host focus, reader focus, then window.
func a11yFocusOf(a *a11yCtx, ctx *rasm.Context) uint64 {
	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		h, ok := top.Widget.(interface{ HoveredIndex() int })

		if !ok {
			return a11yNodeID(top)
		}

		hot := h.HoveredIndex()
		for i, src := range a.src {
			if hot >= 0 && src.node == top && src.item == hot {
				return a.nodes[i].ID
			}
		}

		return a11yNodeID(top)
	}

	if ctx.Focus != nil {
		return a11yNodeID(ctx.Focus)
	}

	for i := range a.nodes {
		if a.nodes[i].Flags&rasm.A11yFocused != 0 {
			return a.nodes[i].ID
		}
	}

	if a.focus != nil && a11yFind(a, a11yNodeID(a.focus)) >= 0 {
		return a11yNodeID(a.focus)
	}

	return a11yRootID
}

func a11yBuild(a *a11yCtx, ctx *rasm.Context, title string) {
	a.nodes = a.nodes[:0]
	a.src = a.src[:0]

	root := rasm.A11yNode{
		ID: a11yRootID, Parent: -1, Role: rasm.RoleWindow,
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
	if header := ctx.Header(); header != nil {
		a11yWalk(a, ctx, header, 0)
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

// Item -1 targets the widget itself.
func a11yNodeDo(a *a11yCtx, ctx *rasm.Context, n *rasm.Base, item int, q *rasm.A11yRequest) bool {
	if !n.Enabled() && q.Action != rasm.A11yFocus {
		return false
	}

	if actions, ok := n.Widget.(rasm.AccessibleActions); ok && actions.A11yDo(item, q.Action) != 0 {
		return true
	}

	if item >= 0 {
		return false
	}

	cx, cy := n.X+n.W/2, n.Y+n.H/2
	role := n.Meta.A11yRole

	switch q.Action {
	case rasm.A11yExpand:
		if a11yOpensPopup(n) && a11yOwnsPopup(ctx, n) {
			return true
		}

		fallthrough // opening is its default action
	case rasm.A11yClick:
		return a11yActivate(ctx, n, cx, cy)
	case rasm.A11yCollapse:
		if a11yOwnsPopup(ctx, n) {
			ctx.ClosePopups()

			return true
		}

		return false
	case rasm.A11yFocus:
		a.focus = n
		if a11yTextRole(role) || role == rasm.RoleSpinButton {
			ctx.FocusNode(n)
		}

		return true
	case rasm.A11ySetValue:
		return a11ySetValue(ctx, n, q)
	case rasm.A11yIncrement, rasm.A11yDecrement:
		if stepper, ok := n.Widget.(rasm.Stepper); ok {
			dir := 1
			if q.Action == rasm.A11yDecrement {
				dir = -1
			}

			stepper.StepBy(dir)

			return true
		}

		return false
	case rasm.A11yContextMenuShow:
		return ctx.ContextMenu(cx, cy, 0) != 0
	}

	return false
}

func a11yActivate(ctx *rasm.Context, n *rasm.Base, cx, cy int) bool {
	// what Return does to it, as for a keyboard user; else a click on its middle
	e := rasm.InputEvent{X: cx, Y: cy, Lx: cx - n.X, Ly: cy - n.Y, Text: "", Keysym: "Return", Inside: true}
	if rasm.NodeKey(n, &e) {
		return true
	}

	if n.Meta.Flags&rasm.ClsInteractive != 0 {
		ctx.Press(cx, cy, 0)
		ctx.Release(cx, cy, 0)

		return true
	}

	return false
}

func a11ySetValue(ctx *rasm.Context, n *rasm.Base, q *rasm.A11yRequest) bool {
	if ctx.Focus == n {
		ctx.EndEdit(false) // the value is the reader's, not what was being typed
	}

	if q.Text != nil {
		if setter, ok := n.Widget.(interface{ SetTextValue(string) }); n.Meta.Has(rasm.CapMultilineInput) && ok {
			setter.SetTextValue(*q.Text)

			return true
		}

		if parser, ok := n.Widget.(rasm.TextParser); ok {
			return parser.FromText(*q.Text)
		}

		return false
	}

	value, ok := n.Widget.(interface{ SetValue(float64) })
	if ok && n.Meta.Flags&rasm.ClsValue != 0 && !math.IsNaN(q.Num) && !math.IsInf(q.Num, 0) {
		value.SetValue(q.Num)

		return true
	}

	return false
}

// -- subtree validation -----------------------------------------------

// Validate IDs, parents, roles, flags and UTF-8 here; SetSubtree checks widgets against the tree.
func a11yValidate(nodes []rasm.A11yNode) bool {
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

		if int(nodes[i].Role) >= rasm.RoleCount {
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

func a11yLacks(f, state, ability uint32) bool {
	return f&state != 0 && f&ability == 0
}

func a11yFlagsValid(f uint32) bool {
	if f&^uint32(rasm.A11yFlagsAll) != 0 {
		return false
	}

	return !a11yLacks(f, rasm.A11yChecked|rasm.A11yMixed, rasm.A11yCheckable) &&
		f&(rasm.A11yChecked|rasm.A11yMixed) != rasm.A11yChecked|rasm.A11yMixed &&
		!a11yLacks(f, rasm.A11yExpanded, rasm.A11yExpandable) &&
		!a11yLacks(f, rasm.A11ySelected, rasm.A11ySelectable) &&
		!a11yLacks(f, rasm.A11yFocused, rasm.A11yFocusable) &&
		f&(rasm.A11yLivePolite|rasm.A11yLiveAssertive) != rasm.A11yLivePolite|rasm.A11yLiveAssertive
}

func a11yAround(w, holder *rasm.Base) bool {
	for p := holder; p != nil; p = p.Parent {
		if p == w {
			return true
		}
	}

	return false
}

func a11yTop(n *rasm.Base) *rasm.Base {
	for n.Parent != nil {
		n = n.Parent
	}

	return n
}

func a11ySubRelease(holder *rasm.Base) {
	sub := holder.A11ySub
	if sub == nil {
		return
	}

	for i := range sub.Nodes {
		if w := sub.Nodes[i].Widget; w != nil && w.A11yHolder == holder {
			w.A11yHolder = nil
		}
	}

	holder.A11ySub = nil
}

// -- rasm internals ----------------------------------------------------

func a11yNodeFree(n *rasm.Base) {
	a11ySubRelease(n)

	holder := n.A11yHolder
	if holder != nil && holder.A11ySub != nil {
		nodes := holder.A11ySub.Nodes
		for i := range nodes {
			if nodes[i].Widget == n {
				nodes[i].Widget = nil
			}
		}
	}

	n.A11yHolder = nil
}

func a11yCtxFree(ctx *rasm.Context) {
	// holders and widgets must not keep a stale holder after the context goes,
	// even when the reader never built its tree
	var walk func(*rasm.Base)

	walk = func(n *rasm.Base) {
		if n == nil {
			return
		}

		a11yNodeFree(n)

		for _, k := range n.Kids {
			walk(k)
		}
	}
	walk(ctx.Root)
	walk(ctx.Header())
}

func a11yForget(ctx *rasm.Context, subtree *rasm.Base) {
	a := peek(ctx)
	if a == nil {
		return
	}

	for n := range a.itemPages {
		if n.IsWithin(subtree) {
			delete(a.itemPages, n)
		}
	}

	if a.focus != nil && a.focus.IsWithin(subtree) {
		a.focus = nil
	}
}

func hooks() rasm.A11yHooks {
	return rasm.A11yHooks{
		NodeFree: a11yNodeFree,
		CtxFree:  a11yCtxFree,
		Forget:   a11yForget,
		Publish:  Publish,
	}
}

// Install configures the standard hooks if no hooks are already installed.
// It reports whether this call installed them.
func Install() bool {
	return rasm.SetA11yHooks(hooks())
}
