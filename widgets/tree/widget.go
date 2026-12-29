// SPDX-License-Identifier: GPL-3.0-or-later

// Package tree displays expandable rows with optional toggle columns.
package tree

import (
	"image"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rows"
	"github.com/emad-elsaid/rasm/internal/scalar"
	picture "github.com/emad-elsaid/rasm/widgets/image"
)

// Tree presents expandable items as a flattened sequence of visible rows.
type Tree struct {
	rasm.Base
	rows.Editable

	Roots    []*Node
	Columns  []string
	OnChange func(item *Node)
	OnToggle func(item *Node, column string, value bool)
	OnRename func(item *Node, name string)
	toggling *Node
	data     treeData
}

// Node represents one row and its children.
type Node struct {
	Label     string
	Children  []*Node
	Values    []string // extra columns
	Icon      icons.Icon
	Data      any
	Toggles   map[string]bool
	Collapsed bool
	Marked    bool // multi-selection

	adopting    bool // already claimed in this pass
	adopted     bool // literal children have parent links
	toggleNames []string
	unnamed     map[int]bool // indexed values awaiting a column name

	parent *Node
	ref    any
	tree   *Tree
	row    int // valid only when the projected row points back to this node
	slot   int // checked against the live sibling slice
}

type treeData struct {
	names      []string
	selected   *Node
	renameItem *Node     // stable target while an edit is open
	rowIcon    RowIconFn // the host's pen for a row's two marks
	rowH       int       // 0: the widget unit
	indent     int       // 0 uses 0.7 widget units
	guides     bool      // the hierarchy lines under expanded parents

	rows        []*Node // flattened rows, rebuilt on demand
	depth       []int
	flat        bool // no item has children: rows line up with the headers
	toggleCol   int
	toggleValue int
}

type changedTrees map[*Tree]struct{}

// RowIcon describes a row mark for the host to draw.
type RowIcon struct {
	Item     *Node
	Raster   *gpu.Raster
	Part     int
	Icon     icons.Icon
	CX, CY   float32
	Size     float32
	Color    colors.Color
	Selected int
}

// RowIconFn draws a row mark for a tree node.
type RowIconFn func(mark *RowIcon)

type model struct{ Tree *Tree }

// Row icon parts.
const (
	RowIconDisclosure = 0
	RowIconItem       = 1
)

// A 16-bit limit keeps row arithmetic within an int.
const treeMaxMetric = 1 << 16

// Init binds the tree at its final address.
func (w *Tree) Init() {
	if w.Widget() != nil {
		return
	}

	w.data.guides = true
	rows.BindEditable(&w.Editable, w, model{w})

	w.Striped = true

	if w.Rows <= 0 {
		w.Rows = 8
	}

	marks := make([]icons.Icon, 0, 2*len(w.Columns))
	for _, c := range w.Columns {
		off, on := treeToggleIcons(c)

		marks = append(marks, off, on)
	}

	w.SetIcons(marks)

	w.data.names = append([]string{}, w.Columns...)
	w.SetRoots(w.Roots)
	bindTree(w)
}

// Add appends children without creating cycles and returns the sole non-nil argument or the receiver otherwise.
func (it *Node) Add(children ...*Node) *Node {
	if it == nil {
		return nil
	}

	var added *Node

	changed := changedTrees{}
	count, claimed := 0, 0

	if !it.adopted {
		it.adopt(changed)
		it.bindColumns(nil)
	}

	// Unlinking can shift the caller's slice during a batch move.
	if len(children) > 1 && slices.ContainsFunc(children, (*Node).linked) {
		children = slices.Clone(children)
	}

	for a := it; a != nil; a = a.Parent() {
		a.adopting = true
	}

	if it.Children == nil && len(children) > 1 {
		it.Children = make([]*Node, 0, len(children))
	}

	for _, c := range children {
		if c == nil {
			continue
		}

		if it.claimChild(c, changed) {
			claimed++
		}

		added = c
		count++
	}

	if claimed != 0 {
		it.adoptBatch(claimed, changed)
	}

	for a := it; a != nil; a = a.parent {
		a.adopting = false
	}

	changed.refresh()

	if count == 1 {
		return added
	}

	return it
}

// SetExpanded folds or opens the row.
func (it *Node) SetExpanded(v bool) {
	if it != nil && it.Collapsed == v {
		it.Collapsed = !v
		it.rowsChanged()
	}
}

