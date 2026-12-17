// Data views: the list, the tree (outliner) and the grid view (preview
// tiles). Faithful port of upstream kit/intern/kit_views.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// math.MaxInt32 is INT_MAX in the C.
// -- row view core ----------------------------------------------------

type rows interface {
	count() int
	text(row int) string
	selected() int
	selectRow(row int)
	renameBegin(row int)
	rename(row int, text string) bool
	renameEnd()
	pressRow(row int, e *kit.InputEvent) bool
	rowH() int
	drawRow(rd *kit.Renderer, row int, r kit.Rect, color [4]uint8)
	marked(row int) bool
	mark(row int, on bool)
	clearMarks()
}

func rvPad(nodes ...*kit.Node) int {
	rd := kit.NewRenderer()
	if len(nodes) != 0 {
		rd = kit.RendererOf(nodes[0])
	}

	return kit.IRound(0.15 * float32(rd.Unit()))
}

// rvRowH is rv_row_h: one widget unit unless the view says otherwise.
func rvRowH(n *kit.Node) int {
	h := n.Widget.(rows).rowH()
	if h > 0 {
		return h
	}

	return kit.RendererOf(n).Unit()
}

func rvHeaderH(n *kit.Node) int {
	if len(n.Shortcuts.V) > 0 {
		return kit.RendererOf(n).Unit()
	}

	return 0
}

func rvTop(n *kit.Node) int {
	return rvPad(n) + rvHeaderH(n)
}

func rvVisible(n *kit.Node) int {
	return max(1, (n.H-rvPad(n)-rvTop(n))/rvRowH(n))
}

func rvMaxScroll(n *kit.Node) int {
	return max(0, n.Widget.(rows).count()-rvVisible(n))
}

func rvRowAt(n *kit.Node, y int) int {
	if y < n.Y+rvTop(n) {
		return -1
	}
	i := (y-n.Y-rvTop(n))/rvRowH(n) + n.Scroll
	if i >= 0 && i < n.Widget.(rows).count() {
		return i
	}

	return -1
}

func rvRowY(n *kit.Node, row int) int {
	return n.Y + rvTop(n) + (row-n.Scroll)*rvRowH(n)
}

func rvBarW(n *kit.Node) int {
	if n.Flags&kit.NFNoScrollbar != 0 {
		return 0
	}
	if n.Widget.(rows).count() > rvVisible(n) {
		return kit.IRound(0.3 * float32(kit.RendererOf(n).Unit()))
	}

	return 0
}

// View reports the first row, visible count and total on axis zero.
func (w *rowView) View(axis int) (first, vis, total int) {
	n := w.BaseWidget()
	if axis == 0 {
		return n.Scroll, rvVisible(n), n.Widget.(rows).count()
	}

	return 0, 1, 1
}

// SetView sets the first row on axis zero without clamping it.
func (w *rowView) SetView(axis, first int) {
	n := w.BaseWidget()
	if axis == 0 {
		n.Scroll = first
	}
}

func rvScrollIntoView(n *kit.Node) {
	i, vis := n.Widget.(rows).selected(), rvVisible(n)
	if i < 0 {
		return
	}
	if i < n.Scroll {
		n.Scroll = i
	} else if i >= n.Scroll+vis {
		n.Scroll = i - vis + 1
	}
	kit.Invalidate(n)
}

// Measure reserves eight units of width and room for the requested rows and header.
func (w *rowView) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	total := min(int64(n.Rows)*int64(rvRowH(n))+int64(2*rvPad(n)+rvHeaderH(n)), math.MaxInt32)

	return 8 * rd.Unit(), int(total)
}

// rvColumns is rv_columns: column 0 gets the larger share.
func rvColumns(n, x0, w int) [17]int {
	var xs [17]int
	if n <= 1 {
		xs[0] = x0
		xs[1] = x0 + w

		return xs
	}
	first := 0
	if n == 2 {
		first = w / 2
	} else {
		first = int(float32(w) * 0.4)
	}
	xs[0] = x0

	xs[1] = x0 + first
	for k := 2; k <= n; k++ {
		xs[k] = xs[1] + (w-first)*(k-1)/(n-1)
	}

	return xs
}

func rvDrawHeaders(rd *kit.Renderer, n *kit.Node, x0, w int) {
	hh := rvHeaderH(n)
	if hh == 0 {
		return
	}
	ncols := min(16, len(n.Shortcuts.V))
	xs := rvColumns(ncols, x0, w)
	line := kit.RGBAAlpha(rd.Theme.Text, 0.12)
	y := n.Y + rvPad(n)
	rd.FillF(float32(x0), float32(y+hh-1), float32(w), 1, line)
	tc := rd.Theme.Text
	tc[3] = 170

	for k := range ncols {
		r := kit.R(xs[k], y, xs[k+1]-xs[k], hh)
		rd.TextIn(r, n.Shortcuts.V[k], tc, kit.AlignLeft, false)
		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

// PointerMove updates the hovered row and redraws on change.
func (w *rowView) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()
	hot := rvRowAt(n, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

func rvLeave(n *kit.Node) int {
	n.Hot = -1

	return 1
}

func rvSelectedRow(n *kit.Node, row, sel int) bool {
	if rowStateOf(n).SelMode != 0 {
		return n.Widget.(rows).marked(row)
	}

	return row == sel
}

func rowStateOf(n *kit.Node) *rowView {
	return n.Widget.(interface{ rowState() *rowView }).rowState()
}

// rvClickSelect is rv_click_select: Tk's browse/multiple/extended modes.
func rvClickSelect(n *kit.Node, row int, e *kit.InputEvent) {
	ops := n.Widget.(rows)
	selMode := rowStateOf(n).SelMode
	if selMode == 0 {
		ops.selectRow(row)

		return
	}

	active := ops.selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		ops.clearMarks()
		ops.mark(row, true)
	case selMode == 1 || kit.EvCtrl(e):
		ops.mark(row, !ops.marked(row))
	case kit.EvShift(e) && active >= 0:
		ops.clearMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			ops.mark(r, true)
		}
	default:
		ops.clearMarks()
		ops.mark(row, true)
	}
	if !kit.EvShift(e) {
		ops.selectRow(row) // the active row (Shift keeps the anchor)
	}
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, float64(row), 0)
}

