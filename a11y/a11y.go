// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import (
	"cmp"
	"iter"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
)

// a11ySrc identifies the widget or host entry behind a tree node.
type a11ySrc struct {
	node Source // the toolkit node, or the node holding the host's subtree
	item int
}

// a11yCtx tracks a context's accessibility tree and reader state.
type a11yCtx struct {
	rootID  ID
	nodes   []Node // the last tree, its root first
	src     []a11ySrc
	mapn    []int // while subtrees are added: their node index -> tree index
	seen    map[*Links]bool
	title   string
	focus   Source // a Rasm node a reader focused
	focusID ID     // the tree's focus
	read    bool   // a reader asked: hosts keep their subtrees
	off     bool   // the host turned the reader off
}

// Supported always reports tree support, regardless of the host's accessibility bridge.
func Supported() bool {
	return true
}

// Wanted reports whether a reader has requested the node's context tree.
func Wanted(node Source) bool {
	if sourceLinks(node) == nil {
		return false
	}

	ctx := node.A11yContext()
	a := peek(ctx)

	return a != nil && a.read && !a.off
}

// SetWanted notifies the root with EvA11yTree on attachment or disables Tree on detachment.
func SetWanted(ctx Context, wanted bool) {
	if state(ctx) == nil {
		return
	}

	a := a11yState(ctx)

	a.off = !wanted

	if wanted {
		a11yRead(a, ctx)
	} else {
		a.read = false
		a.focus = nil
		a.focusID = ID{}

		if len(a.seen) == 0 {
			a.nodes = slices.Delete(a.nodes, 0, len(a.nodes))
			a.src = slices.Delete(a.src, 0, len(a.src))
		}
	}
}

// SetTitle sets the root name used when Tree receives an empty title.
func SetTitle(ctx Context, title string) {
	if state(ctx) == nil {
		return
	}

	a := a11yState(ctx)

	a.title = title
}

// Publish builds the tree and sends it to the context's bridge, if any.
func Publish(ctx Context, title string) {
	s := state(ctx)
	if s == nil || s.Publisher == nil {
		return
	}

	nodes, focus := Tree(ctx, title)
	a := s.reader

	if len(nodes) == 0 || s.Publisher == nil || a == nil {
		return
	}

	if len(a.seen) != 0 {
		s.Publisher(nodes, focus)

		return
	}

	// Keep the borrowed snapshot out of nested builds until the bridge returns.
	a.nodes = nil
	s.Publisher(nodes, focus)

	if a.nodes == nil && len(a.src) > 0 {
		a.nodes = nodes
	}
}

// Tree returns root-first nodes valid until the next call and the focused ID, or nil and zero when disabled.
func Tree(ctx Context, title string) (nodes []Node, focus ID) {
	if state(ctx) == nil {
		return nil, ID{}
	}

	a := a11yState(ctx)
	if a.off {
		return nil, ID{}
	}

	a11yRead(a, ctx)

	if a.off {
		return nil, ID{}
	}

	a = a11yBuild(a, ctx, title)

	return a.nodes, a.focusID
}

// SetSubtree copies nodes to replace the widget's children in the tree; nil restores them.
func SetSubtree(node Source, nodes []Node) bool {
	links := sourceLinks(node)
	if links == nil || !a11yValidate(nodes) {
		return false
	}

	sub := slices.Clone(nodes)
	seen := make(map[*Links]bool)

	for i := range sub {
		w := sub[i].Widget
		child := sourceLinks(w)

		if child == nil {
			sub[i].Widget = nil

			continue
		}

		heldElsewhere := child.Holder != nil && child.Holder.A11yLinks() != links
		if seen[child] || heldElsewhere || within(node, w) || a11yTop(w) != a11yTop(node) {
			return false
		}

		seen[child] = true
	}

	links.Clear()

	if len(sub) > 0 {
		for i := range sub {
			if w := sub[i].Widget; w != nil {
				w.A11yLinks().Holder = node
			}
		}

		links.Nodes = sub
	}

	ctx := node.A11yContext()
	if a := peek(ctx); a != nil {
		ctx.Request()
	}

	return true
}