// IsExpanded reports whether the item's children are expanded.
func (it *Node) IsExpanded() bool {
	return it != nil && !it.Collapsed
}

// DestroyNode detaches children and recursively destroys those without external references.
func DestroyNode(it *Node) {
	if it == nil {
		return
	}

	tree := treeOwner(it)
	for _, kid := range it.Children {
		if kid == nil || kid.parent != it {
			continue
		}

		treeItemDetach(kid, tree)

		if kid.ref == nil {
			DestroyNode(kid)
		}
	}

	it.Children = nil
	it.Label = ""
	it.Values = nil
	it.rowsChanged()
}

// ClearRowIcons restores the default row icon painter for every tree in the widget subtree.
func ClearRowIcons(widget rasm.Widget) {
	n := rasm.BaseOf(widget)
	if n == nil {
		return
	}

	if tree := rasm.As[*Tree](n); tree != nil {
		tree.SetRowIcon(nil)
	}

	for kid := range n.Children() {
		ClearRowIcons(kid)
	}
}

func treeToggleIcons(column string) (off, on icons.Icon) {
	switch column {
	case "hide":
		return icons.HideOff(), icons.HideOn()
	case "select":
		return icons.RestrictSelectOff(), icons.RestrictSelectOn()
	case "render":
		return icons.RestrictRenderOff(), icons.RestrictRenderOn()
	case "lock":
		return icons.Unlocked(), icons.Locked()
	}

	return icons.Checkmark(), icons.X()
}

func bindTree(widget *Tree) {
	rasm.On(widget, rasm.Handlers{
		Change: func(rasm.Widget) {
			if widget.OnChange != nil {
				widget.OnChange(widget.data.selected)
			}
		},
		TreeToggle: func(_ rasm.Widget, ref any, col int, value bool) {
			// Column -1 reports expansion, not a toggle.
			it := widget.toggling
			if it == nil {
				it, _ = ref.(*Node)
			}

			if it != nil && col >= 0 {
				it.SetToggle(col, value)
			}

			if widget.OnToggle != nil {
				widget.OnToggle(it, colName(widget.data.names, col), value)
			}
		},
		Rename: func(_ rasm.Widget, row int, text string) {
			if widget.OnRename != nil {
				widget.OnRename(itemOf(widget, widget.Row(row)), text)
			}
		},
	})
}

// itemOf prefers the event's item, then the row's.
func itemOf(n *Tree, it *Node) *Node {
	if it != nil {
		return it
	}

	return n.data.selected
}

func colName(columns []string, i int) string {
	if i < 0 {
		return "" // expand/collapse is not a toggle column
	}

	if i < len(columns) {
		return columns[i]
	}

	return strconv.Itoa(i)
}

// Select silently selects and returns the row index, or -1 when selecting hidden nodes, clearing with nil or ignoring nonmembers.
func (w *Tree) Select(item *Node) int {
	if !selectItem(w, item) || item == nil {
		return -1
	}

	return model{w}.Selected()
}

// Reveal silently selects an item, opens its ancestors and scrolls it into view.
func (w *Tree) Reveal(item *Node) {
	if !selectItem(w, item) || item == nil {
		return
	}

	opened := false

	for parent := item.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Collapsed {
			parent.Collapsed = false
			opened = true
		}
	}

	if opened {
		w.rowsChanged()
	}

	w.ScrollIntoView()
}

// RootNodes returns a shallow copy of the root list.
func (w *Tree) RootNodes() []*Node {
	if w == nil {
		return nil
	}

	return append([]*Node(nil), w.Roots...)
}

func treeOwner(it *Node) *Tree {
	for it.Parent() != nil {
		it = it.parent
	}

	if it.tree != nil && !it.in(it.tree.Roots) {
		it.tree = nil
	}

	return it.tree
}

// treeClearItems drops cached tree references throughout a subtree.
func treeClearItems(it *Node, tree *Tree) {
	tree.ForgetTween(it)

	if tree.data.selected == it {
		tree.data.selected = nil
	}

	if it.tree == tree {
		it.tree = nil
	}

	for _, kid := range it.Children {
		if kid != nil && kid.parent == it {
			treeClearItems(kid, tree)
		}
	}
}

// SetValues replaces the item's column values.
func (it *Node) SetValues(values []string) {
	if !slices.Equal(it.Values, values) {
		it.Values = slices.Clone(values)
		it.invalidate()
	}
}

