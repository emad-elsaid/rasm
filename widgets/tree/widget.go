// SPDX-License-Identifier: GPL-3.0-or-later

// Package tree displays expandable rows with optional toggle columns.
package tree

import (
	"maps"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/internal/rowview"
)

// Tree presents expandable items as a flattened sequence of visible rows.
type Tree struct {
	rowview.State
	toggling *TreeItem
	data     treeData
}

// TreeItem represents one row and its children.
type TreeItem struct {
	Values      []string // extra columns
	label       string
	Icon        *icons.Icon
	Expanded    bool
	Marked      bool // multi-selection
	Data        any
	Toggles     map[string]bool
	toggleNames []string
	unnamed     map[int]bool // indexed values awaiting a column name

	parent *TreeItem
	kids   []*TreeItem
	ref    any
	tree   *Tree

	promoting bool // a root being detached in this pass
	compacted bool // this parent's kids were already compacted
}

type treeData struct {
	names      []string
	roots      []*TreeItem
	selected   *TreeItem
	renameItem *TreeItem // stable target while an edit is open
	ncolumns   int
	rowIcon    RowIconFn // the host's pen for a row's two marks
	rowIconUsr any
	rowH       int  // 0: the widget unit
	indent     int  // 0 uses 0.7 widget units
	guides     bool // the hierarchy lines under expanded parents

	rows        []*TreeItem // flattened rows, rebuilt on demand
	depth       []int
	flat        bool // no item has children: rows line up with the headers
	toggleCol   int
	toggleValue int
}

// New builds an outliner with expandable rows and optional toggle columns.
func New(roots []*TreeItem, o Opt) *Tree {
	widget := &Tree{data: treeData{guides: true}}
	widget.State = rowview.New(model{widget})
	rasm.InitBase(widget, &widget.HoverIndex, &widget.RowCount, &widget.VerticalScroll, &widget.IconItems)

	o.Apply(widget)
	rows := o.Rows
	if rows <= 0 {
		rows = 8
	}
	widget.SetRows(rows)

	marks := make([]*icons.Icon, 0, 2*len(o.Columns))
	for _, c := range o.Columns {
		pair, ok := treeToggleIcons[c]
		if !ok {
			pair = [2]*icons.Icon{icons.Checkmark, icons.X}
		}
		marks = append(marks, pair[0], pair[1])
	}
	if len(marks) > 0 {
		widget.SetIcons(marks)
	}
	widget.data.names = append([]string{}, o.Columns...)
	SetTreeViewRoots(widget, roots)
	bindTree(widget, o)

	return widget
}

// TreeItemOpts configures a tree row.
type TreeItemOpts struct {
	Icon     *icons.Icon
	Expanded *bool // nil defaults to expanded
	Data     any
	Toggles  map[string]bool
}

// Item builds a tree row and its children.
func Item(label string, o TreeItemOpts, children ...*TreeItem) *TreeItem {
	it := &TreeItem{label: label, Icon: o.Icon, Expanded: true}
	it.Data = o.Data
	it.Toggles = map[string]bool{}
	it.SetRef(it)
	if o.Expanded != nil {
		it.SetExpanded(*o.Expanded)
	}
	maps.Copy(it.Toggles, o.Toggles)
	it.Add(children...)

	return it
}

// Add appends children without creating cycles and returns the sole non-nil argument or the receiver otherwise.
func (t *TreeItem) Add(children ...*TreeItem) *TreeItem {
	if t == nil {
		return nil
	}
	var added *TreeItem
	count := 0

	for _, c := range children {
		if c != nil {
			if t.Toggles != nil && c.Ref() == nil {
				c.SetRef(c)
			}
			t.addChild(c)
			added = c
			count++
		}
	}
	if count == 1 {
		return added
	}

	return t
}

// SetExpanded folds or opens the row.
func (t *TreeItem) SetExpanded(v bool) {
	if t != nil {
		t.Expanded = v
	}
}