// Press dispatches heading clicks and row selection unless a rename is active.
func (w *rowView) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if n.Edit != nil {
		return 1
	}
	if rvHeaderH(n) != 0 && e.Y < n.Y+rvTop(n) { // column heading: Tk's heading command
		ncols := min(16, len(n.Shortcuts.V))
		xs := rvColumns(ncols, n.X+rvPad(n), n.W-2*rvPad(n)-rvBarW(n))

		for k := range ncols {
			if e.X >= xs[k] && e.X < xs[k+1] {
				kit.Emit(n, kit.EvClick, nil, float64(k), 0)
				break
			}
		}

		return 1
	}
	ops := n.Widget.(rows)
	i := rvRowAt(n, e.Y)
	if i >= 0 && !ops.pressRow(i, e) {
		rvClickSelect(n, i, e)
	}

	return 1
}

func rvBeginRename(n *kit.Node, row int) {
	ops := n.Widget.(rows)
	rowStateOf(n).RenameRow = row
	ops.renameBegin(row)
	kit.BeginEdit(n, ops.text(row), true)
}

// Dbl begins renaming unless a row control handles the double-click.
func (w *rowView) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	ops := n.Widget.(rows)
	i := rvRowAt(n, e.Y)
	if i < 0 || ops.pressRow(i, e) {
		return 1
	}
	ops.selectRow(i)
	rvBeginRename(n, i)

	return 1
}

func rvStep(n *kit.Node, dir int) {
	ops := n.Widget.(rows)
	count := ops.count()
	if count == 0 {
		return
	}
	i := ops.selected()
	start := max(i, 0)
	ops.selectRow(kit.ClampI(start-dir, 0, count-1))
	if rowStateOf(n).SelMode >= 2 { // extended / single: the keyboard moves the selection
		ops.clearMarks()
		ops.mark(ops.selected(), true)
		kit.Emit(n, kit.EvChange, nil, float64(ops.selected()), 0)
	}
	rvScrollIntoView(n)
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *rowView) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if kit.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		rvStep(n, dir)

		return 1
	}
	ns := kit.ClampI(n.Scroll-e.Delta, 0, rvMaxScroll(n))
	if ns != n.Scroll {
		n.Scroll = ns
		kit.Invalidate(n)

		return 1
	}

	return 0
}

func rvKey(n *kit.Node, e *kit.InputEvent) int {
	if n.Edit != nil {
		return kit.EditKey(n, e)
	}
	ops := n.Widget.(rows)
	if kit.KeysymIs(e.Keysym, "Up") || kit.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if kit.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}
		rvStep(n, dir)

		return 1
	}
	if (kit.KeysymIs(e.Keysym, "Home") || kit.KeysymIs(e.Keysym, "End")) && ops.count() != 0 {
		row := ops.count() - 1
		if kit.KeysymIs(e.Keysym, "Home") {
			row = 0
		}
		ops.selectRow(row)
		rvScrollIntoView(n)

		return 1
	}
	if kit.KeysymIs(e.Keysym, "F2") && ops.selected() >= 0 {
		rvBeginRename(n, ops.selected())

		return 1
	}
	if kit.ValueKey(n, e) {
		return 1
	}

	return 0
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *rowView) FinishEdit(confirm bool) {
	n := w.BaseWidget()
	ops := n.Widget.(rows)
	renamed := false
	if confirm && n.Edit != nil && n.Edit.Text != "" {
		renamed = ops.rename(rowStateOf(n).RenameRow, n.Edit.Text)
	}
	ops.renameEnd() // release the retained target before the event
	if renamed {
		kit.Emit(n, kit.EvRename, nil, float64(rowStateOf(n).RenameRow), 0)
	}
}

// Draw clamps the scroll offset and paints the visible rows.
func (w *rowView) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	ops := n.Widget.(rows)
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	if kit.Is[*Tree](n) {
		box.Inner = rd.Theme.FileBack
	}
	if !n.Enabled() {
		box.Inner[3] /= 2
	}
	br := r
	rd.WidgetBox(&box, br, n.Corners, nil)
	p, rh, sb, count := rvPad(n), rvRowH(n), rvBarW(n), ops.count()
	n.Scroll = kit.ClampI(n.Scroll, 0, rvMaxScroll(n))
	sel := ops.selected()
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	rvDrawHeaders(rd, n, n.X+p, n.W-2*p-sb)
	if kit.Is[*Tree](n) {
		drawTreeStripes(rd, n, rh)
	}

	for i := n.Scroll; i < count; i++ {
		y := rvRowY(n, i)
		if y >= n.Y+n.H {
			break
		}
		row := kit.R(n.X+p, y, n.W-2*p-sb, rh)
		st := 0
		if rvSelectedRow(n, i, sel) {
			st |= kit.STSelect
		}
		if i == n.Hot && n.Hovered() {
			st |= kit.STHover
		}
		w := kit.WidgetState(&rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&w, row, st)
		if n.Edit != nil && i == rowStateOf(n).RenameRow {
			rd.TeDraw(n.Edit, &row, rd.Theme.ListItem.Text)
		} else {
			tc := rd.Theme.ListItem.Text
			if st&kit.STSelect != 0 {
				tc = rd.Theme.ListItem.TextSel
			}
			if !n.Enabled() {
				tc[3] /= 2
			}
			ops.drawRow(rd, i, row, tc)
		}
	}
	rd.ClipPop()
	if sb != 0 { // thin Blender scrollbar
		top := rvTop(n)
		trackH := n.H - p - top
		vis := rvVisible(n)
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(n.Y+top) + (float32(trackH)-th)*float32(n.Scroll)/float32(max(1, count-vis))
		c := kit.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(float32(n.X+n.W-sb)-float32(p)*0.5, ty, float32(sb)*0.6, th, float32(sb)*0.3, kit.CnrAll, c)
	}
}