// SetRef associates application data with the item.
func (it *Node) SetRef(ref any) {
	it.ref = ref
}

// Ref returns the application data associated with the item.
func (it *Node) Ref() any {
	return it.ref
}

// Parent returns the parent item or nil for a root.
func (it *Node) Parent() *Node {
	if it.parent != nil && !it.in(it.parent.Children) {
		it.parent = nil
	}

	return it.parent
}

func (changed changedTrees) add(tree *Tree) {
	if tree != nil {
		changed[tree] = struct{}{}
	}
}

func (changed changedTrees) refresh() {
	for tree := range changed {
		tree.rowsChanged()
	}
}

// treeItemUnlink takes an item out of its parent's children or its tree's roots.
func treeItemUnlink(it *Node, changed changedTrees) {
	if p := it.Parent(); p != nil {
		tree := treeOwner(p)
		changed.add(tree)
		treeItemDetach(it, tree)

		p.Children = slices.DeleteFunc(p.Children, func(c *Node) bool { return c == it })

		return
	}

	if tree := treeOwner(it); tree != nil {
		tree.Roots = slices.DeleteFunc(tree.Roots, func(r *Node) bool { return r == it })

		treeClearItems(it, tree)
		changed.add(tree)
	}
}

func treeItemDetach(kid *Node, tree *Tree) {
	if tree != nil {
		treeClearItems(kid, tree)
	}

	kid.parent = nil
}

func treeItemCompact(parent *Node, tree *Tree) {
	kept := 0

	for _, kid := range parent.Children {
		if kid != nil && kid.parent == parent && kid.adopting {
			treeItemDetach(kid, tree)
		} else {
			parent.Children[kept] = kid
			kept++
		}
	}

	clear(parent.Children[kept:])

	parent.Children = parent.Children[:kept]
}

// Clear detaches all children from the item.
func (it *Node) Clear() {
	tree := treeOwner(it)
	for _, kid := range it.Children {
		if kid != nil && kid.parent == it {
			treeItemDetach(kid, tree)
		}
	}

	it.Children = nil
	it.rowsChanged()
}

// SetToggle changes a column without emitting an event, even before the item has a tree.
func (it *Node) SetToggle(column int, on bool) {
	if column < 0 {
		return
	}

	if column >= len(it.toggleNames) {
		if it.unnamed == nil {
			it.unnamed = make(map[int]bool)
		}

		it.unnamed[column] = on

		return
	}

	if it.Toggles == nil {
		it.Toggles = make(map[string]bool)
	}

	name := it.toggleNames[column]
	if previous, ok := it.Toggles[name]; !ok || previous != on {
		it.Toggles[name] = on
		it.invalidate()
	}
}

// Toggle reports the live state of a zero-based toggle column.
func (it *Node) Toggle(column int) bool {
	if column < 0 || column >= len(it.toggleNames) {
		return it.unnamed[column]
	}

	return it.Toggles[it.toggleNames[column]]
}

// SetLabel replaces the row's display text.
func (it *Node) SetLabel(label string) {
	if it.Label != label {
		it.Label = label
		it.invalidate()
	}
}

// ChildCount returns the number of direct children.
func (it *Node) ChildCount() int {
	return len(it.Children)
}

// Child returns the child at index i or nil if out of range.
func (it *Node) Child(i int) *Node {
	if i >= 0 && i < len(it.Children) {
		return it.Children[i]
	}

	return nil
}

func (it *Node) linked() bool {
	return it != nil && (it.parent != nil || it.tree != nil)
}

func (it *Node) in(siblings []*Node) bool {
	return it.slot < len(siblings) && siblings[it.slot] == it || slices.Contains(siblings, it)
}

func (it *Node) invalidate() {
	if owner := treeOwner(it); owner != nil {
		owner.Invalidate()
	}
}

// claimChild keeps repeated arguments at their last position without counting them twice.
func (it *Node) claimChild(child *Node, changed changedTrees) bool {
	if child.adopting && child.parent != it {
		return false
	}

	if len(child.Children) != 0 && treeOwner(it) == nil && child.contains(it) {
		return false
	}

	treeItemUnlink(child, changed)

	first := !child.adopting

	child.adopting = true
	child.slot = len(it.Children)
	it.Children = append(it.Children, child)
	child.parent = it

	return first
}