// IsExpanded reports whether the item's children are expanded.
func (t *TreeItem) IsExpanded() bool {
	return t != nil && t.Expanded
}

// Toggle columns and their off and on icons.
var treeToggleIcons = map[string][2]*icons.Icon{
	"hide":   {icons.HideOff, icons.HideOn},
	"select": {icons.RestrictSelectOff, icons.RestrictSelectOn},
	"render": {icons.RestrictRenderOff, icons.RestrictRenderOn},
	"lock":   {icons.Unlocked, icons.Locked},
}

// SetTreeViewRoots replaces the root items, skipping nil entries.
func SetTreeViewRoots(n *Tree, roots []*TreeItem) {
	if n == nil {
		return
	}
	if n.data.names == nil {
		n.data.names = []string{}
	}

	items := make([]*TreeItem, 0, len(roots))
	for _, r := range roots {
		if r == nil {
			continue
		}
		items = append(items, r)
	}
	TreeSetRoots(n, items)
}

// TreeViewRoots returns the tree's top-level items.
func TreeViewRoots(w *Tree) []*TreeItem {
	return TreeRoots(w)
}

func bindTree(widget *Tree, o Opt) {
	cb, tog, ren := o.OnChange, o.OnToggle, o.OnRename
	rasm.On(widget, rasm.Handlers{
		Change: func(rasm.Widget) {
			if cb != nil {
				cb(widget.data.selected)
			}
		},
		TreeToggle: func(_ rasm.Widget, ref any, col int, value bool) {
			// Column -1 reports expansion, not a toggle.
			it := widget.toggling
			if it == nil {
				it, _ = ref.(*TreeItem)
			}
			if it != nil && col >= 0 {
				it.SetToggle(col, value)
			}
			if tog != nil {
				tog(it, colName(widget.data.names, col), value)
			}
		},
		Rename: func(_ rasm.Widget, row int, text string) {
			if ren != nil {
				ren(itemOf(widget, TreeRow(widget, row)), text)
			}
		},
	})
}