// Blender's Outliner continues alternating rows below the last item.
func drawTreeStripes(rd *kit.Renderer, n *kit.Node, rh int) {
	color := kit.RGBA(rd.Theme.FileRowAlternate)

	start := rvRowY(n, n.Scroll|1)
	for y := start; y < n.Y+n.H; y += 2 * rh {
		rd.FillF(float32(n.X), float32(y), float32(n.W), float32(rh), color)
	}
}

// CursorAt requests a text cursor during inline renaming.
func (w *rowView) CursorAt(x, y int) int {
	n := w.BaseWidget()
	if n.Edit != nil {
		return kit.CursorText
	}

	return kit.CursorDefault
}

// -- ListView ---------------------------------------------------------

// listMarkMax bounds a mark row: C grows the slice to any index.
const listMarkMax = 1 << 20

// markIndex is the C's "mark12" key test plus atoi.
func markIndex(key string) (int, bool) {
	if len(key) < 5 || key[:4] != "mark" || key[4] < '0' || key[4] > '9' {
		return 0, false
	}

	i := 4
	for i < len(key) && key[i] >= '0' && key[i] <= '9' {
		i++
	}
	v, err := strconv.Atoi(key[4:i])

	return v, err == nil
}

// GetNum reports the selection mode, rename row or an individual mark.
func (w *List) GetNum(key string) (float64, bool) {
	switch key {
	case "selmode":
		return float64(w.SelMode), true
	case "rename_row":
		return float64(w.RenameRow), true
	}
	if row, ok := markIndex(key); ok {
		v := 0.0
		if w.marked(row) {
			v = 1
		}

		return v, true
	}

	return 0, false
}

// SetNum changes the selection mode or updates row marks.
func (w *List) SetNum(key string, v float64) bool {
	n := w.BaseWidget()

	if key == "selmode" {
		w.SelMode = int(v)
		kit.Invalidate(n)

		return true
	}
	if row, ok := markIndex(key); ok {
		w.mark(row, v != 0)

		return true
	}
	if key == "clearmarks" {
		w.clearMarks()

		return true
	}

	return false
}

// ToText returns the label at the current value index.
func (w *List) ToText() (string, bool) {
	return w.text(int(w.Value)), true
}

// -- TreeView ---------------------------------------------------------

// TreeItem is BKTreeItem: one tree row and its children.
type TreeItem struct {
	Values   kit.Strs // extra columns
	label    string
	Icon     int
	Expanded bool
	Marked   bool // multi-selection
	Toggles  uint // bit per toggle column

	parent *TreeItem
	kids   []*TreeItem
	ref    any
	tree   *kit.Node

	promoting bool // a root being detached in this pass
	compacted bool // this parent's kids were already compacted
}

type treeData struct {
	roots      []*TreeItem
	selected   *TreeItem
	renameItem *TreeItem // stable target while an edit is open
	columns    [8]int    // toggle columns: icon pairs (off, on)
	ncolumns   int
	rowIcon    RowIconFn // the host's pen for a row's two marks
	rowIconUsr any
	rowH       int  // 0: the widget unit
	indent     int  // 0: Blender's 0.7 units
	guides     bool // the hierarchy lines under expanded parents

	rows        []*TreeItem // flattened rows, rebuilt on demand
	depth       []int
	flat        bool // no item has children: rows line up with the headers
	toggleCol   int
	toggleValue int
}

func treeOf(n *kit.Node) *treeData {
	return &n.Widget.(*Tree).data
}

// TreeRoots is the tree's root items (the facade's roots getter).
func TreeRoots(n *kit.Node) []*TreeItem {
	if n == nil {
		return nil
	}
	t := treeOf(n)
	if t == nil {
		return nil
	}

	return append([]*TreeItem(nil), t.roots...)
}

func treeOwner(it *TreeItem) *kit.Node {
	for it.parent != nil {
		it = it.parent
	}

	return it.tree
}

// treeClearItems is tree_clear_items: drop a subtree's cached tree pointer.
func treeClearItems(it *TreeItem, tree *kit.Node) {
	if it.tree == tree {
		it.tree = nil
	}

	for _, kid := range it.kids {
		treeClearItems(kid, tree)
	}
}

// NewTreeItem is BK_tree_item_new.
func NewTreeItem(label string, icon int) *TreeItem {
	return &TreeItem{label: label, Icon: icon, Expanded: true}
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
		if kid.ref != nil {
		} else {
			TreeItemDestroy(kid)
		}
	}
	it.kids = nil
	it.label = ""
	it.Values.V = nil
}

// SetValues is BK_tree_item_set_values.
func (it *TreeItem) SetValues(values []string) {
	it.Values.V = append([]string(nil), values...)
}

// SetRef is BK_tree_item_set_ref.
func (it *TreeItem) SetRef(ref any) {
	it.ref = ref
}

// Ref is BK_tree_item_ref.
func (it *TreeItem) Ref() any {
	return it.ref
}

// Parent is BK_tree_item_parent.
func (it *TreeItem) Parent() *TreeItem {
	return it.parent
}