func (it *Node) adoptBatch(count int, changed changedTrees) {
	// Adopting a descendant can remove an earlier sibling and shift the batch.
	for remaining := count; remaining > 0; remaining-- {
		it.Children[len(it.Children)-remaining].adopt(changed)
	}

	for _, child := range it.Children[len(it.Children)-count:] {
		child.bindColumns(it.toggleNames)
	}

	changed.add(treeOwner(it))
}

func (it *Node) contains(target *Node) bool {
	if it == target {
		return true
	}

	if it == nil || it.adopting {
		return false
	}

	it.adopting = true

	found := slices.ContainsFunc(it.Children, func(child *Node) bool { return child.contains(target) })

	it.adopting = false

	return found
}

func (it *Node) adopt(changed changedTrees) {
	it.adopting = true

	children := it.Children
	kept := 0
	copied := false

	for i := range children {
		child := children[i]
		skip := child == nil || child.adopting

		// Only filtering and moving linked nodes can overwrite shared input.
		if !copied && (skip || child.parent != it && child.linked()) {
			children = slices.Clone(children)
			copied = true
		}

		if skip {
			continue
		}

		if child.parent != it {
			treeItemUnlink(child, changed)

			child.parent = it
		}

		child.slot = kept
		children[kept] = child
		kept++

		child.adopt(changed)
	}

	clear(children[kept:])

	it.Children = children[:kept:kept]
}

func (it *Node) bindColumns(names []string) {
	it.adopting = false
	it.adopted = true

	if names != nil {
		it.toggleNames = names
	}

	if it.ref == nil {
		it.ref = it
	}

	for column, on := range it.unnamed {
		if column < len(names) {
			it.SetToggle(column, on)
			delete(it.unnamed, column)
		}
	}

	if len(it.unnamed) == 0 {
		it.unnamed = nil
	}

	for _, child := range it.Children {
		child.bindColumns(names)
	}
}

func (it *Node) rowsChanged() {
	if owner := treeOwner(it); owner != nil {
		owner.rowsChanged()
	}
}

func treeAddRows(tree *Tree, it *Node, depth int) {
	t := &tree.data

	it.row = len(t.rows)
	t.rows = append(t.rows, it)
	t.depth = append(t.depth, depth)

	if !it.Collapsed {
		for _, kid := range it.Children {
			treeAddRows(tree, kid, depth+1)
		}
	}
}

func treeFlatten(n *Tree) {
	t := &n.data
	if len(t.rows) != 0 {
		return
	}

	t.flat = true

	for _, root := range n.Roots {
		treeAddRows(n, root, 0)

		t.flat = t.flat && len(root.Children) == 0
	}
}

// Destroy clears selection and releases tree-owned roots.
func (w *Tree) Destroy() {
	t := &w.data

	t.selected = nil
	t.renameItem = nil

	for _, root := range w.Roots {
		treeClearItems(root, w)

		if root.ref == nil {
			DestroyNode(root)
		}
	}

	w.Roots = nil
	t.rows = nil
	t.depth = nil
}

// SetRoots moves each distinct non-nil root into this tree, preserving order.
func (w *Tree) SetRoots(roots []*Node) {
	if w == nil {
		return
	}

	w.data.selected = nil
	w.adoptRoots(slices.Clone(roots))
}

// InvalidateContent adopts edited branches and rebuilds visible rows on demand.
func (w *Tree) InvalidateContent() {
	roots := w.Roots
	if slices.ContainsFunc(roots, func(root *Node) bool { return root == nil || root.tree != w }) {
		roots = slices.Clone(roots)
	}

	w.adoptRoots(roots)
}

func promoteRoots(roots []*Node, changed changedTrees) {
	for _, root := range roots {
		if p := root.Parent(); p != nil {
			owner := treeOwner(p)
			treeItemCompact(p, owner)
			changed.add(owner)
		}
	}
}

func treeIndent(n *Tree) int {
	ind := n.data.indent
	if ind > 0 {
		return ind
	}

	return scalar.IRound(0.7 * float32(rasm.RendererOf(n).Unit()))
}

func treeColX(n *Tree, k int) int {
	right := n.X + n.W - n.RowPad() - n.BarWidth()

	return right - (n.toggleColumns()-k)*rasm.RendererOf(n).Unit()
}

func treeSetExpanded(it *Node, expanded, recursive bool) {
	it.Collapsed = !expanded
	if recursive {
		for _, kid := range it.Children {
			treeSetExpanded(kid, expanded, true)
		}
	}
}