// itemOf prefers the event's item, then the row's.
func itemOf(n *Tree, it *TreeItem) *TreeItem {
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

// SelectedTreeItem is the selected row, or nil.
func SelectedTreeItem(w *Tree) *TreeItem {
	return TreeSelected(w)
}

// SelectTreeItem selects an item and returns the row index, or -1.
func SelectTreeItem(n *Tree, item *TreeItem) int {
	if n == nil {
		return -1
	}
	TreeSelect(n, item)

	return model{n}.Selected()
}

// TreeRowAt is the visible row's item, or nil.
func TreeRowAt(w *Tree, row int) *TreeItem {
	return TreeRow(w, row)
}

// TreeRoots is the tree's root items.
func TreeRoots(n *Tree) []*TreeItem {
	if n == nil {
		return nil
	}

	return append([]*TreeItem(nil), n.data.roots...)
}

func treeOwner(it *TreeItem) *Tree {
	for it.parent != nil {
		it = it.parent
	}

	return it.tree
}

// treeClearItems drops cached tree references throughout a subtree.
func treeClearItems(it *TreeItem, tree *Tree) {
	tree.ForgetTween(it)
	if it.tree == tree {
		it.tree = nil
	}

	for _, kid := range it.kids {
		treeClearItems(kid, tree)
	}
}

// TreeItemDestroy detaches children and recursively destroys those without external references.
func TreeItemDestroy(it *TreeItem) {
	if it == nil {
		return
	}

	tree := treeOwner(it)
	for _, kid := range it.kids {
		if tree != nil {
			treeClearItems(kid, tree)
		}
		kid.parent = nil
		if kid.ref == nil {
			TreeItemDestroy(kid)
		}
	}
	it.kids = nil
	it.label = ""
	it.Values = nil
}

// SetValues replaces the item's column values.
func (it *TreeItem) SetValues(values []string) {
	it.Values = append([]string(nil), values...)
}

// SetRef associates application data with the item.
func (it *TreeItem) SetRef(ref any) {
	it.ref = ref
}

// Ref returns the application data associated with the item.
func (it *TreeItem) Ref() any {
	return it.ref
}

// Parent returns the parent item or nil for a root.
func (it *TreeItem) Parent() *TreeItem {
	return it.parent
}

// treeItemUnlink takes an item out of its parent's kids or its tree's roots.
func treeItemUnlink(it *TreeItem) {
	if p := it.parent; p != nil {
		owner := treeOwner(it)
		if i := slices.Index(p.kids, it); i >= 0 {
			p.kids = slices.Delete(p.kids, i, i+1)
		}
		treeItemDetach(it)
		if owner != nil {
			rasm.Invalidate(owner)
		}

		return
	}
	if tree := it.tree; tree != nil {
		t := &tree.data
		t.roots = slices.DeleteFunc(t.roots, func(r *TreeItem) bool { return r == it })
		if t.selected == it {
			tree.data.selected = nil
		}
		treeFlatten(tree)
		treeClearItems(it, tree)
		rasm.Invalidate(tree)
	}
}

func treeItemDetach(kid *TreeItem) {
	tree := treeOwner(kid)
	if tree != nil {
		treeClearItems(kid, tree)
	}
	kid.parent = nil
}

func treeItemCompact(parent *TreeItem) {
	kept := 0

	for _, kid := range parent.kids {
		if kid.promoting {
			kid.promoting = false
			treeItemDetach(kid)
		} else {
			parent.kids[kept] = kid
			kept++
		}
	}
	parent.kids = parent.kids[:kept]
}

// Clear detaches all children from the item.
func (it *TreeItem) Clear() {
	for _, kid := range it.kids {
		treeItemDetach(kid)
	}
	it.kids = it.kids[:0]
}

// SetToggle changes a column without emitting an event, even before the item has a tree.
func (it *TreeItem) SetToggle(column int, on bool) {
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
	it.Toggles[it.toggleNames[column]] = on
}

// Toggle reports the live state of a zero-based toggle column.
func (it *TreeItem) Toggle(column int) bool {
	if column < 0 || column >= len(it.toggleNames) {
		return it.unnamed[column]
	}

	return it.Toggles[it.toggleNames[column]]
}

// SetLabel replaces the row's display text.
func (it *TreeItem) SetLabel(label string) {
	it.label = label
}

// Label returns the row's display text.
func (it *TreeItem) Label() string {
	return it.label
}

// ChildCount returns the number of direct children.
func (it *TreeItem) ChildCount() int {
	return len(it.kids)
}

// Child returns the child at index i or nil if out of range.
func (it *TreeItem) Child(i int) *TreeItem {
	if i >= 0 && i < len(it.kids) {
		return it.kids[i]
	}

	return nil
}

// addChild moves a child here unless it would create a cycle.
func (it *TreeItem) addChild(child *TreeItem) {
	if child == nil {
		return
	}

	for a := it; a != nil; a = a.parent {
		if a == child {
			return
		}
	}
	treeItemUnlink(child)
	if it.kids == nil {
		it.kids = make([]*TreeItem, 0, 4)
	}
	it.kids = append(it.kids, child)
	child.parent = it
	if it.toggleNames != nil {
		child.bindColumns(it.toggleNames)
	}
}

func (it *TreeItem) bindColumns(names []string) {
	it.toggleNames = names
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

	for _, child := range it.kids {
		child.bindColumns(names)
	}
}

func treeAddRows(tree *Tree, it *TreeItem, depth int) {
	t := &tree.data
	it.tree = tree
	t.rows = append(t.rows, it)
	t.depth = append(t.depth, depth)
	if it.Expanded {
		for _, kid := range it.kids {
			treeAddRows(tree, kid, depth+1)
		}
	}
}

func treeFlatten(n *Tree) {
	t := &n.data
	clear(t.rows)
	t.rows = t.rows[:0]
	t.depth = t.depth[:0]

	t.flat = true
	for _, root := range t.roots {
		treeAddRows(n, root, 0)
		t.flat = t.flat && len(root.kids) == 0
	}
}

// Destroy clears selection and releases tree-owned roots.
func (w *Tree) Destroy() {
	t := &w.data
	t.selected = nil
	t.renameItem = nil

	for _, root := range t.roots {
		treeClearItems(root, w)
		if root.ref == nil {
			TreeItemDestroy(root)
		}
	}
	t.roots = nil
	t.rows = nil
	t.depth = nil
}

// TreeSetRoots replaces the tree's top-level items.
func TreeSetRoots(n *Tree, roots []*TreeItem) {
	t := &n.data

	for _, root := range roots {
		if root.parent != nil {
			if source := treeOwner(root); source != nil && source != n {
				rasm.Invalidate(source) // the source tree lost rows
			}
		}
		root.promoting = true
	}
	var parents []*TreeItem

	for _, root := range roots {
		p := root.parent
		if p != nil && !p.compacted {
			p.compacted = true
			parents = append(parents, p)
		}
	}

	for _, p := range parents {
		treeItemCompact(p)
		p.compacted = false
	}

	for _, root := range t.roots {
		// A root that stays in this tree keeps its hidden descendants' cache.
		if !root.promoting {
			treeClearItems(root, n)
		}
	}
	n.data.selected = nil
	t.roots = make([]*TreeItem, len(roots))
	copy(t.roots, roots)

	for _, root := range roots {
		root.tree = n
		root.promoting = false
		if t.names != nil {
			root.bindColumns(t.names)
		}
	}
	treeFlatten(n)
	n.Invalidate()
}

func treeIndent(n *Tree) int {
	ind := n.data.indent
	if ind > 0 {
		return ind
	}

	return rasm.IRound(0.7 * float32(rasm.RendererOf(n).Unit()))
}

func treeColX(n *Tree, k int) int {
	t := &n.data
	right := n.X + n.W - rowview.Pad(n) - n.BarWidth()

	return right - (t.ncolumns-k)*rasm.RendererOf(n).Unit()
}

func treeSetExpanded(it *TreeItem, expanded, recursive bool) {
	it.Expanded = expanded
	if recursive {
		for _, kid := range it.kids {
			treeSetExpanded(kid, expanded, true)
		}
	}
}

func treeSetToggle(n *Tree, it *TreeItem, col, value int) {
	if it.Toggle(col) != (value != 0) {
		it.SetToggle(col, value != 0)
		n.Invalidate()
		n.emitToggle(it, col, float64(value))
	}
}

// treeOpen handles user expansion and collapse.
func treeOpen(n *Tree, it *TreeItem, expanded, recursive bool) {
	was := it.Expanded
	treeSetExpanded(it, expanded, recursive)
	if was != expanded {
		b := 0.0
		if expanded {
			b = 1
		}
		n.emitToggle(it, -1, b)
	}
}

// Row icon parts.
const (
	RowIconDisclosure = 0
	RowIconItem       = 1
)

// RowIcon describes a row mark for the host to draw.
type RowIcon struct {
	Item     *TreeItem
	Raster   *gpu.Raster
	Part     int
	Icon     *icons.Icon
	CX, CY   float32
	Size     float32
	Color    [4]uint8
	Selected int
}

// RowIconFn draws a row mark using the supplied application data.
type RowIconFn func(user any, mark *RowIcon)

// treeRowMark draws a mark with the host's callback or built-in icons.
func treeRowMark(
	rd *rasm.Renderer,
	n *Tree,
	it *TreeItem,
	part int, icon *icons.Icon,
	cx, cy float32,
	color [4]uint8,
	alpha float32,
) {
	t := &n.data
	if icon == nil {
		return
	}
	if t.rowIcon == nil {
		c := color
		rd.Icon(icon, cx, cy, &c, alpha, 0)

		return
	}
	mark := RowIcon{
		Item: it, Raster: rd.R, Part: part, Icon: icon,
		CX: cx, CY: cy, Size: float32(rd.IconSize()), Color: color,
	}
	mark.Color[3] = uint8(math.Round(float64(mark.Color[3]) * float64(alpha)))
	if n.SelMode != 0 {
		if it.Marked {
			mark.Selected = 1
		}
	} else if it == t.selected {
		mark.Selected = 1
	}
	t.rowIcon(t.rowIconUsr, &mark)
}

func treeUnmark(it *TreeItem) {
	it.Marked = false
	for _, kid := range it.kids {
		treeUnmark(kid)
	}
}

// Drag applies the pressed toggle value to rows crossed in the same column.
func (w *Tree) Drag(e *rasm.InputEvent) int {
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
func (w *Tree) Release(e *rasm.InputEvent) int {
	w.data.toggleCol = 0

	return 1
}

// Key handles branch expansion and parent navigation before row shortcuts.
func (w *Tree) Key(e *rasm.InputEvent) int {
	t := &w.data
	if w.Edit == nil && t.selected != nil &&
		(rasm.KeysymIs(e.Keysym, "Left") || rasm.KeysymIs(e.Keysym, "Right")) {
		treeBranchKey(w, t.selected, e)
		w.Invalidate()

		return 1
	}

	return w.State.Key(e)
}

func treeBranchKey(n *Tree, it *TreeItem, e *rasm.InputEvent) {
	if rasm.KeysymIs(e.Keysym, "Right") && len(it.kids) != 0 {
		treeOpen(n, it, true, rasm.EvShift(e))
	} else if rasm.KeysymIs(e.Keysym, "Left") {
		if it.Expanded && len(it.kids) != 0 {
			treeOpen(n, it, false, rasm.EvShift(e))
		} else if it.parent != nil {
			parent := it.parent
			n.data.selected = parent
			rasm.Emit(n, rasm.EvChange, parent.ref, float64(model{n}.Selected()), 0)
			n.ScrollIntoView()
		}
	}
}

func treeExpandAll(data any) {
	n := data.(*Tree)
	if t := &n.data; t.selected != nil {
		treeOpen(n, t.selected, true, true)
		n.Invalidate()
	}
}

func treeCollapseAll(data any) {
	n := data.(*Tree)
	if t := &n.data; t.selected != nil {
		treeOpen(n, t.selected, false, true)
		n.Invalidate()
	}
}

func treeRenameSelected(data any) {
	n := data.(*Tree)
	if row := (model{n}).Selected(); row >= 0 {
		n.BeginRename(row)
	}
}

// ContextItems offers subtree expansion, collapse and rename only for a selection.
func (w *Tree) ContextItems() []rasm.MenuItem {
	if w.data.selected == nil {
		return nil
	}

	items := []rasm.MenuItem{
		{Text: "Expand All", Checked: -1, Enabled: 1, Data: w, Fn: treeExpandAll},
		{Text: "Collapse All", Checked: -1, Enabled: 1, Data: w, Fn: treeCollapseAll},
	}
	if w.NoRename {
		if len(w.data.selected.kids) == 0 {
			return nil
		}

		return items
	}

	return append(items, rasm.MenuItem{Text: "-", Checked: -1, Enabled: 1, Data: w},
		rasm.MenuItem{Text: "Rename", Shortcut: "F2", Checked: -1, Enabled: 1, Data: w, Fn: treeRenameSelected})
}

// A 16-bit limit keeps row arithmetic within an int.
const treeMaxMetric = 1 << 16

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
		return it.Label(), true
	}

	return "", true
}