// Action reports whether the target handled the reader's request.
func Action(ctx Context, req *Request) bool {
	if state(ctx) == nil || req == nil || req.Action < 0 || req.Action >= ActionCount {
		return false
	}

	a := a11yState(ctx)
	if a.off {
		return false // the reader is turned off: Tree offers nothing to act on
	}

	built := a11yBuild(a, ctx, "") // this frame's nodes: the last tree's may be gone

	i := a11yFind(built, req.ID)
	if i < 0 {
		return false
	}

	if built.nodes[i].Flags&Disabled != 0 && req.Action != Focus {
		return false
	}

	src := built.src[i]
	if src.node != nil && !a11yInLayers(ctx, src.node) {
		return false
	}

	done := false

	if req.ID.Key != 0 {
		// the host's node: the host does it
		q := *req

		q.ID = ID{Key: req.ID.Key}
		src.node.A11yRequest(&q)

		done = true
	} else if src.node != nil {
		done = a11yNodeDo(a, ctx, src.node, src.item, req)
	}

	if done {
		ctx.Request()
	}

	return done
}

// Install reports whether it installed the standard hooks on ctx.
func Install(ctx Context) bool {
	if state(ctx) == nil {
		return false
	}

	return ctx.SetA11yHooks(Hooks{
		NodeFree: release,
		CtxFree:  a11yCtxFree,
		Forget:   a11yForget,
		Publish:  Publish,
	})
}

func state(ctx Context) *State {
	if ctx == nil {
		return nil
	}

	return ctx.A11yState()
}

func peek(ctx Context) *a11yCtx {
	if s := state(ctx); s != nil {
		return s.reader
	}

	return nil
}

// -- building ---------------------------------------------------------

func a11yState(ctx Context) *a11yCtx {
	s := ctx.A11yState()
	if s.reader == nil {
		s.reader = &a11yCtx{rootID: ID{token: new(byte)}}
	}

	return s.reader
}

func a11yRead(a *a11yCtx, ctx Context) {
	if !a.read {
		a.read = true

		if _, _, root := ctx.A11yWindow(); root != nil {
			root.A11yRequest(nil)
		}
	}
}

func a11yPush(a *a11yCtx, node *Node, src a11ySrc) int {
	a.nodes = append(a.nodes, *node)
	a.src = append(a.src, src)

	return len(a.nodes) - 1
}

func a11yTextRole(role int) bool {
	return role == RoleTextInput || role == RoleMultilineTextInput ||
		role == RoleSearchInput || role == RolePasswordInput
}

func a11yNumericRole(role int) bool {
	return role == RoleSpinButton || role == RoleSlider || role == RoleScrollBar || readOnlyNumericRole(role)
}

func readOnlyNumericRole(role int) bool {
	return role == RoleProgress || role == RoleMeter
}

func sources(at func(int) Source) iter.Seq[Source] {
	return func(yield func(Source) bool) {
		for i := 0; ; i++ {
			n := at(i)
			if n == nil || !yield(n) {
				return
			}
		}
	}
}

func a11yOwnsPopup(ctx Context, n Source) bool {
	for p := range sources(ctx.A11yPopup) {
		if parent := p.A11yParent(); parent != nil && parent.A11yLinks() == n.A11yLinks() {
			return true
		}
	}

	return false
}

// a11yDescribe describes a widget to a screen reader.
func a11yDescribe(ctx Context, n Source, r *Node) {
	info := n.A11yInfo()
	role := info.Role

	r.ID = n.A11yLinks().ID(-1)
	r.Role = uint16(min(max(role, 0), math.MaxUint16))
	r.Min, r.Max = math.NaN(), math.NaN()
	r.X, r.Y, r.W, r.H = float32(info.X), float32(info.Y), float32(info.W), float32(info.H)

	var label, value string

	if c, ok := n.A11yControl().(labelProvider); ok {
		label = c.LabelValue()
	}

	if c, ok := n.A11yControl().(textValueProvider); ok {
		value = c.TextValue()
	}

	if a11yTextRole(role) {
		setTextState(r, n, label, value)
	} else {
		r.Name = cmp.Or(label, value)
		r.Value = a11yValue(n, role)
	}

	if d, ok := n.A11yControl().(descriptionProvider); ok {
		if r.Name == "" {
			r.Name = d.AccessibleDescription()
		} else {
			r.Description = d.AccessibleDescription()
		}
	}

	if a11yNumericRole(role) {
		setNumericState(r, n, role)
	}

	r.Flags |= a11yStates(ctx, n, info)
}