func treeSetToggle(n *Tree, it *Node, col, value int) {
	if it.Toggle(col) != (value != 0) {
		it.SetToggle(col, value != 0)
		n.Invalidate()
		n.emitToggle(it, col, float64(value))
	}
}

// treeOpen handles user expansion and collapse.
func treeOpen(n *Tree, it *Node, expanded, recursive bool) {
	was := !it.Collapsed
	treeSetExpanded(it, expanded, recursive)
	n.rowsChanged()

	if was != expanded {
		b := 0.0
		if expanded {
			b = 1
		}

		n.emitToggle(it, -1, b)
	}
}

// treeRowMark draws a mark with the host's callback or built-in icons.
func treeRowMark(
	rd *rasm.Renderer,
	n *Tree,
	it *Node,
	part int, icon icons.Icon,
	cx, cy float32,
	color [4]uint8,
	alpha float32,
) {
	t := &n.data

	if icon.IsZero() {
		return
	}

	if t.rowIcon == nil {
		c := color
		rd.Icon(icon, cx, cy, &c, alpha, 0)

		return
	}

	mark := RowIcon{
		Item: it, Raster: rd.R, Part: part, Icon: icon,
		CX: cx, CY: cy, Size: float32(rd.IconSize()), Color: colors.RGBAAlpha(color, alpha),
	}

	if n.SelMode != 0 {
		if it.Marked {
			mark.Selected = 1
		}
	} else if it == t.selected {
		mark.Selected = 1
	}

	t.rowIcon(&mark)
}

func treeUnmark(it *Node) {
	it.Marked = false
	for _, kid := range it.Children {
		treeUnmark(kid)
	}
}

// Drag applies the pressed toggle value to rows crossed in the same column.
func (w *Tree) Drag(e *input.Event) int {
	t := &w.data
	if t.toggleCol != 0 { // drag down a toggle column (outliner)
		row := w.RowAt(e.Y)
		if row >= 0 {
			treeSetToggle(w, t.rows[row], t.toggleCol-1, t.toggleValue)
		}

		return 1
	}

	return 0
}

// Release ends the current toggle-column drag.
func (w *Tree) Release(e *input.Event) int {
	w.data.toggleCol = 0

	return 1
}

// Key handles branch expansion and parent navigation before row shortcuts.
func (w *Tree) Key(e *input.Event) int {
	t := &w.data
	if w.Edit == nil && t.selected != nil &&
		(input.KeysymIs(e.Keysym, "Left") || input.KeysymIs(e.Keysym, "Right")) {
		treeBranchKey(w, t.selected, e)
		w.Invalidate()

		return 1
	}

	return w.Viewport.Key(e)
}

func treeBranchKey(n *Tree, it *Node, e *input.Event) {
	if input.KeysymIs(e.Keysym, "Right") && len(it.Children) != 0 {
		treeOpen(n, it, true, e.Shift())
	} else if input.KeysymIs(e.Keysym, "Left") {
		if !it.Collapsed && len(it.Children) != 0 {
			treeOpen(n, it, false, e.Shift())
		} else if it.parent != nil {
			parent := it.parent

			n.data.selected = parent
			rasm.Emit(n, rasm.EvChange, parent.ref, float64(model{n}.Selected()), 0)
			n.ScrollIntoView()
		}
	}
}

// ContextItems offers subtree expansion, collapse and rename only for a selection.
func (w *Tree) ContextItems() []rasm.MenuItem {
	if w.data.selected == nil {
		return nil
	}

	items := []rasm.MenuItem{
		{Text: "Expand All", Checked: -1, Enabled: 1, Data: w, Fn: func(any) { w.openSelected(true) }},
		{Text: "Collapse All", Checked: -1, Enabled: 1, Data: w, Fn: func(any) { w.openSelected(false) }},
		{Text: "-", Checked: -1, Enabled: 1, Data: w},
		{Text: "Rename", Shortcut: "F2", Checked: -1, Enabled: 1, Data: w, Fn: w.renameSelected},
	}
	if w.NoRename {
		if len(w.data.selected.Children) == 0 {
			return nil
		}

		return items[:2:2]
	}

	return items
}

func treeMetric(v float64) int {
	if !(v > 0) {
		return 0
	}

	if v > float64(treeMaxMetric) {
		return treeMaxMetric
	}

	return int(v)
}