// Reset leaves the tree and its selection intact.
func (*Tree) Reset() {}

// TreeSelected returns the selected item or nil if none is selected.
func TreeSelected(n *Tree) *TreeItem {
	if n == nil {
		return nil
	}

	return n.data.selected
}

// TreeSelect sets the selected item.
func TreeSelect(n *Tree, it *TreeItem) {
	n.data.selected = it
	n.Invalidate()
}

// TreeRowCount returns the number of rows after expanding open branches.
func TreeRowCount(n *Tree) int {
	if n == nil {
		return 0
	}

	return model{n}.Count()
}

// TreeRow returns the item at a flattened row index.
func TreeRow(n *Tree, row int) *TreeItem {
	if n == nil {
		return nil
	}
	treeFlatten(n)
	t := &n.data
	if row >= 0 && row < len(t.rows) {
		return t.rows[row]
	}

	return nil
}

// RowText returns a visible row label or an empty string for an invalid index.
func (w *Tree) RowText(row int) string {
	if it := TreeRow(w, row); it != nil {
		return it.Label()
	}

	return ""
}

// TreeRowRect returns the bounds of a flattened row.
func TreeRowRect(n *Tree, row int) rasm.Rect {
	if n == nil {
		return rasm.Rect{}
	}

	return rasm.R(n.X+rowview.Pad(n), n.RowY(row), n.W-2*rowview.Pad(n)-n.BarWidth(), n.RowHeight())
}