// Add is BK_tree_item_add.
// A nil child, the item itself and its ancestors are rejected; a child that
// lives elsewhere (another parent or a tree root) is moved here.
func (it *TreeItem) Add(child *TreeItem) {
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
			kit.Invalidate(owner)
		}

		return
	}
	if tree := it.tree; tree != nil {
		if t := treeOf(tree); t != nil {
			t.roots = slices.DeleteFunc(t.roots, func(r *TreeItem) bool { return r == it })
			if t.selected == it {
				treeSetSelected(tree, nil)
			}
			treeFlatten(tree)
		}
		it.tree = nil
		kit.Invalidate(tree)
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

// Clear is BK_tree_item_clear.
func (it *TreeItem) Clear() {
	for _, kid := range it.kids {
		treeItemDetach(kid)
	}
	it.kids = it.kids[:0]
}

// Set is BK_tree_item_set.
func (it *TreeItem) Set(key string, v float64) {
	switch {
	case key == "expanded":
		it.Expanded = v != 0
	case key == "marked":
		it.Marked = v != 0
	case key == "icon":
		it.Icon = int(v)
	case strings.HasPrefix(key, "toggle"):
		bit := atoiPrefix(key[6:])
		if v != 0 {
			it.Toggles |= 1 << uint(bit)
		} else {
			it.Toggles &^= 1 << uint(bit)
		}
	}
}

// Get is BK_tree_item_get.
func (it *TreeItem) Get(key string) float64 {
	switch {
	case key == "expanded":
		if it.Expanded {
			return 1
		}
	case key == "marked":
		if it.Marked {
			return 1
		}
	case key == "icon":
		return float64(it.Icon)
	case strings.HasPrefix(key, "toggle"):
		return float64((it.Toggles >> uint(atoiPrefix(key[6:]))) & 1)
	}

	return 0
}

// SetLabel is BK_tree_item_set_label.
func (it *TreeItem) SetLabel(label string) {
	it.label = label
}

// Label is BK_tree_item_label.
func (it *TreeItem) Label() string {
	return it.label
}

// ChildCount is BK_tree_item_child_count.
func (it *TreeItem) ChildCount() int {
	return len(it.kids)
}

// Child is BK_tree_item_child.
func (it *TreeItem) Child(i int) *TreeItem {
	if i >= 0 && i < len(it.kids) {
		return it.kids[i]
	}

	return nil
}

// atoiPrefix is atoi over a string that may carry trailing text.
func atoiPrefix(s string) int {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	v, _ := strconv.Atoi(s[:i])

	return v
}

func treeAddRows(tree *kit.Node, t *treeData, it *TreeItem, depth int) {
	it.tree = tree
	t.rows = append(t.rows, it)
	t.depth = append(t.depth, depth)
	if it.Expanded {
		for _, kid := range it.kids {
			treeAddRows(tree, t, kid, depth+1)
		}
	}
}

func treeFlatten(n *kit.Node) {
	t := treeOf(n)
	t.rows = t.rows[:0]
	t.depth = t.depth[:0]

	t.flat = true
	for _, root := range t.roots {
		treeAddRows(n, t, root, 0)
		t.flat = t.flat && len(root.kids) == 0
	}
}

// treeSetSelected is tree_set_selected: the selection retains the item's ref.
func treeSetSelected(n *kit.Node, it *TreeItem) {
	t := treeOf(n)
	if t.selected == it {
		return
	}
	t.selected = it
}

// Destroy clears selection and releases tree-owned roots.
func (w *Tree) Destroy() {
	n := w.BaseWidget()
	t := treeOf(n)
	if t.selected != nil {
		t.selected = nil
	}
	if t.renameItem != nil {
		t.renameItem = nil
	}

	for _, root := range t.roots {
		treeClearItems(root, n)
		if root.ref == nil {
			TreeItemDestroy(root)
		}
	}
	t.roots = nil
	t.rows = nil
	t.depth = nil
}

// TreeSetRoots is BK_tree_set_roots.
func TreeSetRoots(n *kit.Node, roots []*TreeItem) {
	t := treeOf(n)

	for _, root := range roots {
		if root.parent != nil {
			if source := treeOwner(root); source != nil && source != n {
				kit.Invalidate(source) // the source tree lost rows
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
	treeSetSelected(n, nil)
	t.roots = make([]*TreeItem, len(roots))
	copy(t.roots, roots)

	for _, root := range roots {
		root.tree = n
		root.promoting = false
	}
	treeFlatten(n)
	kit.Invalidate(n)
}

func treeIndent(n *kit.Node) int {
	ind := treeOf(n).indent
	if ind > 0 {
		return ind
	}

	return kit.IRound(0.7 * float32(kit.RendererOf(n).Unit())) // tree_view.cc: indent 0.7 units
}

func treeColX(n *kit.Node, k int) int {
	t := treeOf(n)
	right := n.X + n.W - rvPad(n) - rvBarW(n)

	return right - (t.ncolumns-k)*kit.RendererOf(n).Unit()
}

func treeSetExpanded(it *TreeItem, expanded, recursive bool) {
	it.Expanded = expanded
	if recursive {
		for _, kid := range it.kids {
			treeSetExpanded(kid, expanded, true)
		}
	}
}

func treeSetToggle(n *kit.Node, it *TreeItem, col, value int) {
	bit := uint(1) << uint(col)
	on := it.Toggles&bit != 0
	if on != (value != 0) {
		if value != 0 {
			it.Toggles |= bit
		} else {
			it.Toggles &^= bit
		}
		kit.Invalidate(n)
		kit.Emit(n, kit.EvToggle, it.ref, float64(col), float64(value))
	}
}

// treeOpen is tree_open: user expand/collapse, Tk's TreeviewOpen/Close.
func treeOpen(n *kit.Node, it *TreeItem, expanded, recursive bool) {
	was := it.Expanded
	treeSetExpanded(it, expanded, recursive)
	if was != expanded {
		b := 0.0
		if expanded {
			b = 1
		}
		kit.Emit(n, kit.EvToggle, it.ref, -1, b)
	}
}

// RowIcon parts (BK_ROW_ICON_*).
const (
	RowIconDisclosure = 0
	RowIconItem       = 1
)

// RowIcon is BKRowIcon: one of a row's marks, drawn by the host.
type RowIcon struct {
	Item     *TreeItem
	Raster   *gpu.Raster
	Part     int
	Icon     int
	CX, CY   float32
	Size     float32
	Color    [4]uint8
	Selected int
}

// RowIconFn is BKRowIconFn.
type RowIconFn func(user any, mark *RowIcon)

// treeRowMark is tree_row_mark: through the host's pen or the kit's icons.
func treeRowMark(
	rd *kit.Renderer,
	n *kit.Node,
	it *TreeItem,
	part, icon int,
	cx, cy float32,
	color [4]uint8,
	alpha float32,
) {
	t := treeOf(n)
	if icon == 0 {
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
	if rowStateOf(n).SelMode != 0 {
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
func (w *Tree) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()
	t := treeOf(n)
	if t.toggleCol != 0 { // drag down a toggle column (outliner)
		row := rvRowAt(n, e.Y)
		if row >= 0 {
			treeSetToggle(n, t.rows[row], t.toggleCol-1, t.toggleValue)
		}

		return 1
	}

	return 0
}

// Release ends the current toggle-column drag.
func (w *Tree) Release(e *kit.InputEvent) int {
	n := w.BaseWidget()
	treeOf(n).toggleCol = 0

	return 1
}

// Key handles branch expansion and parent navigation before row shortcuts.
func (w *Tree) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	t := treeOf(n)
	if n.Edit == nil && t.selected != nil &&
		(kit.KeysymIs(e.Keysym, "Left") || kit.KeysymIs(e.Keysym, "Right")) {
		treeBranchKey(n, t.selected, e)
		kit.Invalidate(n)

		return 1
	}

	return rvKey(n, e)
}

func treeBranchKey(n *kit.Node, it *TreeItem, e *kit.InputEvent) {
	if kit.KeysymIs(e.Keysym, "Right") && len(it.kids) != 0 {
		treeOpen(n, it, true, kit.EvShift(e))
	} else if kit.KeysymIs(e.Keysym, "Left") {
		if it.Expanded && len(it.kids) != 0 {
			treeOpen(n, it, false, kit.EvShift(e))
		} else if it.parent != nil {
			parent := it.parent
			treeSetSelected(n, parent)
			kit.Emit(n, kit.EvChange, parent.ref, float64(n.Widget.(*Tree).selected()), 0)
			rvScrollIntoView(n)
		}
	}
}

func treeExpandAll(data any) {
	n := data.(*kit.Node)
	if t := treeOf(n); t.selected != nil {
		treeOpen(n, t.selected, true, true)
		kit.Invalidate(n)
	}
}

func treeCollapseAll(data any) {
	n := data.(*kit.Node)
	if t := treeOf(n); t.selected != nil {
		treeOpen(n, t.selected, false, true)
		kit.Invalidate(n)
	}
}

func treeRenameSelected(data any) {
	n := data.(*kit.Node)
	if row := n.Widget.(*Tree).selected(); row >= 0 {
		rvBeginRename(n, row)
	}
}

// ContextItems offers subtree expansion, collapse and rename only for a selection.
func (w *Tree) ContextItems() []kit.MenuItem {
	n := w.BaseWidget()
	if treeOf(n).selected == nil {
		return nil
	}

	return []kit.MenuItem{
		{Text: "Expand All", Checked: -1, Enabled: 1, Data: n, Fn: treeExpandAll},
		{Text: "Collapse All", Checked: -1, Enabled: 1, Data: n, Fn: treeCollapseAll},
		{Text: "-", Checked: -1, Enabled: 1, Data: n},
		{Text: "Rename", Shortcut: "F2", Checked: -1, Enabled: 1, Data: n, Fn: treeRenameSelected},
	}
}

// BK_TREE_MAX_METRIC: a 16-bit limit keeps the row arithmetic inside an int.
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

// SetNum configures selection, row height, indentation or guide lines.
func (w *Tree) SetNum(key string, v float64) bool {
	n := w.BaseWidget()
	t := treeOf(n)

	switch key {
	case "selmode":
		w.SelMode = int(v)
		kit.Invalidate(n)

		return true
	case "row_h":
		h := treeMetric(v)
		if h != t.rowH {
			t.rowH = h
			kit.Relayout(n)
			kit.Invalidate(n)
		}

		return true
	case "indent":
		ind := treeMetric(v)
		if ind != t.indent {
			t.indent = ind
			kit.Invalidate(n)
		}

		return true
	case "guides":
		on := v != 0
		if on != t.guides {
			t.guides = on
			kit.Invalidate(n)
		}

		return true
	}

	return false
}

// GetNum reports selection settings, effective row geometry or guide visibility.
func (w *Tree) GetNum(key string) (float64, bool) {
	n := w.BaseWidget()
	t := treeOf(n)

	switch key {
	case "selmode":
		return float64(w.SelMode), true
	case "rename_row":
		return float64(w.RenameRow), true
	case "row_h":
		return float64(rvRowH(n)), true
	case "indent":
		return float64(treeIndent(n)), true
	case "guides":
		if t.guides {
			return 1, true
		}

		return 0, true
	}

	return 0, false
}

// ToText returns the selected label or an empty string when nothing is selected.
func (w *Tree) ToText() (string, bool) {
	n := w.BaseWidget()
	if t := treeOf(n); t.selected != nil {
		return t.selected.Label(), true
	}

	return "", true
}

// Reset leaves the tree and its selection intact.
func (*Tree) Reset() {} // the C's reset is empty

// TreeSelected is BK_tree_selected.
func TreeSelected(n *kit.Node) *TreeItem {
	return treeOf(n).selected
}

// TreeSelect is BK_tree_select.
func TreeSelect(n *kit.Node, it *TreeItem) {
	treeSetSelected(n, it)
	kit.Invalidate(n)
}

// TreeRowCount is BK_tree_row_count.
func TreeRowCount(n *kit.Node) int {
	return n.Widget.(*Tree).count()
}

// TreeRow is BK_tree_row.
func TreeRow(n *kit.Node, row int) *TreeItem {
	treeFlatten(n)
	t := treeOf(n)
	if row >= 0 && row < len(t.rows) {
		return t.rows[row]
	}

	return nil
}

// RowText returns a visible row label or an empty string for an invalid index.
func (w *Tree) RowText(row int) string {
	n := w.BaseWidget()
	if it := TreeRow(n, row); it != nil {
		return it.Label()
	}

	return ""
}

// TreeRowRect is BK_tree_row_rect.
func TreeRowRect(n *kit.Node, row int) kit.Rect {
	return kit.R(n.X+rvPad(n), rvRowY(n, row), n.W-2*rvPad(n)-rvBarW(n), rvRowH(n))
}

// TreeSetRowIcon is BK_tree_set_row_icon.
func TreeSetRowIcon(n *kit.Node, draw RowIconFn, user any) {
	t := treeOf(n)
	t.rowIcon = draw
	t.rowIconUsr = user
	kit.Invalidate(n)
}

// NodeClearMarks is BK_node_clear_marks.
func NodeClearMarks(n *kit.Node) {
	if n == nil {
		return
	}
	if kit.Is[*Tree](n) {
		t := treeOf(n)
		t.rowIcon = nil
		t.rowIconUsr = nil
	}

	for _, kid := range n.Kids {
		NodeClearMarks(kid)
	}
}

// IconsChanged is bk_tree_columns_from_icons.
func (w *Tree) IconsChanged() {
	n := w.BaseWidget()
	t := treeOf(n)

	t.ncolumns = min(4, len(w.ItemIconsS.V)/2)
	for i := 0; i < t.ncolumns*2 && i < len(w.ItemIcons); i++ {
		t.columns[i] = w.ItemIcons[i]
	}
}

// -- GridView (preview tiles) -----------------------------------------

type gridData struct {
	colors  [][4]float32 // per tile preview color (alpha 0 = icon)
	ncolors int
}

func gridOf(n *kit.Node) *gridData {
	return &n.Widget.(*Gridview).data
}

// SetNum sets the tile size in renderer units and requests layout.
func (w *Gridview) SetNum(key string, v float64) bool {
	if key != "tile" {
		return false
	}
	w.Tile = float32(v)
	n := w.BaseWidget()
	kit.Relayout(n)
	kit.Invalidate(n)

	return true
}

// GetNum returns the configured tile size before fallback sizing.
func (w *Gridview) GetNum(key string) (float64, bool) {
	if key != "tile" {
		return 0, false
	}

	return float64(w.Tile), true
}

func tilePx(n *kit.Node) int {
	tile := 4.0
	if v := kit.GetPropNum(n, "tile"); v > 0 {
		tile = v
	}

	return kit.IRound(float32(tile * float64(kit.RendererOf(n).Unit())))
}

func gridCols(n *kit.Node) int {
	p := kit.RendererOf(n).Pad()

	return max(1, (n.W-p)/(tilePx(n)+p))
}

func gridTile(n *kit.Node, i int) kit.Rect {
	t, p, cols := tilePx(n), kit.RendererOf(n).Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols

	return kit.R(kit.IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)), n.Y+p+(r-n.Scroll)*(t+p), t, t)
}

func gridIndexAt(n *kit.Node, x, y int) int {
	for i := range len(n.Items.V) {
		r := gridTile(n, i)
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}

	return -1
}

func gridVisibleRows(n *kit.Node) int {
	return max(1, n.H/(tilePx(n)+kit.RendererOf(n).Pad()))
}

func gridRowCount(n *kit.Node) int {
	return (len(n.Items.V) + gridCols(n) - 1) / gridCols(n)
}

// Destroy releases the tile color buffer.
func (w *Gridview) Destroy() {
	n := w.BaseWidget()
	gridOf(n).colors = nil
}

// GridviewColors returns the tile colors (the facade's preview round trip).
func GridviewColors(n *kit.Node) [][4]float32 {
	if n == nil {
		return nil
	}
	g := gridOf(n)
	out := make([][4]float32, g.ncolors)
	copy(out, g.colors[:g.ncolors])

	return out
}

// GridviewSetColors is BK_gridview_set_colors.
func GridviewSetColors(n *kit.Node, colors [][4]float32) {
	g := gridOf(n)
	g.colors = make([][4]float32, max(1, len(colors)))
	copy(g.colors, colors)
	g.ncolors = len(colors)
	kit.Invalidate(n)
}

// Measure reserves two columns and HeightUnits padded rows.
func (w *Gridview) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	t, p := tilePx(n), kit.RendererOf(n).Pad()
	width := t*2 + 3*p
	h := int(float32(n.HeightUnits)*float32(t+p) + float32(p))

	return width, h
}

// PointerMove invalidates the grid when the hovered tile changes.
func (w *Gridview) PointerMove(e *kit.InputEvent) int {
	n := w.BaseWidget()
	hot := gridIndexAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Press selects the tile under the pointer.
func (w *Gridview) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}

	return 1
}

func gridviewActivate(n *kit.Node) {
	kit.Emit(n, kit.EvActivate, nil, n.Value, 0)
}

// Dbl selects and activates the double-clicked tile.
func (w *Gridview) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
		gridviewActivate(n)
	}

	return 1
}