// SetRowHeight sets the row height in pixels, using the default for nonpositive values or NaN.
func (w *Tree) SetRowHeight(px float64) {
	w.Stale()

	if h := treeMetric(px); h != w.data.rowH {
		w.data.rowH = h
		w.Relayout()
		w.Invalidate()
	}
}

// SetIndent sets the indentation in pixels, using the default for nonpositive values or NaN.
func (w *Tree) SetIndent(px float64) {
	w.Stale()

	if indent := treeMetric(px); indent != w.data.indent {
		w.data.indent = indent
		w.Invalidate()
	}
}

// Indent returns the effective indentation per tree level in pixels.
func (w *Tree) Indent() int {
	return treeIndent(w)
}

// SetGuides controls whether the tree draws hierarchy guides.
func (w *Tree) SetGuides(on bool) {
	w.Stale()

	if on != w.data.guides {
		w.data.guides = on
		w.Invalidate()
	}
}

// Guides reports whether hierarchy guides are enabled.
func (w *Tree) Guides() bool {
	return w.data.guides
}

// ToText returns the selected label or an empty string when nothing is selected.
func (w *Tree) ToText() (string, bool) {
	if it := w.data.selected; it != nil {
		return it.Label, true
	}

	return "", true
}

// Reset leaves the tree and its selection intact.
func (*Tree) Reset() {}

// Selected returns the selected item or nil if none is selected.
func (w *Tree) Selected() *Node {
	if w == nil {
		return nil
	}

	return w.data.selected
}

func selectItem(n *Tree, it *Node) bool {
	if n == nil || it != nil && treeOwner(it) != n {
		return false
	}

	n.data.selected = it
	n.Invalidate()

	return true
}

// RowCount returns the number of rows after expanding open branches.
func (w *Tree) RowCount() int {
	if w == nil {
		return 0
	}

	return model{w}.Count()
}

// Row returns the item at a flattened row index.
func (w *Tree) Row(row int) *Node {
	if w == nil {
		return nil
	}

	treeFlatten(w)

	t := &w.data
	if row >= 0 && row < len(t.rows) {
		return t.rows[row]
	}

	return nil
}

// RowText returns a visible row label or an empty string for an invalid index.
func (w *Tree) RowText(row int) string {
	if it := w.Row(row); it != nil {
		return it.Label
	}

	return ""
}

// A11yItem identifies a visible node and reports its one-based depth and branch state.
func (w *Tree) A11yItem(i int, r *a11y.Node) bool {
	if !w.Viewport.A11yItem(i, r) {
		return false
	}

	row := w.Scroll + i
	it := w.data.rows[row]

	r.Level = uint16(min(max(1, w.data.depth[row]+1), math.MaxUint16))

	if len(it.Children) != 0 {
		r.Flags |= a11y.Expandable
		if it.IsExpanded() {
			r.Flags |= a11y.Expanded
		}
	}

	return true
}

// A11yDo selects a visible row or opens or closes a branch.
func (w *Tree) A11yDo(item, action int) int {
	if action != a11y.Expand && action != a11y.Collapse {
		return w.Viewport.A11yDo(item, action)
	}

	if item < 0 || item >= w.VisibleRows() {
		return 0
	}

	it := w.Row(w.Scroll + item)
	if it == nil || len(it.Children) == 0 {
		return 0
	}

	treeOpen(w, it, action == a11y.Expand, false)

	return 1
}

// RowBounds returns the bounds of a flattened row.
func (w *Tree) RowBounds(row int) image.Rectangle {
	if w == nil {
		return image.Rectangle{}
	}

	return rasm.Pixels(w.X+w.RowPad(), w.RowY(row), w.W-2*w.RowPad()-w.BarWidth(), w.RowHeight())
}

// SetRowIcon installs a custom row icon painter or restores the default when draw is nil.
func (w *Tree) SetRowIcon(draw RowIconFn) {
	if draw == nil && w.data.rowIcon == nil {
		return
	}

	w.data.rowIcon = draw
	w.Invalidate()
}

// Metadata exposes hierarchical rows as a selectable tree.
func (w *Tree) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "tree", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: a11y.RoleTree}
}

func (m model) Count() int {
	w := m.Tree
	treeFlatten(w)

	return len(w.data.rows)
}

func (m model) RowID(row int) a11y.ID {
	return a11y.ItemID(m.Tree.data.rows[row], 0)
}

func (m model) Text(row int) string {
	w := m.Tree
	treeFlatten(w)

	if row >= 0 && row < len(w.data.rows) {
		return w.data.rows[row].Label
	}

	return ""
}