func setTextState(r *Node, n Source, label, content string) {
	r.Flags |= Editable

	r.Name = label
	r.Value = a11yText(n, content)

	if field, ok := n.A11yControl().(inputStyleProvider); ok {
		placeholder, mask := field.InputStyle()

		r.Name = cmp.Or(label, placeholder)

		if mask != 0 {
			r.Value = text.Mask(r.Value, len(r.Value), string(mask))
		}
	}
}

func setNumericState(r *Node, n Source, role int) {
	value, ok := n.A11yControl().(numericControl)
	if !ok {
		return
	}

	r.Flags |= Numeric

	r.Num = value.ScalarValue()

	lo, hi, step, hasMin, hasMax := value.Bounds()
	ranged := role != RoleSpinButton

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
	if readOnlyNumericRole(role) {
		r.Flags |= Readonly
	}
}

func a11yText(n Source, content string) string {
	if editor, ok := n.A11yControl().(activeEditor); ok {
		if edit := editor.ActiveEdit(); edit != nil {
			return edit.Text
		}
	}

	return content
}

func a11yValue(n Source, role int) string {
	if role == RoleSpinButton || role == RoleSlider {
		if getter, ok := n.A11yControl().(displayProvider); ok {
			return getter.Display()
		}

		return ""
	}

	if provider, ok := n.A11yControl().(textProvider); ok && (role == RoleComboBox || role == RoleColorWell) {
		if s, ok := provider.ToText(); ok {
			return s
		}
	}

	return ""
}

func a11yStates(ctx Context, n Source, info Info) uint32 {
	role := info.Role

	var flags uint32

	if !n.Enabled() {
		flags |= Disabled
	}

	if info.Interactive {
		flags |= Focusable | Clickable
	}

	control := n.A11yControl()
	_, copyable := control.(textProvider)
	_, pasteable := control.(textParser)
	_, resettable := control.(interface{ Reset() })

	if copyable || pasteable || resettable {
		flags |= ContextMenu
	}

	// checkboxes, radios, and buttons that hold a value (toggles, decorators)
	_, scalar := control.(scalarProvider)
	toggle := role == RoleButton && scalar

	if role == RoleCheckbox || role == RoleRadio || role == RoleSwitch || toggle {
		flags |= Checkable
		if s, ok := n.A11yControl().(scalarProvider); ok && s.ScalarValue() != 0 {
			flags |= Checked
		}
	}

	if info.Popup {
		flags |= Popup | Expandable
		if a11yOwnsPopup(ctx, n) {
			flags |= Expanded
		}
	}

	if d, ok := control.(collapsible); ok {
		flags |= Expandable
		if !d.IsCollapsed() {
			flags |= Expanded
		}
	}

	if button, ok := n.A11yControl().(defaultButton); ok && button.IsActiveDefault() {
		flags |= Default
	}

	if list, ok := n.A11yControl().(selectionProvider); ok && role == RoleListBox && list.SelectionMode() != 0 {
		flags |= Multiselectable
	}

	if focus := ctx.A11yFocus(); focus != nil && focus.A11yLinks() == n.A11yLinks() {
		flags |= Focusable | Focused
	}

	return flags
}