// TreeSetRowIcon installs a custom row mark drawing callback.
func TreeSetRowIcon(n *Tree, draw RowIconFn, user any) {
	t := &n.data
	t.rowIcon = draw
	t.rowIconUsr = user
	n.Invalidate()
}

// NodeClearMarks removes custom row mark callbacks throughout the widget subtree.
func NodeClearMarks(widget rasm.Widget) {
	n := rasm.BaseOf(widget)
	if n == nil {
		return
	}
	if tree := rasm.As[*Tree](n); tree != nil {
		t := &tree.data
		t.rowIcon = nil
		t.rowIconUsr = nil
	}

	for _, kid := range n.Kids {
		NodeClearMarks(kid)
	}
}

// IconsChanged counts complete pairs of off and on icons.
func (w *Tree) IconsChanged() {
	w.data.ncolumns = len(w.ItemIcons) / 2
}

// WidgetInfo exposes hierarchical rows as a selectable tree.
func (w *Tree) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "tree", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: rasm.RoleTree}
}

type model struct{ Tree *Tree }

func (m model) Count() int {
	w := m.Tree
	treeFlatten(w)

	return len(w.data.rows)
}

func (m model) Text(row int) string {
	w := m.Tree
	treeFlatten(w)
	if row >= 0 && row < len(w.data.rows) {
		return w.data.rows[row].Label()
	}

	return ""
}