// Wheel scrolls by rows or steps the selection with Ctrl.
func (w *Gridview) Wheel(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if kit.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, len(n.Items.V)-1)))

		return 1
	}
	ns := kit.ClampI(n.Scroll-e.Delta, 0, max(0, gridRowCount(n)-gridVisibleRows(n)))
	if ns != n.Scroll {
		n.Scroll = ns
		kit.Invalidate(n)

		return 1
	}

	return 0
}

// Key moves by tile or row with arrow keys and reveals the selection.
func (w *Gridview) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	move := 0

	switch {
	case kit.KeysymIs(e.Keysym, "Left"):
		move = -1
	case kit.KeysymIs(e.Keysym, "Right"):
		move = 1
	case kit.KeysymIs(e.Keysym, "Up"):
		move = -gridCols(n)
	case kit.KeysymIs(e.Keysym, "Down"):
		move = gridCols(n)
	}
	if move != 0 && len(n.Items.V) != 0 {
		n.SetValue(float64(kit.ClampI(int(n.Value)+move, 0, len(n.Items.V)-1)))
		r := int(n.Value) / gridCols(n)
		vis := gridVisibleRows(n)
		n.Scroll = min(max(n.Scroll, r-vis+1), r)

		return 1
	}
	if kit.ValueKey(n, e) {
		return 1
	}

	return 0
}