// a11yAddKit appends the widget, its items and its children under parent.
func a11yAddKit(a *a11yCtx, ctx Context, n Source, parent int, name string, named bool) int {
	var r Node

	a11yDescribe(ctx, n, &r)

	if named {
		r.Name = name
	}

	r.Parent = parentIndex(parent)

	at := a11yPush(a, &r, a11ySrc{node: n, item: -1})

	items, hasItems := n.A11yControl().(Items)
	for i := 0; hasItems; i++ {
		var it Node

		it.Min, it.Max = math.NaN(), math.NaN()

		if !items.A11yItem(i, &it) {
			break
		}

		if it.Role == RoleGeneric { // separators and the like
			continue
		}

		if it.ID.scope == nil {
			it.ID = n.A11yLinks().ID(i)
		} else {
			it.ID.token = r.ID.token
			it.ID.Key = 0
		}

		it.Parent = parentIndex(at)

		if !n.Enabled() {
			it.Flags |= Disabled
		}

		a11yPush(a, &it, a11ySrc{node: n, item: i})
	}

	a11yWalkChildren(a, ctx, n, at)

	return at
}

// a11yAddSubtree appends the holder's visible subtree under parent.
func a11yAddSubtree(a *a11yCtx, ctx Context, holder Source, parent int) {
	sub := holder.A11yLinks().Nodes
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

		if up < 0 {
			a.mapn[base+i] = -1

			continue
		}

		var at int

		switch {
		case h.Widget != nil:
			if !a11yInLayers(ctx, h.Widget) {
				at = -1

				break
			}

			if a.seen[h.Widget.A11yLinks()] {
				at = up

				break
			}

			a.seen[h.Widget.A11yLinks()] = true
			// the toolkit widget, named as the host names it (an HTML <label>)
			at = a11yAddKit(a, ctx, h.Widget, up, h.Name, h.Name != "")
			if h.Flags&Focused != 0 {
				a.nodes[at].Flags |= Focusable | Focused
			}
		case h.Role == RoleGeneric && h.Name == "" && h.Flags&^Clips == 0:
			at = up // a plain container: looked through
		default:
			r := *h // its strings copied: the host may replace the subtree

			r.ID = holder.A11yLinks().ID(-1)
			r.ID.Key = h.ID.Key
			r.Parent = parentIndex(up)
			at = a11yPush(a, &r, a11ySrc{node: holder, item: -1})
		}

		a.mapn[base+i] = at
	}

	a.mapn = a.mapn[:base]
}

func a11yWalk(a *a11yCtx, ctx Context, n Source, parent int) {
	links := n.A11yLinks()
	if !n.Visible() || links.Holder != nil && a11yInLayers(ctx, links.Holder) {
		return // hidden, or shown in its holder's subtree
	}

	if a.seen[links] {
		return
	}

	a.seen[links] = true

	if links.Nodes != nil {
		a11yAddSubtree(a, ctx, n, parent)

		return
	}

	if n.A11yInfo().Role == RoleGeneric {
		a11yWalkChildren(a, ctx, n, parent)

		return
	}

	a11yAddKit(a, ctx, n, parent, "", false)
}

func a11yWalkChildren(a *a11yCtx, ctx Context, n Source, parent int) {
	for child := range sources(n.A11yChild) {
		if p := child.A11yParent(); p != nil && p.A11yLinks() == n.A11yLinks() {
			a11yWalk(a, ctx, child, parent)
		}
	}
}

func a11yFind(a *a11yCtx, id ID) int {
	for i := range a.nodes {
		if a.nodes[i].ID == id {
			return i
		}
	}

	return -1
}

func a11yPopupFocus(a *a11yCtx, top Source) int {
	if top == nil {
		return -1
	}

	if h, ok := top.A11yControl().(hoverProvider); ok {
		hot := h.HoveredIndex()
		for i, src := range a.src {
			if hot >= 0 && src.node != nil && src.node.A11yLinks() == top.A11yLinks() && src.item == hot {
				return i
			}
		}
	}

	return a11yFind(a, top.A11yLinks().ID(-1))
}