func (m model) Selected() int {
	w := m.Tree
	treeFlatten(w)

	return slices.Index(w.data.rows, w.data.selected)
}

func (m model) SelectRow(row int) {
	w := m.Tree
	t := &w.data
	treeFlatten(w)
	if row >= 0 && row < len(t.rows) {
		it := t.rows[row]
		if it != t.selected {
			w.data.selected = it
			w.Invalidate()
			rasm.Emit(w, rasm.EvChange, it.ref, float64(row), 0)
		}
	}
}

func (m model) RenameBegin(row int) {
	w := m.Tree
	t := &w.data
	treeFlatten(w)
	var it *TreeItem
	if row >= 0 && row < len(t.rows) {
		it = t.rows[row]
	}
	t.renameItem = it
}

func (m model) RenameEnd() {
	w := m.Tree
	w.data.renameItem = nil
}

func (m model) Rename(row int, text string) bool {
	w := m.Tree
	t := &w.data
	it := t.renameItem
	if it == nil {
		treeFlatten(w)
		if row >= 0 && row < len(t.rows) {
			it = t.rows[row]
		}
	}
	if it == nil {
		return false
	}
	it.label = text
	treeFlatten(w)

	for i, rowIt := range t.rows {
		if rowIt == it {
			w.RenameRow = i // the event reports the row's current position

			return true
		}
	}

	return false // the item left this tree during the edit
}

func (m model) RowH() int {
	w := m.Tree

	return w.data.rowH
}

