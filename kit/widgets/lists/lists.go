// Data views: the list, the tree (outliner) and the grid view (preview
// tiles). Faithful port of upstream kit/intern/kit_views.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package lists

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// math.MaxInt32 is INT_MAX in the C.
// -- row view core ----------------------------------------------------

// rowOps is RowOps: what a row view's class describes.
type rowOps struct {
	count       func(n *kit.Node) int
	text        func(n *kit.Node, row int) string
	selected    func(n *kit.Node) int
	selectRow   func(n *kit.Node, row int)
	renameBegin func(n *kit.Node, row int)
	rename      func(n *kit.Node, row int, text string) bool
	renameEnd   func(n *kit.Node)
	pressRow    func(n *kit.Node, row int, e *kit.InputEvent) bool
	rowH        func(n *kit.Node) int
	drawRow     func(rd *kit.Renderer, n *kit.Node, row int, r kit.Rect, color [4]uint8)
	marked      func(n *kit.Node, row int) bool
	mark        func(n *kit.Node, row int, on bool)
	clearMarks  func(n *kit.Node)
}

func rowOpsOf(n *kit.Node) *rowOps {
	if n.Class.Has(kit.CapTree) {
		return &gTreeOps
	}
	return &gListOps
}

func rvPad() int { return kit.IRound(0.15 * float32(kit.Unit())) }

// rvRowH is rv_row_h: one widget unit unless the view says otherwise.
func rvRowH(n *kit.Node) int {
	ops := rowOpsOf(n)
	h := 0
	if ops.rowH != nil {
		h = ops.rowH(n)
	}
	if h > 0 {
		return h
	}
	return kit.Unit()
}

func rvHeaderH(n *kit.Node) int {
	if len(n.Shortcuts.V) > 0 {
		return kit.Unit()
	}
	return 0
}

func rvTop(n *kit.Node) int { return rvPad() + rvHeaderH(n) }

func rvVisible(n *kit.Node) int {
	return max(1, (n.H-rvPad()-rvTop(n))/rvRowH(n))
}

func rvMaxScroll(n *kit.Node) int {
	return max(0, rowOpsOf(n).count(n)-rvVisible(n))
}