// Focus priority: menu row, active edit, host focus, reader focus, then window.
func a11yFocusOf(a *a11yCtx, top, focus Source) ID {
	if i := a11yPopupFocus(a, top); i >= 0 {
		return a.nodes[i].ID
	}

	if focus != nil {
		if id := focus.A11yLinks().ID(-1); a11yFind(a, id) >= 0 {
			return id
		}
	}

	for i := range a.nodes {
		if a.nodes[i].Flags&Focused != 0 {
			return a.nodes[i].ID
		}
	}

	if a.focus != nil && a11yFind(a, a.focus.A11yLinks().ID(-1)) >= 0 {
		return a.focus.A11yLinks().ID(-1)
	}

	return a.rootID
}

func a11yBuild(a *a11yCtx, ctx Context, title string) *a11yCtx {
	reader := a
	_, _, initialRoot := ctx.A11yWindow()
	initialLinks := sourceLinks(initialRoot)

	if len(a.seen) != 0 {
		nested := *a

		nested.nodes, nested.src, nested.mapn, nested.seen = nil, nil, nil, nil
		a = &nested
	}

	if a.seen == nil {
		a.seen = make(map[*Links]bool)
	}

	defer clear(a.seen)

	nodes, src := a.nodes, a.src

	a.nodes = a.nodes[:0]
	a.src = a.src[:0]

	root := a11yRoot(a, ctx, title)
	a11yPush(a, &root, a11ySrc{item: -1})

	a.mapn = a.mapn[:0]
	for layer := range ctx.A11yLayers {
		a11yWalk(a, ctx, layer, 0)
	}

	var top Source

	for popup := range sources(ctx.A11yPopup) {
		top = popup
	}

	if n := len(a.nodes); n < len(nodes) {
		clear(nodes[n:])
	}

	if n := len(a.src); n < len(src) {
		clear(src[n:])
	}

	a.focusID = a11yFocusOf(a, top, ctx.A11yFocus())

	_, _, currentRoot := ctx.A11yWindow()

	if reader.off || peek(ctx) != reader || sourceLinks(currentRoot) != initialLinks {
		clear(a.nodes)
		clear(a.src)

		a.nodes = nil
		a.src = nil
		a.focusID = ID{}
	}

	return a
}

func a11yRoot(a *a11yCtx, ctx Context, title string) Node {
	width, height, _ := ctx.A11yWindow()
	root := Node{
		ID: a.rootID, Parent: -1, Role: RoleWindow,
		W: float32(width), H: float32(height),
	}

	root.Min, root.Max = math.NaN(), math.NaN()

	if title != "" {
		root.Name = title
	} else {
		root.Name = a.title
	}

	return root
}

// -- requests ---------------------------------------------------------

// Item -1 targets the widget itself.
func a11yNodeDo(a *a11yCtx, ctx Context, n Source, item int, q *Request) bool {
	if !n.Enabled() && q.Action != Focus {
		return false
	}

	if actions, ok := n.A11yControl().(Actions); ok && actions.A11yDo(item, q.Action) != 0 {
		return true
	}

	if item >= 0 {
		return false
	}

	info := n.A11yInfo()
	cx, cy := info.X+info.W/2, info.Y+info.H/2
	role := info.Role

	switch q.Action {
	case Expand:
		if info.Popup && a11yOwnsPopup(ctx, n) {
			return true
		}

		fallthrough // opening is its default action
	case Click:
		return a11yActivate(ctx, n, info, cx, cy)
	case Collapse:
		if a11yOwnsPopup(ctx, n) {
			ctx.A11yClosePopups()

			return true
		}

		return false
	case Focus:
		a.focus = n
		if a11yTextRole(role) || role == RoleSpinButton {
			n.A11yFocus()
		}

		return true
	case SetValue:
		return !readOnlyNumericRole(role) && a11ySetValue(ctx, n, q)
	case Increment, Decrement:
		if s, ok := n.A11yControl().(stepper); ok && !readOnlyNumericRole(role) {
			dir := 1
			if q.Action == Decrement {
				dir = -1
			}

			s.StepBy(dir)

			return true
		}

		return false
	case ContextMenuShow:
		return ctx.ContextMenu(cx, cy, 0) != 0
	}

	return false
}