func (m model) PressRow(row int, e *rasm.InputEvent) bool {
	w := m.Tree
	t := &w.data
	it := t.rows[row]
	ind := treeIndent(w)
	ax := w.X + rowview.Pad(w) + t.depth[row]*ind
	if len(it.kids) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(w, it, !it.Expanded, rasm.EvShift(e)) // Shift: recursively
		w.Invalidate()

		return true
	}

	for k := range t.ncolumns {
		cx := treeColX(w, k)
		if e.X >= cx && e.X < cx+rasm.RendererOf(w).Unit() {
			value := !it.Toggle(k)
			treeSetToggle(w, it, k, rasm.Btoi(value))
			t.toggleCol = k + 1
			t.toggleValue = rasm.Btoi(value)

			return true
		}
	}

	return false
}

func (m model) DrawRow(rd *rasm.Renderer, row int, r rasm.Rect, color [4]uint8) {
	w := m.Tree
	t := &w.data
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(w)
	if t.guides {
		line := rasm.RGBAAlpha(rd.Theme.Text, 0.2) // Use the text color at 20 percent opacity.
		for d := range depth {
			rd.FillF(float32(r.Xmin+d*ind)+float32(ind)*0.5, float32(r.Ymin), 1, float32(r.H()), line)
		}
	}
	ax := r.Xmin + depth*ind
	if len(it.kids) != 0 && t.rowIcon == nil {
		rd.DisclosureArrow(it, it.Expanded, float32(ax)+float32(ind)*.5, float32(r.Ymin+r.Ymax)*.5, color, 1, 0)
	} else if len(it.kids) != 0 {
		icon := icons.RightArrow
		if it.Expanded {
			icon = icons.DownArrowHlt
		}
		treeRowMark(rd, w, it, RowIconDisclosure, icon, float32(ax)+float32(ind)*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, color, 1)
	}
	right := r.Xmax
	if t.ncolumns != 0 {
		right = treeColX(w, 0)
	}
	ncols := min(16, max(len(w.Headers), len(it.Values)+1))
	xs := rowview.Columns(ncols, r.Xmin, right-r.Xmin)
	lrX := ax + ind - rasm.RendererOf(w).Pad()/2
	if t.flat {
		lrX = r.Xmin
	}
	lr := rasm.Rect{Xmin: lrX, Ymin: r.Ymin, Xmax: xs[1], Ymax: r.Ymax}
	if t.rowIcon != nil {
		// Rasm's metrics, the host's mark: the label keeps its place.
		tr := lr
		if it.Icon != nil {
			treeRowMark(rd, w, it, RowIconItem, it.Icon, rasm.TextIconCX(lr, it.Label()),
				float32(lr.Ymin)+float32(lr.H())*0.5, color, 1)
			tr.Xmin = rasm.TextLabelX(lr)
		}
		rd.TextIn(tr, it.Label(), color, rasm.AlignLeft, false)
	} else {
		rd.TextIcon(lr, it.Label(), it.Icon, color, rasm.AlignLeft, w.Enabled())
	}

	for k := 1; k < ncols && k-1 < len(it.Values); k++ {
		cr := rasm.R(xs[k], r.Ymin, xs[k+1]-xs[k], r.H())
		rd.TextIn(cr, it.Values[k-1], color, rasm.AlignLeft, false)
	}

	for k := range t.ncolumns {
		on := rasm.Btoi(it.Toggle(k))
		icon := w.ItemIconAt(k*2 + on)
		ic := rd.Theme.Text
		if on != 0 {
			ic[3] = 115
		} else {
			ic[3] = 217
		}
		rd.Icon(icon, float32(treeColX(w, k))+float32(rd.Unit())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1, 0)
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
	for _, root := range w.data.roots {
		treeUnmark(root)
	}
	w.Invalidate()
}

func (t *Tree) emitToggle(item *TreeItem, column int, value float64) {
	previous := t.toggling
	t.toggling = item
	defer func() { t.toggling = previous }()
	rasm.Emit(t, rasm.EvToggle, item.ref, float64(column), value)
}