// Draw paints visible tile previews and labels.
func (grid *Gridview) Draw(rd *kit.Renderer) {
	n := grid.BaseWidget()
	g := gridOf(n)
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, n.Corners, nil)
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	uu := float32(rd.Unit())

	for i := range len(n.Items.V) {
		t := gridTile(n, i)
		if t.Ymax < n.Y || t.Ymin > n.Y+n.H {
			continue
		}
		sel := i == int(n.Value)
		hot := i == n.Hot && n.Hovered()
		st := 0
		if sel {
			st = kit.STSelect
		}
		w := kit.WidgetState(&rd.Theme.ListItem, st)
		if !sel {
			// preview tiles keep a subtle background (BUT_ICON_PREVIEW)
			w.Inner[0], w.Inner[1], w.Inner[2] = rd.Theme.Text[0], rd.Theme.Text[1], rd.Theme.Text[2]
			if hot {
				w.Inner[3] = 28
			} else {
				w.Inner[3] = 11
			}
		}
		rd.WidgetListItemBut(&w, t, 0)
		pad := 0.35 * uu
		pw, ph := float32(t.W())-2*pad, float32(t.H())-2*pad-uu
		if i < g.ncolors && g.colors[i][3] > 0 {
			rd.RoundBox(float32(t.Xmin)+pad, float32(t.Ymin)+pad, pw, ph, 0.2*uu, kit.CnrAll, g.colors[i])
		} else {
			icon := 0
			icon = n.ItemIcon(i)
			rd.Icon(icon, float32(t.Xmin)+float32(t.W())*0.5,
				float32(t.Ymin)+pad+ph*0.5, nil, 1, min(pw, ph)*0.6)
		}
		lr := kit.R(t.Xmin, t.Ymax-int(1.15*uu), t.W(), int(uu))
		col := rd.Theme.ListItem.Text
		if sel {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIn(lr, n.Items.V[i], col, kit.AlignCenter, false)
	}
	rd.ClipPop()
}