func a11yActivate(ctx Context, n Source, info Info, cx, cy int) bool {
	// what Return does to it, as for a keyboard user; else a click on its middle
	e := input.Event{X: cx, Y: cy, Lx: cx - info.X, Ly: cy - info.Y, Text: "", Keysym: "Return", Inside: true}
	if n.A11yKey(&e) {
		return true
	}

	if info.Interactive {
		ctx.Press(cx, cy, 0)
		ctx.Release(cx, cy, 0)

		return true
	}

	return false
}

func a11ySetValue(ctx Context, n Source, q *Request) bool {
	if focus := ctx.A11yFocus(); focus != nil && focus.A11yLinks() == n.A11yLinks() {
		ctx.EndEdit(false) // the value is the reader's, not what was being typed
	}

	if q.Text != nil {
		if setter, ok := n.A11yControl().(textValueSetter); n.A11yInfo().Multiline && ok {
			setter.SetTextValue(*q.Text)

			return true
		}

		if parser, ok := n.A11yControl().(textParser); ok {
			return parser.FromText(*q.Text)
		}

		return false
	}

	value, ok := n.A11yControl().(valueSetter)
	if ok && !math.IsNaN(q.Num) && !math.IsInf(q.Num, 0) {
		value.SetValue(q.Num)

		return true
	}

	return false
}

// -- subtree validation -----------------------------------------------

// Validate IDs, parents, roles, flags and UTF-8 here; SetSubtree checks widgets against the tree.
func a11yValidate(nodes []Node) bool {
	ids := make(map[uint64]struct{}, len(nodes))
	for i := range nodes {
		key := nodes[i].ID.Key
		if key == 0 {
			return false
		}

		if _, dup := ids[key]; dup {
			return false
		}

		ids[key] = struct{}{}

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

func a11yLacks(f, state, ability uint32) bool {
	return f&state != 0 && f&ability == 0
}

func a11yFlagsValid(f uint32) bool {
	if f&^uint32(FlagsAll) != 0 {
		return false
	}

	return !a11yLacks(f, Checked|Mixed, Checkable) &&
		f&(Checked|Mixed) != Checked|Mixed &&
		!a11yLacks(f, Expanded, Expandable) &&
		!a11yLacks(f, Selected, Selectable) &&
		!a11yLacks(f, Focused, Focusable) &&
		f&(LivePolite|LiveAssertive) != LivePolite|LiveAssertive
}

func sourceLinks(n Source) *Links {
	if n == nil {
		return nil
	}

	// A typed nil can panic in an embedded method wrapper.
	defer func() { _ = recover() }()

	return n.A11yLinks()
}

func within(n, root Source) bool {
	for ; n != nil; n = n.A11yParent() {
		if n.A11yLinks() == root.A11yLinks() {
			return true
		}
	}

	return false
}

func a11yInLayers(ctx Context, n Source) bool {
	for layer := range ctx.A11yLayers {
		if within(n, layer) {
			return true
		}
	}

	return false
}

func a11yTop(n Source) *Links {
	for {
		p := n.A11yParent()
		if p == nil {
			return n.A11yLinks()
		}

		n = p
	}
}

func a11yCtxFree(ctx Context) {
	// holders and widgets must not keep a stale holder after the context goes,
	// even when the reader never built its tree
	var walk func(Source)

	walk = func(n Source) {
		if n == nil {
			return
		}

		release(n)

		for k := range sources(n.A11yChild) {
			walk(k)
		}
	}

	for layer := range ctx.A11yLayers {
		walk(layer)
	}
}

func release(n Source) {
	n.A11yLinks().Release()
}

func a11yForget(ctx Context, subtree Source) {
	a := peek(ctx)
	if a == nil {
		return
	}

	if a.focus != nil && within(a.focus, subtree) {
		a.focus = nil
	}
}

func parentIndex(i int) int32 {
	if i < 0 || i > math.MaxInt32 {
		return -1
	}

	return int32(i)
}