func (m model) Selected() int {
	return m.Tree.rowIndex(m.Tree.data.selected)
}

func (m model) SelectRow(row int) {
	m.Tree.SetValue(row)
}

// ScalarValue reports the visible selection, or -1 when no selected node is visible.
func (w *Tree) ScalarValue() float64 {
	return float64(model{w}.Selected())
}

// SetValue selects a visible row and notifies listeners with the selected node's reference.
func (w *Tree) SetValue(row int) {
	it := w.Row(row)
	if it != nil && it != w.data.selected {
		selectItem(w, it)
		rasm.Emit(w, rasm.EvChange, it.ref, float64(row), 0)
	}
}

// SetValueSilent selects a visible row without emitting a change.
func (w *Tree) SetValueSilent(row int) {
	if it := w.Row(row); it != nil {
		selectItem(w, it)
	}
}

// ClearSelection deselects the active node without changing marks.
func (w *Tree) ClearSelection() {
	selectItem(w, nil)
}

func (m model) RenameBegin(row int) string {
	it := m.Tree.Row(row)

	m.Tree.data.renameItem = it

	return it.Label
}

func (m model) RenameEnd() {
	w := m.Tree

	w.data.renameItem = nil
}

func (m model) Rename(row int, name string) bool {
	w := m.Tree
	t := &w.data
	it := t.renameItem

	if it == nil {
		treeFlatten(w)

		if row >= 0 && row < len(t.rows) {
			it = t.rows[row]
		}
	}

	if it == nil || treeOwner(it) != w {
		return false
	}

	it.SetLabel(name)

	return w.RenameRow >= 0
}

func (m model) RowH() int {
	w := m.Tree

	return w.data.rowH
}

func (m model) PressRow(row int, e *input.Event) bool {
	w := m.Tree
	t := &w.data
	it := t.rows[row]
	ind := treeIndent(w)
	ax := w.X + w.RowPad() + t.depth[row]*ind

	if len(it.Children) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(w, it, it.Collapsed, e.Shift()) // Shift: recursively

		return true
	}

	for k := range w.toggleColumns() {
		cx := treeColX(w, k)
		if e.X >= cx && e.X < cx+rasm.RendererOf(w).Unit() {
			value := !it.Toggle(k)
			treeSetToggle(w, it, k, scalar.Btoi(value))

			t.toggleCol = k + 1
			t.toggleValue = scalar.Btoi(value)

			return true
		}
	}

	return false
}

func (m model) DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, color [4]uint8) {
	w := m.Tree
	t := &w.data
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(w)

	if t.guides {
		drawGuides(rd, r, depth, ind)
	}

	ax := r.Min.X + depth*ind
	if len(it.Children) != 0 {
		w.drawDisclosure(rd, it, float32(ax)+float32(ind)*.5, float32(r.Min.Y+r.Max.Y)*.5, color)
	}

	right := r.Max.X
	if w.toggleColumns() != 0 {
		right = treeColX(w, 0)
	}

	ncols := min(16, max(len(w.Headers), len(it.Values)+1))
	xs := rows.Columns(ncols, r.Min.X, right-r.Min.X)
	lrX := ax + ind - rasm.RendererOf(w).Pad()/2

	if t.flat {
		lrX = r.Min.X
	}

	lr := image.Rectangle{Min: image.Pt(lrX, r.Min.Y), Max: image.Pt(xs[1], r.Max.Y)}
	caption := w.RowLabel(row)

	if t.rowIcon != nil {
		// Rasm's metrics, the host's mark: the label keeps its place.
		tr := lr
		if !it.Icon.IsZero() {
			treeRowMark(rd, w, it, RowIconItem, it.Icon, picture.IconCX(rd, lr, it.Label),
				float32(lr.Min.Y)+float32(lr.Dy())*0.5, color, 1)

			tr.Min.X = lr.Min.X + picture.LabelInset(rd)
		}

		caption.Paint(rd, tr, it.Label, color, rasm.AlignLeft, rd.Pad())
	} else {
		lr = picture.DrawIcon(rd, lr, it.Icon, it.Label, color, rasm.AlphaOr(w, 1, 0.5))
		caption.Paint(rd, lr, it.Label, color, rasm.AlignLeft, rd.Pad())
	}

	left := xs[1]
	for i, end := range xs[2 : 2+min(ncols-1, len(it.Values))] {
		caption.Paint(rd, rasm.Pixels(left, r.Min.Y, end-left, r.Dy()), it.Values[i], color, rasm.AlignLeft, rd.Pad())

		left = end
	}

	w.drawRowToggles(rd, it, r)
}