// ToText returns the selected label or an empty string for an invalid index.
func (w *Gridview) ToText() (string, bool) {
	n := w.BaseWidget()
	if i := int(n.Value); i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i], true
	}

	return "", true
}

func gridviewStep(n *kit.Node, dir int) {
	n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, max(0, len(n.Items.V)-1))))
}

type rowView struct {
	kit.Base
	kit.IconItems
	SelMode   int
	RenameRow int
}

// List presents scrollable rows with optional selection marks.
type List struct {
	rowView
	Marks []byte
}

// Tree presents expandable items as a flattened sequence of visible rows.
type Tree struct {
	rowView
	data treeData
}

// Gridview lays out selectable previews in scrollable rows of square tiles.
type Gridview struct {
	kit.Base
	kit.IconItems
	Tile float32
	data gridData
}

// Leave clears the hovered row.
func (w *rowView) Leave() int {
	return rvLeave(w.BaseWidget())
}

// Leave clears the hovered tile.
func (w *Gridview) Leave() int {
	return rvLeave(w.BaseWidget())
}

// Key handles row navigation and inline editing shortcuts.
func (w *List) Key(e *kit.InputEvent) int {
	return rvKey(w.BaseWidget(), e)
}

// StepBy moves toward earlier rows for positive steps and reveals the selection.
func (w *rowView) StepBy(dir int) {
	rvStep(w.BaseWidget(), dir)
}

// StepBy moves toward earlier items for positive steps and clamps at the ends.
func (w *Gridview) StepBy(dir int) {
	gridviewStep(w.BaseWidget(), dir)
}

// Activate emits an activation event with the current tile index.
func (w *Gridview) Activate() {
	gridviewActivate(w.BaseWidget())
}

// WidgetInfo exposes the rows as an interactive list box.
func (w *List) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "list", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox}
}

func (w *List) count() int {
	return len(w.Items.V)
}

func (w *List) text(row int) string {
	if row >= 0 && row < len(w.Items.V) {
		return w.Items.V[row]
	}

	return ""
}

func (w *List) selected() int {
	if len(w.Items.V) != 0 {
		return int(w.Value)
	}

	return -1
}

func (w *List) selectRow(row int) {
	w.SetValue(float64(row))
}

func (w *List) rename(row int, text string) bool {
	if row < 0 || row >= len(w.Items.V) {
		return false
	}
	w.Items.V[row] = text

	return true
}

func (w *List) drawRow(rd *kit.Renderer, row int, r kit.Rect, color [4]uint8) {
	icon := 0
	if row < len(w.ItemIcons) {
		icon = w.ItemIcons[row]
	}
	rd.TextIcon(r, w.Items.V[row], icon, color, kit.AlignLeft, w.Enabled())
}

func (w *List) marked(row int) bool {
	return row >= 0 && row < len(w.Marks) && w.Marks[row] != 0
}

func (w *List) mark(row int, on bool) {
	if row < 0 || row >= listMarkMax {
		return
	}
	if row >= len(w.Marks) {
		count := min(max(row+1, len(w.Items.V)), listMarkMax)
		grown := make([]byte, count)
		copy(grown, w.Marks)
		w.Marks = grown
	}
	if on {
		w.Marks[row] = 1
	} else {
		w.Marks[row] = 0
	}
	w.Invalidate()
}

func (w *List) clearMarks() {
	clear(w.Marks)
	w.Invalidate()
}

func (*List) rowH() int {
	return 0
}

func (*List) pressRow(int, *kit.InputEvent) bool {
	return false
}

func (*List) renameBegin(int) {}

func (*List) renameEnd() {}

// WidgetInfo exposes hierarchical rows as a selectable tree.
func (w *Tree) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "tree", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleTree}
}

func (w *Tree) count() int {
	n := &w.Base
	treeFlatten(n)

	return len(treeOf(n).rows)
}

func (w *Tree) text(row int) string {
	n := &w.Base
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		return treeOf(n).rows[row].Label()
	}

	return ""
}

func (w *Tree) selected() int {
	n := &w.Base
	t := treeOf(n)
	treeFlatten(n)

	for i, it := range t.rows {
		if it == t.selected {
			return i
		}
	}

	return -1
}

func (w *Tree) selectRow(row int) {
	n := &w.Base
	t := treeOf(n)
	treeFlatten(n)
	if row >= 0 && row < len(t.rows) {
		it := t.rows[row]
		if it != t.selected {
			treeSetSelected(n, it)
			kit.Invalidate(n)
			kit.Emit(n, kit.EvChange, it.ref, float64(row), 0)
		}
	}
}

func (w *Tree) renameBegin(row int) {
	n := &w.Base
	t := treeOf(n)
	treeFlatten(n)
	var it *TreeItem
	if row >= 0 && row < len(t.rows) {
		it = t.rows[row]
	}
	t.renameItem = it
}