func rvRowAt(n *kit.Node, y int) int {
	if y < n.Y+rvTop(n) {
		return -1
	}
	i := (y-n.Y-rvTop(n))/rvRowH(n) + n.Scroll
	if i >= 0 && i < rowOpsOf(n).count(n) {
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
	if rowOpsOf(n).count(n) > rvVisible(n) {
		return kit.IRound(0.3 * float32(kit.Unit()))
	}
	return 0
}

func rvView(n *kit.Node, axis int) (first, vis, total int) {
	if axis == 0 {
		return n.Scroll, rvVisible(n), rowOpsOf(n).count(n)
	}
	return 0, 1, 1
}

func rvSetView(n *kit.Node, axis, first int) {
	if axis == 0 {
		n.Scroll = first
	}
}

func rvScrollIntoView(n *kit.Node) {
	i, vis := rowOpsOf(n).selected(n), rvVisible(n)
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

func rvMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	total := int64(n.Rows)*int64(rvRowH(n)) + int64(2*rvPad()+rvHeaderH(n))
	if total > math.MaxInt32 {
		total = math.MaxInt32
	}
	return 8 * kit.Unit(), int(total)
}

// rvColumns is rv_columns: column 0 gets the larger share.
func rvColumns(n int, x0, w int, xs *[17]int) {
	if n <= 1 {
		xs[0] = x0
		xs[1] = x0 + w
		return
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
}

func rvDrawHeaders(rd *kit.Renderer, n *kit.Node, x0, w int) {
	hh := rvHeaderH(n)
	if hh == 0 {
		return
	}
	var xs [17]int
	ncols := min(16, len(n.Shortcuts.V))
	rvColumns(ncols, x0, w, &xs)
	line := kit.RGBAAlpha(rd.Theme.Text, 0.12)
	y := n.Y + rvPad()
	rd.FillF(float32(x0), float32(y+hh-1), float32(w), 1, line)
	tc := rd.Theme.Text
	tc[3] = 170
	for k := 0; k < ncols; k++ {
		r := kit.R(xs[k], y, xs[k+1]-xs[k], hh)
		rd.TextIn(r, n.Shortcuts.V[k], tc, kit.AlignLeft, false)
		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func rvMove(n *kit.Node, e *kit.InputEvent) int {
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
	if n.SelMode != 0 {
		return rowOpsOf(n).marked(n, row)
	}
	return row == sel
}

// rvClickSelect is rv_click_select: Tk's browse/multiple/extended modes.
func rvClickSelect(n *kit.Node, row int, e *kit.InputEvent) {
	ops := rowOpsOf(n)
	if n.SelMode == 0 {
		ops.selectRow(n, row)
		return
	}
	active := ops.selected(n)
	switch {
	case n.SelMode == 3: // single, shown with marks (can be cleared)
		ops.clearMarks(n)
		ops.mark(n, row, true)
	case n.SelMode == 1 || kit.EvCtrl(e):
		ops.mark(n, row, !ops.marked(n, row))
	case kit.EvShift(e) && active >= 0:
		ops.clearMarks(n)
		for r := min(active, row); r <= max(active, row); r++ {
			ops.mark(n, r, true)
		}
	default:
		ops.clearMarks(n)
		ops.mark(n, row, true)
	}
	if !kit.EvShift(e) {
		ops.selectRow(n, row) // the active row (Shift keeps the anchor)
	}
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, float64(row), 0)
}

func rvPress(n *kit.Node, e *kit.InputEvent) int {
	if n.Edit != nil {
		return 1
	}
	if rvHeaderH(n) != 0 && e.Y < n.Y+rvTop(n) { // column heading: Tk's heading command
		var xs [17]int
		ncols := min(16, len(n.Shortcuts.V))
		rvColumns(ncols, n.X+rvPad(), n.W-2*rvPad()-rvBarW(n), &xs)
		for k := 0; k < ncols; k++ {
			if e.X >= xs[k] && e.X < xs[k+1] {
				kit.Emit(n, kit.EvClick, nil, float64(k), 0)
				break
			}
		}
		return 1
	}
	ops := rowOpsOf(n)
	i := rvRowAt(n, e.Y)
	if i >= 0 && !(ops.pressRow != nil && ops.pressRow(n, i, e)) {
		rvClickSelect(n, i, e)
	}
	return 1
}

func rvBeginRename(n *kit.Node, row int) {
	ops := rowOpsOf(n)
	n.RenameRow = row
	if ops.renameBegin != nil {
		ops.renameBegin(n, row)
	}
	kit.BeginEdit(n, ops.text(n, row), true)
}

func rvDbl(n *kit.Node, e *kit.InputEvent) int {
	ops := rowOpsOf(n)
	i := rvRowAt(n, e.Y)
	if i < 0 || (ops.pressRow != nil && ops.pressRow(n, i, e)) {
		return 1
	}
	ops.selectRow(n, i)
	rvBeginRename(n, i)
	return 1
}

func rvStep(n *kit.Node, dir int) {
	ops := rowOpsOf(n)
	count := ops.count(n)
	if count == 0 {
		return
	}
	i := ops.selected(n)
	start := 0
	if i >= 0 {
		start = i
	}
	ops.selectRow(n, kit.ClampI(start-dir, 0, count-1))
	if n.SelMode >= 2 { // extended / single: the keyboard moves the selection
		ops.clearMarks(n)
		ops.mark(n, ops.selected(n), true)
		kit.Emit(n, kit.EvChange, nil, float64(ops.selected(n)), 0)
	}
	rvScrollIntoView(n)
}

func rvWheel(n *kit.Node, e *kit.InputEvent) int {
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
	ops := rowOpsOf(n)
	if kit.KeysymIs(e.Keysym, "Up") || kit.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if kit.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}
		rvStep(n, dir)
		return 1
	}
	if (kit.KeysymIs(e.Keysym, "Home") || kit.KeysymIs(e.Keysym, "End")) && ops.count(n) != 0 {
		row := ops.count(n) - 1
		if kit.KeysymIs(e.Keysym, "Home") {
			row = 0
		}
		ops.selectRow(n, row)
		rvScrollIntoView(n)
		return 1
	}
	if kit.KeysymIs(e.Keysym, "F2") && ops.selected(n) >= 0 {
		rvBeginRename(n, ops.selected(n))
		return 1
	}
	if kit.ValueKey(n, e) {
		return 1
	}
	return 0
}

func rvFinish(n *kit.Node, confirm bool) {
	ops := rowOpsOf(n)
	renamed := false
	if confirm && n.Edit != nil && n.Edit.Text != "" {
		renamed = ops.rename(n, n.RenameRow, n.Edit.Text)
	}
	if ops.renameEnd != nil {
		ops.renameEnd(n) // release the retained target before the event
	}
	if renamed {
		kit.Emit(n, kit.EvRename, nil, float64(n.RenameRow), 0)
	}
}

func rvDraw(rd *kit.Renderer, n *kit.Node) {
	ops := rowOpsOf(n)
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	if !n.Enabled() {
		box.Inner[3] /= 2
	}
	br := r
	rd.WidgetBox(&box, br, n.Corners, nil)
	p, rh, sb, count := rvPad(), rvRowH(n), rvBarW(n), ops.count(n)
	n.Scroll = kit.ClampI(n.Scroll, 0, rvMaxScroll(n))
	sel := ops.selected(n)
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	rvDrawHeaders(rd, n, n.X+p, n.W-2*p-sb)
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
		var w kit.WCol
		kit.WidgetState(&w, &rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&w, row, st)
		if n.Edit != nil && i == n.RenameRow {
			rd.TeDraw(n.Edit, &row, rd.Theme.ListItem.Text)
		} else {
			tc := rd.Theme.ListItem.Text
			if st&kit.STSelect != 0 {
				tc = rd.Theme.ListItem.TextSel
			}
			if !n.Enabled() {
				tc[3] /= 2
			}
			ops.drawRow(rd, n, i, row, tc)
		}
	}
	rd.ClipPop()
	if sb != 0 { // thin Blender scrollbar
		top := rvTop(n)
		trackH := n.H - p - top
		vis := rvVisible(n)
		th := max(float32(kit.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(n.Y+top) + (float32(trackH)-th)*float32(n.Scroll)/float32(max(1, count-vis))
		c := kit.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(float32(n.X+n.W-sb)-float32(p)*0.5, ty, float32(sb)*0.6, th, float32(sb)*0.3, kit.CnrAll, c)
	}
}

func rvCursor(n *kit.Node, x, y int) int {
	if n.Edit != nil {
		return kit.CursorText
	}
	return kit.CursorDefault
}

// -- ListView ---------------------------------------------------------

func listCount(n *kit.Node) int { return len(n.Items.V) }

func listText(n *kit.Node, row int) string {
	if row >= 0 && row < len(n.Items.V) {
		return n.Items.V[row]
	}
	return ""
}

func listSelected(n *kit.Node) int {
	if len(n.Items.V) != 0 {
		return int(n.Value)
	}
	return -1
}

func listSelect(n *kit.Node, row int) { n.SetValue(float64(row)) }

func listRename(n *kit.Node, row int, text string) bool {
	if row < 0 || row >= len(n.Items.V) {
		return false
	}
	n.Items.V[row] = text
	return true
}

func listDrawRow(rd *kit.Renderer, n *kit.Node, row int, r kit.Rect, color [4]uint8) {
	icon := 0
	if row < len(n.ItemIcons) {
		icon = n.ItemIcons[row]
	}
	rd.TextIcon(r, n.Items.V[row], icon, color, kit.AlignLeft, n.Enabled())
}

func listMarked(n *kit.Node, row int) bool {
	return row >= 0 && row < len(n.Marks) && n.Marks[row] != 0
}

// listMarkMax bounds a mark row: C grows the slice to any index.
const listMarkMax = 1 << 20

func listMark(n *kit.Node, row int, on bool) {
	if row < 0 || row >= listMarkMax {
		return
	}
	if row >= len(n.Marks) {
		count := min(max(row+1, len(n.Items.V)), listMarkMax)
		grown := make([]byte, count)
		copy(grown, n.Marks)
		n.Marks = grown
	}
	if on {
		n.Marks[row] = 1
	} else {
		n.Marks[row] = 0
	}
	kit.Invalidate(n)
}

func listClearMarks(n *kit.Node) {
	for i := range n.Marks {
		n.Marks[i] = 0
	}
	kit.Invalidate(n)
}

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

func listGetNum(n *kit.Node, key string) (float64, bool) {
	if row, ok := markIndex(key); ok {
		v := 0.0
		if listMarked(n, row) {
			v = 1
		}
		return v, true
	}
	return 0, false
}

func listSetNum(n *kit.Node, key string, v float64) bool {
	if row, ok := markIndex(key); ok {
		listMark(n, row, v != 0)
		return true
	}
	if key == "clearmarks" {
		listClearMarks(n)
		return true
	}
	return false
}

func listToText(n *kit.Node) (string, bool) { return listText(n, int(n.Value)), true }

func listInit(n *kit.Node) {
	n.Flags |= kit.NFHasMin | kit.NFInteger
	n.Vmin = 0
}

var gListOps = rowOps{
	count:      listCount,
	text:       listText,
	selected:   listSelected,
	selectRow:  listSelect,
	rename:     listRename,
	drawRow:    listDrawRow,
	marked:     listMarked,
	mark:       listMark,
	clearMarks: listClearMarks,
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

func treeOf(n *kit.Node) *treeData { return n.Ext.(*treeData) }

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

// TreeItemFree is BK_tree_item_free.
func TreeItemFree(it *TreeItem) {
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
			TreeItemFree(kid)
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
func (it *TreeItem) SetRef(ref any) { it.ref = ref }

// Ref is BK_tree_item_ref.
func (it *TreeItem) Ref() any { return it.ref }

// Parent is BK_tree_item_parent.
func (it *TreeItem) Parent() *TreeItem { return it.parent }

// Add is BK_tree_item_add.
func (it *TreeItem) Add(child *TreeItem) {
	if it.kids == nil {
		it.kids = make([]*TreeItem, 0, 4)
	}
	it.kids = append(it.kids, child)
	child.parent = it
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
func (it *TreeItem) SetLabel(label string) { it.label = label }

// Label is BK_tree_item_label.
func (it *TreeItem) Label() string { return it.label }

// ChildCount is BK_tree_item_child_count.
func (it *TreeItem) ChildCount() int { return len(it.kids) }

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

func treeInit(n *kit.Node) {
	n.Ext = &treeData{guides: true}
	n.Rows = 8
}

// treeSetSelected is tree_set_selected: the selection retains the item's ref.
func treeSetSelected(n *kit.Node, it *TreeItem) {
	t := treeOf(n)
	if t.selected == it {
		return
	}
	if it != nil {
	}
	if t.selected != nil {
	}
	t.selected = it
}

func treeFree(n *kit.Node) {
	t := treeOf(n)
	if t.selected != nil {
		t.selected = nil
	}
	if t.renameItem != nil {
		t.renameItem = nil
	}
	for _, root := range t.roots {
		treeClearItems(root, n)
		if root.ref != nil {
		} else {
			TreeItemFree(root)
		}
	}
	t.roots = nil
	t.rows = nil
	t.depth = nil
	n.Ext = nil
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
		if root.ref != nil {
			// the tree's hold; the caller owns the item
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

func treeCount(n *kit.Node) int {
	treeFlatten(n)
	return len(treeOf(n).rows)
}

func treeText(n *kit.Node, row int) string {
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		return treeOf(n).rows[row].Label()
	}
	return ""
}

func treeSelected(n *kit.Node) int {
	t := treeOf(n)
	treeFlatten(n)
	for i, it := range t.rows {
		if it == t.selected {
			return i
		}
	}
	return -1
}

func treeSelect(n *kit.Node, row int) {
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

func treeRenameBegin(n *kit.Node, row int) {
	t := treeOf(n)
	treeFlatten(n)
	var it *TreeItem
	if row >= 0 && row < len(t.rows) {
		it = t.rows[row]
	}
	if it != nil {
	}
	if t.renameItem != nil {
	}
	t.renameItem = it
}

func treeRenameEnd(n *kit.Node) {
	t := treeOf(n)
	if t.renameItem != nil {
		t.renameItem = nil
	}
}

func treeRename(n *kit.Node, row int, text string) bool {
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
			n.RenameRow = i // the event reports the row's current position
			return true
		}
	}
	return false // the item left this tree during the edit
}

func treeRowH(n *kit.Node) int { return treeOf(n).rowH }

func treeIndent(n *kit.Node) int {
	ind := treeOf(n).indent
	if ind > 0 {
		return ind
	}
	return kit.IRound(0.7 * float32(kit.Unit())) // tree_view.cc: indent 0.7 units
}

func treeColX(n *kit.Node, k int) int {
	t := treeOf(n)
	right := n.X + n.W - rvPad() - rvBarW(n)
	return right - (t.ncolumns-k)*kit.Unit()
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

func treePressRow(n *kit.Node, row int, e *kit.InputEvent) bool {
	t := treeOf(n)
	it := t.rows[row]
	ind := treeIndent(n)
	ax := n.X + rvPad() + t.depth[row]*ind
	if len(it.kids) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(n, it, !it.Expanded, kit.EvShift(e)) // Shift: recursively
		kit.Invalidate(n)
		return true
	}
	for k := 0; k < t.ncolumns; k++ {
		cx := treeColX(n, k)
		if e.X >= cx && e.X < cx+kit.Unit() {
			value := !((it.Toggles>>uint(k))&1 != 0)
			treeSetToggle(n, it, k, kit.Btoi(value))
			t.toggleCol = k + 1
			t.toggleValue = kit.Btoi(value)
			return true
		}
	}
	return false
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
func treeRowMark(rd *kit.Renderer, n *kit.Node, it *TreeItem, part, icon int, cx, cy float32, color [4]uint8, alpha float32) {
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
		CX: cx, CY: cy, Size: float32(kit.IconSize()), Color: color,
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

func treeDrawRow(rd *kit.Renderer, n *kit.Node, row int, r kit.Rect, color [4]uint8) {
	t := treeOf(n)
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(n)
	if t.guides {
		line := kit.RGBAAlpha(rd.Theme.Text, 0.2) // tree_view.cc: TH_TEXT at alpha 0.2
		for d := 0; d < depth; d++ {
			rd.FillF(float32(r.Xmin+d*ind)+float32(ind)*0.5, float32(r.Ymin), 1, float32(r.H()), line)
		}
	}
	ax := r.Xmin + depth*ind
	if len(it.kids) != 0 {
		icon := kit.IconsLookup("DISCLOSURE_TRI_RIGHT")
		if it.Expanded {
			icon = kit.IconsLookup("DISCLOSURE_TRI_DOWN")
		}
		treeRowMark(rd, n, it, RowIconDisclosure, icon, float32(ax)+float32(ind)*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, color, 0.8)
	}
	right := r.Xmax
	if t.ncolumns != 0 {
		right = treeColX(n, 0)
	}
	var xs [17]int
	ncols := min(16, max(len(n.Shortcuts.V), len(it.Values.V)+1))
	rvColumns(ncols, r.Xmin, right-r.Xmin, &xs)
	lrX := ax + ind - kit.Pad()/2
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
	for k := 0; k < t.ncolumns; k++ {
		on := int((it.Toggles >> uint(k)) & 1)
		icon := t.columns[k*2+on]
		ic := rd.Theme.Text
		if on != 0 {
			ic[3] = 115
		} else {
			ic[3] = 217
		}
		rd.Icon(icon, float32(treeColX(n, k))+float32(kit.Unit())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1, 0)
	}
}

func treeMarked(n *kit.Node, row int) bool {
	treeFlatten(n)
	return row >= 0 && row < len(treeOf(n).rows) && treeOf(n).rows[row].Marked
}

func treeMark(n *kit.Node, row int, on bool) {
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		treeOf(n).rows[row].Marked = on
		kit.Invalidate(n)
	}
}

func treeUnmark(it *TreeItem) {
	it.Marked = false
	for _, kid := range it.kids {
		treeUnmark(kid)
	}
}

func treeClearMarks(n *kit.Node) {
	for _, root := range treeOf(n).roots {
		treeUnmark(root)
	}
	kit.Invalidate(n)
}

var gTreeOps rowOps

func treeDrag(n *kit.Node, e *kit.InputEvent) int {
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

func treeRelease(n *kit.Node, e *kit.InputEvent) int {
	treeOf(n).toggleCol = 0
	return 1
}

func treeKey(n *kit.Node, e *kit.InputEvent) int {
	t := treeOf(n)
	if n.Edit == nil && t.selected != nil &&
		(kit.KeysymIs(e.Keysym, "Left") || kit.KeysymIs(e.Keysym, "Right")) {
		it := t.selected
		if kit.KeysymIs(e.Keysym, "Right") && len(it.kids) != 0 {
			treeOpen(n, it, true, kit.EvShift(e))
		} else if kit.KeysymIs(e.Keysym, "Left") {
			if it.Expanded && len(it.kids) != 0 {
				treeOpen(n, it, false, kit.EvShift(e))
			} else if it.parent != nil {
				parent := it.parent
				treeSetSelected(n, parent)
				kit.Emit(n, kit.EvChange, parent.ref, float64(treeSelected(n)), 0)
				rvScrollIntoView(n)
			}
		}
		kit.Invalidate(n)
		return 1
	}
	return rvKey(n, e)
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
	if row := treeSelected(n); row >= 0 {
		rvBeginRename(n, row)
	}
}

func treeContext(n *kit.Node) []kit.MenuItem {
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

func treeSetNum(n *kit.Node, key string, v float64) bool {
	t := treeOf(n)
	switch key {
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

func treeGetNum(n *kit.Node, key string) (float64, bool) {
	t := treeOf(n)
	switch key {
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

func treeToText(n *kit.Node) (string, bool) {
	if t := treeOf(n); t.selected != nil {
		return t.selected.Label(), true
	}
	return "", true
}

func treeReset(n *kit.Node) {} // the C's reset is empty

// TreeSelected is BK_tree_selected.
func TreeSelected(n *kit.Node) *TreeItem { return treeOf(n).selected }

// TreeSelect is BK_tree_select.
func TreeSelect(n *kit.Node, it *TreeItem) {
	treeSetSelected(n, it)
	kit.Invalidate(n)
}

// TreeRowCount is BK_tree_row_count.
func TreeRowCount(n *kit.Node) int { return treeCount(n) }

// TreeRow is BK_tree_row.
func TreeRow(n *kit.Node, row int) *TreeItem {
	treeFlatten(n)
	t := treeOf(n)
	if row >= 0 && row < len(t.rows) {
		return t.rows[row]
	}
	return nil
}

func init() {
	kit.TreeRowText = func(n *kit.Node, row int) string {
		if it := TreeRow(n, row); it != nil {
			return it.Label()
		}
		return ""
	}
}

// TreeRowRect is BK_tree_row_rect.
func TreeRowRect(n *kit.Node, row int) kit.Rect {
	return kit.R(n.X+rvPad(), rvRowY(n, row), n.W-2*rvPad()-rvBarW(n), rvRowH(n))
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
	if n.Class.Has(kit.CapTree) {
		t := treeOf(n)
		t.rowIcon = nil
		t.rowIconUsr = nil
	}
	for _, kid := range n.Kids {
		NodeClearMarks(kid)
	}
}

// treeColumnsFromIcons is bk_tree_columns_from_icons.
func treeColumnsFromIcons(n *kit.Node) int {
	t := treeOf(n)
	t.ncolumns = min(4, len(n.ItemIconsS.V)/2)
	for i := 0; i < t.ncolumns*2 && i < len(n.ItemIcons); i++ {
		t.columns[i] = n.ItemIcons[i]
	}
	return t.ncolumns
}

// -- GridView (preview tiles) -----------------------------------------

type gridData struct {
	colors  [][4]float32 // per tile preview color (alpha 0 = icon)
	ncolors int
}

func gridOf(n *kit.Node) *gridData { return n.Ext.(*gridData) }

func tilePx(n *kit.Node) int {
	tile := 4.0
	if n.Tile > 0 {
		tile = float64(n.Tile)
	}
	return kit.IRound(float32(tile * float64(kit.Unit())))
}

func gridCols(n *kit.Node) int {
	return max(1, (n.W-kit.Pad())/(tilePx(n)+kit.Pad()))
}

func gridTile(n *kit.Node, i int) kit.Rect {
	t, p, cols := tilePx(n), kit.Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols
	return kit.R(kit.IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)), n.Y+p+(r-n.Scroll)*(t+p), t, t)
}

func gridIndexAt(n *kit.Node, x, y int) int {
	for i := 0; i < len(n.Items.V); i++ {
		r := gridTile(n, i)
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}
	return -1
}

func gridVisibleRows(n *kit.Node) int {
	return max(1, n.H/(tilePx(n)+kit.Pad()))
}

func gridRowCount(n *kit.Node) int {
	return (len(n.Items.V) + gridCols(n) - 1) / gridCols(n)
}

func gridviewInit(n *kit.Node) {
	n.Ext = &gridData{}
	n.Tile = 4
	n.HeightUnits = 2 // rows
	n.Flags |= kit.NFHasMin | kit.NFInteger
}

func gridviewFree(n *kit.Node) {
	gridOf(n).colors = nil
	n.Ext = nil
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

func gridviewMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	t, p := tilePx(n), kit.Pad()
	w := t*2 + 3*p
	h := int(float32(n.HeightUnits)*float32(t+p) + float32(p))
	return w, h
}

func gridviewMove(n *kit.Node, e *kit.InputEvent) int {
	hot := gridIndexAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		kit.Invalidate(n)
		return 1
	}
	return 0
}

func gridviewPress(n *kit.Node, e *kit.InputEvent) int {
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}
	return 1
}

func gridviewActivate(n *kit.Node) {
	kit.Emit(n, kit.EvActivate, nil, n.Value, 0)
}

func gridviewDbl(n *kit.Node, e *kit.InputEvent) int {
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
		gridviewActivate(n)
	}
	return 1
}

func gridviewWheel(n *kit.Node, e *kit.InputEvent) int {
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

func gridviewKey(n *kit.Node, e *kit.InputEvent) int {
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

func gridviewDraw(rd *kit.Renderer, n *kit.Node) {
	g := gridOf(n)
	r := kit.NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, n.Corners, nil)
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	uu := float32(kit.Unit())
	for i := 0; i < len(n.Items.V); i++ {
		t := gridTile(n, i)
		if t.Ymax < n.Y || t.Ymin > n.Y+n.H {
			continue
		}
		sel := i == int(n.Value)
		hot := i == n.Hot && n.Hovered()
		var w kit.WCol
		st := 0
		if sel {
			st = kit.STSelect
		}
		kit.WidgetState(&w, &rd.Theme.ListItem, st)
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
			if i < len(n.ItemIcons) {
				icon = n.ItemIcons[i]
			}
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

func gridviewToText(n *kit.Node) (string, bool) {
	if i := int(n.Value); i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i], true
	}
	return "", true
}

func gridviewStep(n *kit.Node, dir int) {
	n.SetValue(float64(kit.ClampI(int(n.Value)-dir, 0, max(0, len(n.Items.V)-1))))
}

// -- class registration ------------------------------------------------

// rowViewBehaviour is the row view core shared by the list and tree
// classes (grid view has its own hooks).
type rowViewBehaviour struct{}

func (rowViewBehaviour) A11yItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	return a11yRowItem(n, i, r)
}
func (rowViewBehaviour) A11yDo(n *kit.Node, item, action int) int {
	return a11yRowDo(n, item, action)
}
func (rowViewBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return rvMeasure(rd, n) }
func (rowViewBehaviour) Draw(rd *kit.Renderer, n *kit.Node)               { rvDraw(rd, n) }
func (rowViewBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return rvPress(n, e) }
func (rowViewBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int           { return rvDbl(n, e) }
func (rowViewBehaviour) Move(n *kit.Node, e *kit.InputEvent) int          { return rvMove(n, e) }
func (rowViewBehaviour) Leave(n *kit.Node) int                            { return rvLeave(n) }
func (rowViewBehaviour) Key(n *kit.Node, e *kit.InputEvent) int           { return rvKey(n, e) }
func (rowViewBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int         { return rvWheel(n, e) }
func (rowViewBehaviour) FinishEdit(n *kit.Node, confirm bool)             { rvFinish(n, confirm) }
func (rowViewBehaviour) CursorAt(n *kit.Node, x, y int) int               { return rvCursor(n, x, y) }
func (rowViewBehaviour) Step(n *kit.Node, dir int)                        { rvStep(n, dir) }
func (rowViewBehaviour) View(n *kit.Node, axis int) (first, visible, total int) {
	return rvView(n, axis)
}
func (rowViewBehaviour) SetView(n *kit.Node, axis, first int) {
	rvSetView(n, axis, first)
}

// listBehaviour is the list view class.
type listBehaviour struct{ rowViewBehaviour }

func (listBehaviour) ClassName() string { return "list" }
func (listBehaviour) Init(n *kit.Node)  { listInit(n) }
func (listBehaviour) ToText(n *kit.Node) (string, bool) {
	return listToText(n)
}
func (listBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	return listSetNum(n, key, v)
}
func (listBehaviour) GetNum(n *kit.Node, key string) (float64, bool) {
	return listGetNum(n, key)
}

// treeBehaviour is the tree view class.
type treeBehaviour struct{ rowViewBehaviour }

func (treeBehaviour) ClassName() string                              { return "tree" }
func (treeBehaviour) Init(n *kit.Node)                               { treeInit(n) }
func (treeBehaviour) Free(n *kit.Node)                               { treeFree(n) }
func (treeBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int        { return treeDrag(n, e) }
func (treeBehaviour) Release(n *kit.Node, e *kit.InputEvent) int     { return treeRelease(n, e) }
func (treeBehaviour) Key(n *kit.Node, e *kit.InputEvent) int         { return treeKey(n, e) }
func (treeBehaviour) ContextItems(n *kit.Node) []kit.MenuItem        { return treeContext(n) }
func (treeBehaviour) ToText(n *kit.Node) (string, bool)              { return treeToText(n) }
func (treeBehaviour) Reset(n *kit.Node)                              { treeReset(n) }
func (treeBehaviour) IconsChanged(n *kit.Node)                       { treeColumnsFromIcons(n) }
func (treeBehaviour) SetNum(n *kit.Node, key string, v float64) bool { return treeSetNum(n, key, v) }
func (treeBehaviour) GetNum(n *kit.Node, key string) (float64, bool) {
	return treeGetNum(n, key)
}

// gridviewBehaviour is the preview tile grid class.
type gridviewBehaviour struct{}

func (gridviewBehaviour) ClassName() string { return "gridview" }
func (gridviewBehaviour) Init(n *kit.Node)  { gridviewInit(n) }
func (gridviewBehaviour) Free(n *kit.Node)  { gridviewFree(n) }
func (gridviewBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return gridviewMeasure(rd, n)
}
func (gridviewBehaviour) Draw(rd *kit.Renderer, n *kit.Node)       { gridviewDraw(rd, n) }
func (gridviewBehaviour) Press(n *kit.Node, e *kit.InputEvent) int { return gridviewPress(n, e) }
func (gridviewBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int   { return gridviewDbl(n, e) }
func (gridviewBehaviour) Move(n *kit.Node, e *kit.InputEvent) int  { return gridviewMove(n, e) }
func (gridviewBehaviour) Leave(n *kit.Node) int                    { return rvLeave(n) }
func (gridviewBehaviour) Key(n *kit.Node, e *kit.InputEvent) int   { return gridviewKey(n, e) }
func (gridviewBehaviour) Wheel(n *kit.Node, e *kit.InputEvent) int { return gridviewWheel(n, e) }
func (gridviewBehaviour) ToText(n *kit.Node) (string, bool)        { return gridviewToText(n) }
func (gridviewBehaviour) Step(n *kit.Node, dir int)                { gridviewStep(n, dir) }
func (gridviewBehaviour) Activate(n *kit.Node)                     { gridviewActivate(n) }

var (
	listClass = kit.NewClass(listBehaviour{}, kit.ClassMeta{
		Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox,
	})
	treeClass = kit.NewClass(treeBehaviour{}, kit.ClassMeta{
		Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleTree, Caps: kit.CapTree,
	})
	gridviewClass = kit.NewClass(gridviewBehaviour{}, kit.ClassMeta{
		Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox,
	})
)

func init() {
	gTreeOps = rowOps{
		count:       treeCount,
		text:        treeText,
		selected:    treeSelected,
		selectRow:   treeSelect,
		renameBegin: treeRenameBegin,
		rename:      treeRename,
		renameEnd:   treeRenameEnd,
		pressRow:    treePressRow,
		rowH:        treeRowH,
		drawRow:     treeDrawRow,
		marked:      treeMarked,
		mark:        treeMark,
		clearMarks:  treeClearMarks,
	}

	kit.RegisterClass(listClass)
	kit.RegisterClass(treeClass)
	kit.RegisterClass(gridviewClass)
}

// Row views: the rows in view, as options of a list box or items of a tree.
func a11yRowItem(n *kit.Node, i int, r *kit.A11yNode) bool {
	ops := rowOpsOf(n)
	row := n.Scroll + i
	if i >= rvVisible(n) || row >= ops.count(n) {
		return false
	}
	if n.Class.Has(kit.CapTree) {
		r.Role = kit.RoleTreeItem
	} else {
		r.Role = kit.RoleListBoxOption
	}
	r.Name = ops.text(n, row)
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if rvSelectedRow(n, row, ops.selected(n)) {
		r.Flags |= kit.A11ySelected
	}
	r.X = float32(n.X)
	r.Y = float32(rvRowY(n, row))
	r.W = float32(n.W - rvBarW(n))
	r.H = float32(rvRowH(n))
	return true
}

func a11yRowDo(n *kit.Node, item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	rvClickSelect(n, n.Scroll+item, &kit.InputEvent{})
	return 1
}