func (w *Tree) adoptRoots(roots []*Node) {
	selected := w.data.selected
	changed := changedTrees{w: {}}
	items := roots[:0]

	for _, root := range roots {
		if root == nil || root.adopting {
			continue
		}

		if root.tree != nil && root.tree != w {
			treeItemUnlink(root, changed)
		}

		root.adopting = true
		items = append(items, root)
	}

	clear(roots[len(items):])

	roots = items
	promoteRoots(roots, changed)

	for _, root := range w.Roots {
		if root != nil && root.tree == w && !root.adopting {
			treeClearItems(root, w)
		}
	}

	w.Roots = slices.Clip(roots)
	for i, root := range roots {
		root.slot = i
		root.parent = nil
		root.tree = w
		root.adopt(changed)
	}

	for _, root := range roots {
		root.bindColumns(w.data.names)
	}

	if selected != nil && treeOwner(selected) == w {
		w.data.selected = selected
	} else {
		w.data.selected = nil
	}

	changed.refresh()
}

func (w *Tree) rowsChanged() {
	t := &w.data
	clear(t.rows)

	t.rows = t.rows[:0]
	t.depth = t.depth[:0]

	if t.renameItem != nil {
		w.RenameRow = w.rowIndex(t.renameItem)
	}

	w.Relayout()
	w.Invalidate()
}

func (w *Tree) rowIndex(it *Node) int {
	treeFlatten(w)

	if it != nil && it.row < len(w.data.rows) && w.data.rows[it.row] == it {
		return it.row
	}

	return -1
}

func (w *Tree) drawDisclosure(rd *rasm.Renderer, it *Node, x, y float32, color [4]uint8) {
	if w.data.rowIcon == nil {
		rd.DisclosureArrow(it, !it.Collapsed, x, y, color, 1, 0)

		return
	}

	icon := icons.RightArrow()
	if !it.Collapsed {
		icon = icons.DownArrowHlt()
	}

	treeRowMark(rd, w, it, RowIconDisclosure, icon, x, y, color, 1)
}

func drawGuides(rd *rasm.Renderer, r image.Rectangle, depth, ind int) {
	line := colors.RGBAAlpha(rd.Theme.Text, 0.2)
	for d := range depth {
		rd.FillF(float32(r.Min.X+d*ind)+float32(ind)*0.5, float32(r.Min.Y), 1, float32(r.Dy()), line)
	}
}

func (w *Tree) openSelected(open bool) {
	if selected := w.data.selected; selected != nil {
		treeOpen(w, selected, open, true)
	}
}

func (w *Tree) renameSelected(any) {
	if row := (model{w}).Selected(); row >= 0 {
		w.BeginRename(row)
	}
}

func (w *Tree) toggleColumns() int {
	return len(w.ItemIcons) / 2
}

func (w *Tree) drawRowToggles(rd *rasm.Renderer, it *Node, r image.Rectangle) {
	for k := range w.toggleColumns() {
		on := scalar.Btoi(it.Toggle(k))
		icon := w.ItemIconAt(k*2 + on)
		ic := rd.Theme.Text

		if on != 0 {
			ic[3] = 115
		} else {
			ic[3] = 217
		}

		rd.Icon(icon, float32(treeColX(w, k))+float32(rd.Unit())*0.5,
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ic, 1, 0)
	}
}

func (m model) RowMarked(row int) bool {
	w := m.Tree
	treeFlatten(w)

	return row >= 0 && row < len(w.data.rows) && w.data.rows[row].Marked
}

func (m model) Mark(row int, on bool) {
	w := m.Tree
	treeFlatten(w)

	if row >= 0 && row < len(w.data.rows) {
		w.data.rows[row].Marked = on
		w.Invalidate()
	}
}

func (m model) ResetMarks() {
	w := m.Tree
	for _, root := range w.Roots {
		treeUnmark(root)
	}

	w.Invalidate()
}

func (w *Tree) emitToggle(item *Node, column int, value float64) {
	previous := w.toggling

	w.toggling = item

	defer func() { w.toggling = previous }()

	rasm.Emit(w, rasm.EvToggle, item.ref, float64(column), value)
}