func (w *Tree) renameEnd() {
	n := &w.Base
	t := treeOf(n)
	if t.renameItem != nil {
		t.renameItem = nil
	}
}

func (w *Tree) rename(row int, text string) bool {
	n := &w.Base
	t := treeOf(n)
	it := t.renameItem
	if it == nil {
		treeFlatten(n)
		if row >= 0 && row < len(t.rows) {
			it = t.rows[row]
		}
	}
	if it == nil {
		return false
	}
	it.label = text
	treeFlatten(n)

	for i, rowIt := range t.rows {
		if rowIt == it {
			w.RenameRow = i // the event reports the row's current position

			return true
		}
	}

	return false // the item left this tree during the edit
}

func (w *Tree) rowH() int {
	n := &w.Base

	return treeOf(n).rowH
}

func (w *Tree) pressRow(row int, e *kit.InputEvent) bool {
	n := &w.Base
	t := treeOf(n)
	it := t.rows[row]
	ind := treeIndent(n)
	ax := n.X + rvPad(n) + t.depth[row]*ind
	if len(it.kids) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(n, it, !it.Expanded, kit.EvShift(e)) // Shift: recursively
		kit.Invalidate(n)

		return true
	}

	for k := range t.ncolumns {
		cx := treeColX(n, k)
		if e.X >= cx && e.X < cx+kit.RendererOf(n).Unit() {
			value := (it.Toggles>>uint(k))&1 == 0
			treeSetToggle(n, it, k, kit.Btoi(value))
			t.toggleCol = k + 1
			t.toggleValue = kit.Btoi(value)

			return true
		}
	}

	return false
}

func (w *Tree) drawRow(rd *kit.Renderer, row int, r kit.Rect, color [4]uint8) {
	n := &w.Base
	t := treeOf(n)
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(n)
	if t.guides {
		line := kit.RGBAAlpha(rd.Theme.Text, 0.2) // tree_view.cc: TH_TEXT at alpha 0.2
		for d := range depth {
			rd.FillF(float32(r.Xmin+d*ind)+float32(ind)*0.5, float32(r.Ymin), 1, float32(r.H()), line)
		}
	}
	ax := r.Xmin + depth*ind
	if len(it.kids) != 0 {
		// Blender's Outliner uses open chevrons instead of kit_views.c's filled triangles.
		icon := kit.IconsLookup("RIGHTARROW")
		if it.Expanded {
			icon = kit.IconsLookup("DOWNARROW_HLT")
		}
		treeRowMark(rd, n, it, RowIconDisclosure, icon, float32(ax)+float32(ind)*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, color, 1)
	}
	right := r.Xmax
	if t.ncolumns != 0 {
		right = treeColX(n, 0)
	}
	ncols := min(16, max(len(n.Shortcuts.V), len(it.Values.V)+1))
	xs := rvColumns(ncols, r.Xmin, right-r.Xmin)
	lrX := ax + ind - kit.RendererOf(n).Pad()/2
	if t.flat {
		lrX = r.Xmin
	}
	lr := kit.Rect{Xmin: lrX, Ymin: r.Ymin, Xmax: xs[1], Ymax: r.Ymax}
	if t.rowIcon != nil {
		// The kit's metrics, the host's mark: the label keeps its place.
		tr := lr
		if it.Icon != 0 {
			treeRowMark(rd, n, it, RowIconItem, it.Icon, kit.TextIconCX(lr, it.Label()),
				float32(lr.Ymin)+float32(lr.H())*0.5, color, 1)
			tr.Xmin = kit.TextLabelX(lr)
		}
		rd.TextIn(tr, it.Label(), color, kit.AlignLeft, false)
	} else {
		rd.TextIcon(lr, it.Label(), it.Icon, color, kit.AlignLeft, n.Enabled())
	}

	for k := 1; k < ncols && k-1 < len(it.Values.V); k++ {
		cr := kit.R(xs[k], r.Ymin, xs[k+1]-xs[k], r.H())
		rd.TextIn(cr, it.Values.V[k-1], color, kit.AlignLeft, false)
	}

	for k := range t.ncolumns {
		on := int((it.Toggles >> uint(k)) & 1)
		icon := t.columns[k*2+on]
		ic := rd.Theme.Text
		if on != 0 {
			ic[3] = 115
		} else {
			ic[3] = 217
		}
		rd.Icon(icon, float32(treeColX(n, k))+float32(rd.Unit())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1, 0)
	}
}

func (w *Tree) marked(row int) bool {
	n := &w.Base
	treeFlatten(n)

	return row >= 0 && row < len(treeOf(n).rows) && treeOf(n).rows[row].Marked
}

func (w *Tree) mark(row int, on bool) {
	n := &w.Base
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		treeOf(n).rows[row].Marked = on
		kit.Invalidate(n)
	}
}

func (w *Tree) clearMarks() {
	n := &w.Base
	for _, root := range treeOf(n).roots {
		treeUnmark(root)
	}
	kit.Invalidate(n)
}

// WidgetInfo exposes the selectable tiles as a list box.
func (w *Gridview) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "gridview", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox}
}

// A11yItem exposes a visible row as a list option or tree item.
func (w *rowView) A11yItem(i int, r *kit.A11yNode) bool {
	n := w.BaseWidget()
	ops := n.Widget.(rows)
	row := n.Scroll + i
	if i >= rvVisible(n) || row >= ops.count() {
		return false
	}
	if kit.Is[*Tree](n) {
		r.Role = kit.RoleTreeItem
	} else {
		r.Role = kit.RoleListBoxOption
	}
	r.Name = ops.text(row)
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if rvSelectedRow(n, row, ops.selected()) {
		r.Flags |= kit.A11ySelected
	}
	r.X = float32(n.X)
	r.Y = float32(rvRowY(n, row))
	r.W = float32(n.W - rvBarW(n))
	r.H = float32(rvRowH(n))

	return true
}

// A11yDo selects a row relative to the first visible row on an accessibility click.
func (w *rowView) A11yDo(item, action int) int {
	n := w.BaseWidget()
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	rvClickSelect(n, n.Scroll+item, &kit.InputEvent{})

	return 1
}

func (w *rowView) rowState() *rowView {
	return w
}
