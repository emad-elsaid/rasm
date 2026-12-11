// Data views: the list, the tree (outliner) and the grid view (preview
// tiles). Faithful port of upstream kit/intern/kit_views.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// math.MaxInt32 is INT_MAX in the C.
// -- row view core ----------------------------------------------------

// rowOps is RowOps: what a row view's class describes.
type rowOps struct {
	count       func(n *Node) int
	text        func(n *Node, row int) string
	selected    func(n *Node) int
	selectRow   func(n *Node, row int)
	renameBegin func(n *Node, row int)
	rename      func(n *Node, row int, text string) bool
	renameEnd   func(n *Node)
	pressRow    func(n *Node, row int, e *InputEvent) bool
	rowH        func(n *Node) int
	drawRow     func(rd *Renderer, n *Node, row int, r Rect, color [4]uint8)
	marked      func(n *Node, row int) bool
	mark        func(n *Node, row int, on bool)
	clearMarks  func(n *Node)
}

func rowOpsOf(n *Node) *rowOps {
	if n.Class.Has(CapTree) {
		return &gTreeOps
	}
	return &gListOps
}

func rvPad() int { return IRound(0.15 * float32(Unit())) }

// rvRowH is rv_row_h: one widget unit unless the view says otherwise.
func rvRowH(n *Node) int {
	ops := rowOpsOf(n)
	h := 0
	if ops.rowH != nil {
		h = ops.rowH(n)
	}
	if h > 0 {
		return h
	}
	return Unit()
}

func rvHeaderH(n *Node) int {
	if len(n.Shortcuts.V) > 0 {
		return Unit()
	}
	return 0
}

func rvTop(n *Node) int { return rvPad() + rvHeaderH(n) }

func rvVisible(n *Node) int {
	return max(1, (n.H-rvPad()-rvTop(n))/rvRowH(n))
}

func rvMaxScroll(n *Node) int {
	return max(0, rowOpsOf(n).count(n)-rvVisible(n))
}

func rvRowAt(n *Node, y int) int {
	if y < n.Y+rvTop(n) {
		return -1
	}
	i := (y-n.Y-rvTop(n))/rvRowH(n) + n.Scroll
	if i >= 0 && i < rowOpsOf(n).count(n) {
		return i
	}
	return -1
}

func rvRowY(n *Node, row int) int {
	return n.Y + rvTop(n) + (row-n.Scroll)*rvRowH(n)
}

func rvBarW(n *Node) int {
	if n.Flags&NFNoScrollbar != 0 {
		return 0
	}
	if rowOpsOf(n).count(n) > rvVisible(n) {
		return IRound(0.3 * float32(Unit()))
	}
	return 0
}

func rvView(n *Node, axis int) (first, vis, total int) {
	if axis == 0 {
		return n.Scroll, rvVisible(n), rowOpsOf(n).count(n)
	}
	return 0, 1, 1
}

func rvSetView(n *Node, axis, first int) {
	if axis == 0 {
		n.Scroll = first
	}
}

func rvScrollIntoView(n *Node) {
	i, vis := rowOpsOf(n).selected(n), rvVisible(n)
	if i < 0 {
		return
	}
	if i < n.Scroll {
		n.Scroll = i
	} else if i >= n.Scroll+vis {
		n.Scroll = i - vis + 1
	}
	Invalidate(n)
}

func (rd *Renderer) rvMeasure(n *Node) (int, int) {
	total := int64(n.Rows)*int64(rvRowH(n)) + int64(2*rvPad()+rvHeaderH(n))
	if total > math.MaxInt32 {
		total = math.MaxInt32
	}
	return 8 * Unit(), int(total)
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

func (rd *Renderer) rvDrawHeaders(n *Node, x0, w int) {
	hh := rvHeaderH(n)
	if hh == 0 {
		return
	}
	var xs [17]int
	ncols := min(16, len(n.Shortcuts.V))
	rvColumns(ncols, x0, w, &xs)
	line := RGBAAlpha(rd.Theme.Text, 0.12)
	y := n.Y + rvPad()
	rd.FillF(float32(x0), float32(y+hh-1), float32(w), 1, line)
	tc := rd.Theme.Text
	tc[3] = 170
	for k := 0; k < ncols; k++ {
		r := R(xs[k], y, xs[k+1]-xs[k], hh)
		rd.TextIn(r, n.Shortcuts.V[k], tc, AlignLeft, false)
		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func rvMove(n *Node, e *InputEvent) int {
	hot := rvRowAt(n, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		Invalidate(n)
		return 1
	}
	return 0
}

func rvLeave(n *Node) int {
	n.Hot = -1
	return 1
}

func rvSelectedRow(n *Node, row, sel int) bool {
	if n.SelMode != 0 {
		return rowOpsOf(n).marked(n, row)
	}
	return row == sel
}

// rvClickSelect is rv_click_select: Tk's browse/multiple/extended modes.
func rvClickSelect(n *Node, row int, e *InputEvent) {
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
	case n.SelMode == 1 || EvCtrl(e):
		ops.mark(n, row, !ops.marked(n, row))
	case EvShift(e) && active >= 0:
		ops.clearMarks(n)
		for r := min(active, row); r <= max(active, row); r++ {
			ops.mark(n, r, true)
		}
	default:
		ops.clearMarks(n)
		ops.mark(n, row, true)
	}
	if !EvShift(e) {
		ops.selectRow(n, row) // the active row (Shift keeps the anchor)
	}
	Invalidate(n)
	Emit(n, EvChange, nil, float64(row), 0)
}

func rvPress(n *Node, e *InputEvent) int {
	if n.Edit != nil {
		return 1
	}
	if rvHeaderH(n) != 0 && e.Y < n.Y+rvTop(n) { // column heading: Tk's heading command
		var xs [17]int
		ncols := min(16, len(n.Shortcuts.V))
		rvColumns(ncols, n.X+rvPad(), n.W-2*rvPad()-rvBarW(n), &xs)
		for k := 0; k < ncols; k++ {
			if e.X >= xs[k] && e.X < xs[k+1] {
				Emit(n, EvClick, nil, float64(k), 0)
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

func rvBeginRename(n *Node, row int) {
	ops := rowOpsOf(n)
	n.RenameRow = row
	if ops.renameBegin != nil {
		ops.renameBegin(n, row)
	}
	BeginEdit(n, ops.text(n, row), true)
}

func rvDbl(n *Node, e *InputEvent) int {
	ops := rowOpsOf(n)
	i := rvRowAt(n, e.Y)
	if i < 0 || (ops.pressRow != nil && ops.pressRow(n, i, e)) {
		return 1
	}
	ops.selectRow(n, i)
	rvBeginRename(n, i)
	return 1
}

func rvStep(n *Node, dir int) {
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
	ops.selectRow(n, ClampI(start-dir, 0, count-1))
	if n.SelMode >= 2 { // extended / single: the keyboard moves the selection
		ops.clearMarks(n)
		ops.mark(n, ops.selected(n), true)
		Emit(n, EvChange, nil, float64(ops.selected(n)), 0)
	}
	rvScrollIntoView(n)
}

func rvWheel(n *Node, e *InputEvent) int {
	if EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		rvStep(n, dir)
		return 1
	}
	ns := ClampI(n.Scroll-e.Delta, 0, rvMaxScroll(n))
	if ns != n.Scroll {
		n.Scroll = ns
		Invalidate(n)
		return 1
	}
	return 0
}

func rvKey(n *Node, e *InputEvent) int {
	if n.Edit != nil {
		return EditKey(n, e)
	}
	ops := rowOpsOf(n)
	if KeysymIs(e.Keysym, "Up") || KeysymIs(e.Keysym, "Down") {
		dir := -1
		if KeysymIs(e.Keysym, "Up") {
			dir = 1
		}
		rvStep(n, dir)
		return 1
	}
	if (KeysymIs(e.Keysym, "Home") || KeysymIs(e.Keysym, "End")) && ops.count(n) != 0 {
		row := ops.count(n) - 1
		if KeysymIs(e.Keysym, "Home") {
			row = 0
		}
		ops.selectRow(n, row)
		rvScrollIntoView(n)
		return 1
	}
	if KeysymIs(e.Keysym, "F2") && ops.selected(n) >= 0 {
		rvBeginRename(n, ops.selected(n))
		return 1
	}
	if ValueKey(n, e) {
		return 1
	}
	return 0
}

func rvFinish(n *Node, confirm bool) {
	ops := rowOpsOf(n)
	renamed := false
	if confirm && n.Edit != nil && n.Edit.Text != "" {
		renamed = ops.rename(n, n.RenameRow, n.Edit.Text)
	}
	if ops.renameEnd != nil {
		ops.renameEnd(n) // release the retained target before the event
	}
	if renamed {
		Emit(n, EvRename, nil, float64(n.RenameRow), 0)
	}
}

func (rd *Renderer) rvDraw(n *Node) {
	ops := rowOpsOf(n)
	r := NodeRect(n)
	box := rd.Theme.Box
	if !n.Enabled() {
		box.Inner[3] /= 2
	}
	br := r
	rd.WidgetBox(&box, br, n.Corners, nil)
	p, rh, sb, count := rvPad(), rvRowH(n), rvBarW(n), ops.count(n)
	n.Scroll = ClampI(n.Scroll, 0, rvMaxScroll(n))
	sel := ops.selected(n)
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	rd.rvDrawHeaders(n, n.X+p, n.W-2*p-sb)
	for i := n.Scroll; i < count; i++ {
		y := rvRowY(n, i)
		if y >= n.Y+n.H {
			break
		}
		row := R(n.X+p, y, n.W-2*p-sb, rh)
		st := 0
		if rvSelectedRow(n, i, sel) {
			st |= STSelect
		}
		if i == n.Hot && n.Hovered() {
			st |= STHover
		}
		var w WCol
		WidgetState(&w, &rd.Theme.ListItem, st&STSelect)
		rd.WidgetListItemBut(&w, row, st)
		if n.Edit != nil && i == n.RenameRow {
			rd.TeDraw(n.Edit, &row, rd.Theme.ListItem.Text)
		} else {
			tc := rd.Theme.ListItem.Text
			if st&STSelect != 0 {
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
		th := max(float32(Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(n.Y+top) + (float32(trackH)-th)*float32(n.Scroll)/float32(max(1, count-vis))
		c := RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(float32(n.X+n.W-sb)-float32(p)*0.5, ty, float32(sb)*0.6, th, float32(sb)*0.3, CnrAll, c)
	}
}

func rvCursor(n *Node, x, y int) int {
	if n.Edit != nil {
		return CursorText
	}
	return CursorDefault
}

// -- ListView ---------------------------------------------------------

func listCount(n *Node) int { return len(n.Items.V) }

func listText(n *Node, row int) string {
	if row >= 0 && row < len(n.Items.V) {
		return n.Items.V[row]
	}
	return ""
}

func listSelected(n *Node) int {
	if len(n.Items.V) != 0 {
		return int(n.Value)
	}
	return -1
}

func listSelect(n *Node, row int) { n.SetValue(float64(row)) }

func listRename(n *Node, row int, text string) bool {
	if row < 0 || row >= len(n.Items.V) {
		return false
	}
	n.Items.V[row] = text
	return true
}

func (rd *Renderer) listDrawRow(n *Node, row int, r Rect, color [4]uint8) {
	icon := 0
	if row < len(n.ItemIcons) {
		icon = n.ItemIcons[row]
	}
	rd.TextIcon(r, n.Items.V[row], icon, color, AlignLeft, n.Enabled())
}

func listMarked(n *Node, row int) bool {
	return row >= 0 && row < len(n.Marks) && n.Marks[row] != 0
}

// listMarkMax bounds a mark row: C grows the slice to any index.
const listMarkMax = 1 << 20

func listMark(n *Node, row int, on bool) {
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
	Invalidate(n)
}

func listClearMarks(n *Node) {
	for i := range n.Marks {
		n.Marks[i] = 0
	}
	Invalidate(n)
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

func listGetNum(n *Node, key string) (float64, bool) {
	if row, ok := markIndex(key); ok {
		v := 0.0
		if listMarked(n, row) {
			v = 1
		}
		return v, true
	}
	return 0, false
}

func listSetNum(n *Node, key string, v float64) bool {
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

func listToText(n *Node) (string, bool) { return listText(n, int(n.Value)), true }

func listInit(n *Node) {
	n.Flags |= NFHasMin | NFInteger
	n.Vmin = 0
}

var gListOps = rowOps{
	count:      listCount,
	text:       listText,
	selected:   listSelected,
	selectRow:  listSelect,
	rename:     listRename,
	drawRow:    (*Renderer).listDrawRow,
	marked:     listMarked,
	mark:       listMark,
	clearMarks: listClearMarks,
}

// -- TreeView ---------------------------------------------------------

// TreeItem is BKTreeItem: one tree row and its children.
type TreeItem struct {
	Values   Strs // extra columns
	label    string
	Icon     int
	Expanded bool
	Marked   bool // multi-selection
	Toggles  uint // bit per toggle column

	parent *TreeItem
	kids   []*TreeItem
	ref    any
	tree   *Node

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

func treeOf(n *Node) *treeData { return n.Ext.(*treeData) }

// TreeRoots is the tree's root items (the facade's roots getter).
func TreeRoots(n *Node) []*TreeItem {
	if n == nil {
		return nil
	}
	t := treeOf(n)
	if t == nil {
		return nil
	}
	return append([]*TreeItem(nil), t.roots...)
}

func treeOwner(it *TreeItem) *Node {
	for it.parent != nil {
		it = it.parent
	}
	return it.tree
}

// treeClearItems is tree_clear_items: drop a subtree's cached tree pointer.
func treeClearItems(it *TreeItem, tree *Node) {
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

func treeAddRows(tree *Node, t *treeData, it *TreeItem, depth int) {
	it.tree = tree
	t.rows = append(t.rows, it)
	t.depth = append(t.depth, depth)
	if it.Expanded {
		for _, kid := range it.kids {
			treeAddRows(tree, t, kid, depth+1)
		}
	}
}

func treeFlatten(n *Node) {
	t := treeOf(n)
	t.rows = t.rows[:0]
	t.depth = t.depth[:0]
	t.flat = true
	for _, root := range t.roots {
		treeAddRows(n, t, root, 0)
		t.flat = t.flat && len(root.kids) == 0
	}
}

func treeInit(n *Node) {
	n.Ext = &treeData{guides: true}
	n.Rows = 8
}

// treeSetSelected is tree_set_selected: the selection retains the item's ref.
func treeSetSelected(n *Node, it *TreeItem) {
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

func treeFree(n *Node) {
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
func TreeSetRoots(n *Node, roots []*TreeItem) {
	t := treeOf(n)
	for _, root := range roots {
		if root.parent != nil {
			if source := treeOwner(root); source != nil && source != n {
				Invalidate(source) // the source tree lost rows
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
	Invalidate(n)
}

func treeCount(n *Node) int {
	treeFlatten(n)
	return len(treeOf(n).rows)
}

func treeText(n *Node, row int) string {
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		return treeOf(n).rows[row].Label()
	}
	return ""
}

func treeSelected(n *Node) int {
	t := treeOf(n)
	treeFlatten(n)
	for i, it := range t.rows {
		if it == t.selected {
			return i
		}
	}
	return -1
}

func treeSelect(n *Node, row int) {
	t := treeOf(n)
	treeFlatten(n)
	if row >= 0 && row < len(t.rows) {
		it := t.rows[row]
		if it != t.selected {
			treeSetSelected(n, it)
			Invalidate(n)
			Emit(n, EvChange, it.ref, float64(row), 0)
		}
	}
}

func treeRenameBegin(n *Node, row int) {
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

func treeRenameEnd(n *Node) {
	t := treeOf(n)
	if t.renameItem != nil {
		t.renameItem = nil
	}
}

func treeRename(n *Node, row int, text string) bool {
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

func treeRowH(n *Node) int { return treeOf(n).rowH }

func treeIndent(n *Node) int {
	ind := treeOf(n).indent
	if ind > 0 {
		return ind
	}
	return IRound(0.7 * float32(Unit())) // tree_view.cc: indent 0.7 units
}

func treeColX(n *Node, k int) int {
	t := treeOf(n)
	right := n.X + n.W - rvPad() - rvBarW(n)
	return right - (t.ncolumns-k)*Unit()
}

func treeSetExpanded(it *TreeItem, expanded, recursive bool) {
	it.Expanded = expanded
	if recursive {
		for _, kid := range it.kids {
			treeSetExpanded(kid, expanded, true)
		}
	}
}

func treeSetToggle(n *Node, it *TreeItem, col, value int) {
	bit := uint(1) << uint(col)
	on := it.Toggles&bit != 0
	if on != (value != 0) {
		if value != 0 {
			it.Toggles |= bit
		} else {
			it.Toggles &^= bit
		}
		Invalidate(n)
		Emit(n, EvToggle, it.ref, float64(col), float64(value))
	}
}

// treeOpen is tree_open: user expand/collapse, Tk's TreeviewOpen/Close.
func treeOpen(n *Node, it *TreeItem, expanded, recursive bool) {
	was := it.Expanded
	treeSetExpanded(it, expanded, recursive)
	if was != expanded {
		b := 0.0
		if expanded {
			b = 1
		}
		Emit(n, EvToggle, it.ref, -1, b)
	}
}

func treePressRow(n *Node, row int, e *InputEvent) bool {
	t := treeOf(n)
	it := t.rows[row]
	ind := treeIndent(n)
	ax := n.X + rvPad() + t.depth[row]*ind
	if len(it.kids) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(n, it, !it.Expanded, EvShift(e)) // Shift: recursively
		Invalidate(n)
		return true
	}
	for k := 0; k < t.ncolumns; k++ {
		cx := treeColX(n, k)
		if e.X >= cx && e.X < cx+Unit() {
			value := !((it.Toggles>>uint(k))&1 != 0)
			treeSetToggle(n, it, k, Btoi(value))
			t.toggleCol = k + 1
			t.toggleValue = Btoi(value)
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
func (rd *Renderer) treeRowMark(n *Node, it *TreeItem, part, icon int, cx, cy float32, color [4]uint8, alpha float32) {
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
		CX: cx, CY: cy, Size: float32(IconSize()), Color: color,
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

func (rd *Renderer) treeDrawRow(n *Node, row int, r Rect, color [4]uint8) {
	t := treeOf(n)
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(n)
	if t.guides {
		line := RGBAAlpha(rd.Theme.Text, 0.2) // tree_view.cc: TH_TEXT at alpha 0.2
		for d := 0; d < depth; d++ {
			rd.FillF(float32(r.Xmin+d*ind)+float32(ind)*0.5, float32(r.Ymin), 1, float32(r.H()), line)
		}
	}
	ax := r.Xmin + depth*ind
	if len(it.kids) != 0 {
		icon := IconsLookup("DISCLOSURE_TRI_RIGHT")
		if it.Expanded {
			icon = IconsLookup("DISCLOSURE_TRI_DOWN")
		}
		rd.treeRowMark(n, it, RowIconDisclosure, icon, float32(ax)+float32(ind)*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, color, 0.8)
	}
	right := r.Xmax
	if t.ncolumns != 0 {
		right = treeColX(n, 0)
	}
	var xs [17]int
	ncols := min(16, max(len(n.Shortcuts.V), len(it.Values.V)+1))
	rvColumns(ncols, r.Xmin, right-r.Xmin, &xs)
	lrX := ax + ind - Pad()/2
	if t.flat {
		lrX = r.Xmin
	}
	lr := Rect{lrX, r.Ymin, xs[1], r.Ymax}
	if t.rowIcon != nil {
		// The kit's metrics, the host's mark: the label keeps its place.
		tr := lr
		if it.Icon != 0 {
			rd.treeRowMark(n, it, RowIconItem, it.Icon, TextIconCX(lr, it.Label()),
				float32(lr.Ymin)+float32(lr.H())*0.5, color, 1)
			tr.Xmin = TextLabelX(lr)
		}
		rd.TextIn(tr, it.Label(), color, AlignLeft, false)
	} else {
		rd.TextIcon(lr, it.Label(), it.Icon, color, AlignLeft, n.Enabled())
	}
	for k := 1; k < ncols && k-1 < len(it.Values.V); k++ {
		cr := R(xs[k], r.Ymin, xs[k+1]-xs[k], r.H())
		rd.TextIn(cr, it.Values.V[k-1], color, AlignLeft, false)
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
		rd.Icon(icon, float32(treeColX(n, k))+float32(Unit())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1, 0)
	}
}

func treeMarked(n *Node, row int) bool {
	treeFlatten(n)
	return row >= 0 && row < len(treeOf(n).rows) && treeOf(n).rows[row].Marked
}

func treeMark(n *Node, row int, on bool) {
	treeFlatten(n)
	if row >= 0 && row < len(treeOf(n).rows) {
		treeOf(n).rows[row].Marked = on
		Invalidate(n)
	}
}

func treeUnmark(it *TreeItem) {
	it.Marked = false
	for _, kid := range it.kids {
		treeUnmark(kid)
	}
}

func treeClearMarks(n *Node) {
	for _, root := range treeOf(n).roots {
		treeUnmark(root)
	}
	Invalidate(n)
}

var gTreeOps rowOps

func treeDrag(n *Node, e *InputEvent) int {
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

func treeRelease(n *Node, e *InputEvent) int {
	treeOf(n).toggleCol = 0
	return 1
}

func treeKey(n *Node, e *InputEvent) int {
	t := treeOf(n)
	if n.Edit == nil && t.selected != nil &&
		(KeysymIs(e.Keysym, "Left") || KeysymIs(e.Keysym, "Right")) {
		it := t.selected
		if KeysymIs(e.Keysym, "Right") && len(it.kids) != 0 {
			treeOpen(n, it, true, EvShift(e))
		} else if KeysymIs(e.Keysym, "Left") {
			if it.Expanded && len(it.kids) != 0 {
				treeOpen(n, it, false, EvShift(e))
			} else if it.parent != nil {
				parent := it.parent
				treeSetSelected(n, parent)
				Emit(n, EvChange, parent.ref, float64(treeSelected(n)), 0)
				rvScrollIntoView(n)
			}
		}
		Invalidate(n)
		return 1
	}
	return rvKey(n, e)
}

func treeExpandAll(data any) {
	n := data.(*Node)
	if t := treeOf(n); t.selected != nil {
		treeOpen(n, t.selected, true, true)
		Invalidate(n)
	}
}

func treeCollapseAll(data any) {
	n := data.(*Node)
	if t := treeOf(n); t.selected != nil {
		treeOpen(n, t.selected, false, true)
		Invalidate(n)
	}
}

func treeRenameSelected(data any) {
	n := data.(*Node)
	if row := treeSelected(n); row >= 0 {
		rvBeginRename(n, row)
	}
}

func treeContext(n *Node) []MenuItem {
	if treeOf(n).selected == nil {
		return nil
	}
	return []MenuItem{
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

func treeSetNum(n *Node, key string, v float64) bool {
	t := treeOf(n)
	switch key {
	case "row_h":
		h := treeMetric(v)
		if h != t.rowH {
			t.rowH = h
			Relayout(n)
			Invalidate(n)
		}
		return true
	case "indent":
		ind := treeMetric(v)
		if ind != t.indent {
			t.indent = ind
			Invalidate(n)
		}
		return true
	case "guides":
		on := v != 0
		if on != t.guides {
			t.guides = on
			Invalidate(n)
		}
		return true
	}
	return false
}

func treeGetNum(n *Node, key string) (float64, bool) {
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

func treeToText(n *Node) (string, bool) {
	if t := treeOf(n); t.selected != nil {
		return t.selected.Label(), true
	}
	return "", true
}

func treeReset(n *Node) {} // the C's reset is empty

// TreeSelected is BK_tree_selected.
func TreeSelected(n *Node) *TreeItem { return treeOf(n).selected }

// TreeSelect is BK_tree_select.
func TreeSelect(n *Node, it *TreeItem) {
	treeSetSelected(n, it)
	Invalidate(n)
}

// TreeRowCount is BK_tree_row_count.
func TreeRowCount(n *Node) int { return treeCount(n) }

// TreeRow is BK_tree_row.
func TreeRow(n *Node, row int) *TreeItem {
	treeFlatten(n)
	t := treeOf(n)
	if row >= 0 && row < len(t.rows) {
		return t.rows[row]
	}
	return nil
}

func init() {
	TreeRowText = func(n *Node, row int) string {
		if it := TreeRow(n, row); it != nil {
			return it.Label()
		}
		return ""
	}
}

// TreeRowRect is BK_tree_row_rect.
func TreeRowRect(n *Node, row int) Rect {
	return R(n.X+rvPad(), rvRowY(n, row), n.W-2*rvPad()-rvBarW(n), rvRowH(n))
}

// TreeSetRowIcon is BK_tree_set_row_icon.
func TreeSetRowIcon(n *Node, draw RowIconFn, user any) {
	t := treeOf(n)
	t.rowIcon = draw
	t.rowIconUsr = user
	Invalidate(n)
}

// NodeClearMarks is BK_node_clear_marks.
func NodeClearMarks(n *Node) {
	if n == nil {
		return
	}
	if n.Class.Has(CapTree) {
		t := treeOf(n)
		t.rowIcon = nil
		t.rowIconUsr = nil
	}
	for _, kid := range n.Kids {
		NodeClearMarks(kid)
	}
}

// treeColumnsFromIcons is bk_tree_columns_from_icons.
func treeColumnsFromIcons(n *Node) int {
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

func gridOf(n *Node) *gridData { return n.Ext.(*gridData) }

func tilePx(n *Node) int {
	tile := 4.0
	if n.Tile > 0 {
		tile = float64(n.Tile)
	}
	return IRound(float32(tile * float64(Unit())))
}

func gridCols(n *Node) int {
	return max(1, (n.W-Pad())/(tilePx(n)+Pad()))
}

func gridTile(n *Node, i int) Rect {
	t, p, cols := tilePx(n), Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols
	return R(IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)), n.Y+p+(r-n.Scroll)*(t+p), t, t)
}

func gridIndexAt(n *Node, x, y int) int {
	for i := 0; i < len(n.Items.V); i++ {
		r := gridTile(n, i)
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}
	return -1
}

func gridVisibleRows(n *Node) int {
	return max(1, n.H/(tilePx(n)+Pad()))
}

func gridRowCount(n *Node) int {
	return (len(n.Items.V) + gridCols(n) - 1) / gridCols(n)
}

func gridviewInit(n *Node) {
	n.Ext = &gridData{}
	n.Tile = 4
	n.HeightUnits = 2 // rows
	n.Flags |= NFHasMin | NFInteger
}

func gridviewFree(n *Node) {
	gridOf(n).colors = nil
	n.Ext = nil
}

// GridviewColors returns the tile colors (the facade's preview round trip).
func GridviewColors(n *Node) [][4]float32 {
	if n == nil {
		return nil
	}
	g := gridOf(n)
	out := make([][4]float32, g.ncolors)
	copy(out, g.colors[:g.ncolors])
	return out
}

// GridviewSetColors is BK_gridview_set_colors.
func GridviewSetColors(n *Node, colors [][4]float32) {
	g := gridOf(n)
	g.colors = make([][4]float32, max(1, len(colors)))
	copy(g.colors, colors)
	g.ncolors = len(colors)
	Invalidate(n)
}

func (rd *Renderer) gridviewMeasure(n *Node) (int, int) {
	t, p := tilePx(n), Pad()
	w := t*2 + 3*p
	h := int(float32(n.HeightUnits)*float32(t+p) + float32(p))
	return w, h
}

func gridviewMove(n *Node, e *InputEvent) int {
	hot := gridIndexAt(n, e.X, e.Y)
	if hot != n.Hot {
		n.Hot = hot
		Invalidate(n)
		return 1
	}
	return 0
}

func gridviewPress(n *Node, e *InputEvent) int {
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
	}
	return 1
}

func gridviewActivate(n *Node) {
	Emit(n, EvActivate, nil, n.Value, 0)
}

func gridviewDbl(n *Node, e *InputEvent) int {
	if i := gridIndexAt(n, e.X, e.Y); i >= 0 {
		n.SetValue(float64(i))
		gridviewActivate(n)
	}
	return 1
}

func gridviewWheel(n *Node, e *InputEvent) int {
	if EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		n.SetValue(float64(ClampI(int(n.Value)-dir, 0, len(n.Items.V)-1)))
		return 1
	}
	ns := ClampI(n.Scroll-e.Delta, 0, max(0, gridRowCount(n)-gridVisibleRows(n)))
	if ns != n.Scroll {
		n.Scroll = ns
		Invalidate(n)
		return 1
	}
	return 0
}

func gridviewKey(n *Node, e *InputEvent) int {
	move := 0
	switch {
	case KeysymIs(e.Keysym, "Left"):
		move = -1
	case KeysymIs(e.Keysym, "Right"):
		move = 1
	case KeysymIs(e.Keysym, "Up"):
		move = -gridCols(n)
	case KeysymIs(e.Keysym, "Down"):
		move = gridCols(n)
	}
	if move != 0 && len(n.Items.V) != 0 {
		n.SetValue(float64(ClampI(int(n.Value)+move, 0, len(n.Items.V)-1)))
		r := int(n.Value) / gridCols(n)
		vis := gridVisibleRows(n)
		n.Scroll = min(max(n.Scroll, r-vis+1), r)
		return 1
	}
	if ValueKey(n, e) {
		return 1
	}
	return 0
}

func (rd *Renderer) gridviewDraw(n *Node) {
	g := gridOf(n)
	r := NodeRect(n)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, n.Corners, nil)
	rd.ClipPush(n.X+1, n.Y+1, n.W-2, n.H-2)
	uu := float32(Unit())
	for i := 0; i < len(n.Items.V); i++ {
		t := gridTile(n, i)
		if t.Ymax < n.Y || t.Ymin > n.Y+n.H {
			continue
		}
		sel := i == int(n.Value)
		hot := i == n.Hot && n.Hovered()
		var w WCol
		st := 0
		if sel {
			st = STSelect
		}
		WidgetState(&w, &rd.Theme.ListItem, st)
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
			rd.RoundBox(float32(t.Xmin)+pad, float32(t.Ymin)+pad, pw, ph, 0.2*uu, CnrAll, g.colors[i])
		} else {
			icon := 0
			if i < len(n.ItemIcons) {
				icon = n.ItemIcons[i]
			}
			rd.Icon(icon, float32(t.Xmin)+float32(t.W())*0.5,
				float32(t.Ymin)+pad+ph*0.5, nil, 1, min(pw, ph)*0.6)
		}
		lr := R(t.Xmin, t.Ymax-int(1.15*uu), t.W(), int(uu))
		col := rd.Theme.ListItem.Text
		if sel {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIn(lr, n.Items.V[i], col, AlignCenter, false)
	}
	rd.ClipPop()
}

func gridviewToText(n *Node) (string, bool) {
	if i := int(n.Value); i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i], true
	}
	return "", true
}

func gridviewStep(n *Node, dir int) {
	n.SetValue(float64(ClampI(int(n.Value)-dir, 0, max(0, len(n.Items.V)-1))))
}

// -- class registration ------------------------------------------------

// rowViewBehaviour is the row view core shared by the list and tree
// classes (grid view has its own hooks).
type rowViewBehaviour struct{}

func (rowViewBehaviour) A11yItem(n *Node, i int, r *A11yNode) bool {
	return a11yRowItem(n, i, r)
}
func (rowViewBehaviour) A11yDo(n *Node, item, action int) int {
	return a11yRowDo(n, item, action)
}
func (rowViewBehaviour) Measure(rd *Renderer, n *Node) (int, int) { return rd.rvMeasure(n) }
func (rowViewBehaviour) Draw(rd *Renderer, n *Node)               { rd.rvDraw(n) }
func (rowViewBehaviour) Press(n *Node, e *InputEvent) int         { return rvPress(n, e) }
func (rowViewBehaviour) Dbl(n *Node, e *InputEvent) int           { return rvDbl(n, e) }
func (rowViewBehaviour) Move(n *Node, e *InputEvent) int          { return rvMove(n, e) }
func (rowViewBehaviour) Leave(n *Node) int                        { return rvLeave(n) }
func (rowViewBehaviour) Key(n *Node, e *InputEvent) int           { return rvKey(n, e) }
func (rowViewBehaviour) Wheel(n *Node, e *InputEvent) int         { return rvWheel(n, e) }
func (rowViewBehaviour) FinishEdit(n *Node, confirm bool)         { rvFinish(n, confirm) }
func (rowViewBehaviour) CursorAt(n *Node, x, y int) int           { return rvCursor(n, x, y) }
func (rowViewBehaviour) Step(n *Node, dir int)                    { rvStep(n, dir) }
func (rowViewBehaviour) View(n *Node, axis int) (first, visible, total int) {
	return rvView(n, axis)
}
func (rowViewBehaviour) SetView(n *Node, axis, first int) {
	rvSetView(n, axis, first)
}

// listBehaviour is the list view class.
type listBehaviour struct{ rowViewBehaviour }

func (listBehaviour) ClassName() string { return "list" }
func (listBehaviour) Init(n *Node)      { listInit(n) }
func (listBehaviour) ToText(n *Node) (string, bool) {
	return listToText(n)
}
func (listBehaviour) SetNum(n *Node, key string, v float64) bool {
	return listSetNum(n, key, v)
}
func (listBehaviour) GetNum(n *Node, key string) (float64, bool) {
	return listGetNum(n, key)
}

// treeBehaviour is the tree view class.
type treeBehaviour struct{ rowViewBehaviour }

func (treeBehaviour) ClassName() string                          { return "tree" }
func (treeBehaviour) Init(n *Node)                               { treeInit(n) }
func (treeBehaviour) Free(n *Node)                               { treeFree(n) }
func (treeBehaviour) Drag(n *Node, e *InputEvent) int            { return treeDrag(n, e) }
func (treeBehaviour) Release(n *Node, e *InputEvent) int         { return treeRelease(n, e) }
func (treeBehaviour) Key(n *Node, e *InputEvent) int             { return treeKey(n, e) }
func (treeBehaviour) ContextItems(n *Node) []MenuItem            { return treeContext(n) }
func (treeBehaviour) ToText(n *Node) (string, bool)              { return treeToText(n) }
func (treeBehaviour) Reset(n *Node)                              { treeReset(n) }
func (treeBehaviour) IconsChanged(n *Node)                       { treeColumnsFromIcons(n) }
func (treeBehaviour) SetNum(n *Node, key string, v float64) bool { return treeSetNum(n, key, v) }
func (treeBehaviour) GetNum(n *Node, key string) (float64, bool) {
	return treeGetNum(n, key)
}

// gridviewBehaviour is the preview tile grid class.
type gridviewBehaviour struct{}

func (gridviewBehaviour) ClassName() string { return "gridview" }
func (gridviewBehaviour) Init(n *Node)      { gridviewInit(n) }
func (gridviewBehaviour) Free(n *Node)      { gridviewFree(n) }
func (gridviewBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.gridviewMeasure(n)
}
func (gridviewBehaviour) Draw(rd *Renderer, n *Node)       { rd.gridviewDraw(n) }
func (gridviewBehaviour) Press(n *Node, e *InputEvent) int { return gridviewPress(n, e) }
func (gridviewBehaviour) Dbl(n *Node, e *InputEvent) int   { return gridviewDbl(n, e) }
func (gridviewBehaviour) Move(n *Node, e *InputEvent) int  { return gridviewMove(n, e) }
func (gridviewBehaviour) Leave(n *Node) int                { return rvLeave(n) }
func (gridviewBehaviour) Key(n *Node, e *InputEvent) int   { return gridviewKey(n, e) }
func (gridviewBehaviour) Wheel(n *Node, e *InputEvent) int { return gridviewWheel(n, e) }
func (gridviewBehaviour) ToText(n *Node) (string, bool)    { return gridviewToText(n) }
func (gridviewBehaviour) Step(n *Node, dir int)            { gridviewStep(n, dir) }
func (gridviewBehaviour) Activate(n *Node)                 { gridviewActivate(n) }

var (
	listClass = NewClass(listBehaviour{}, ClassMeta{
		Flags: ClsInteractive | ClsValue, A11yRole: RoleListBox,
	})
	treeClass = NewClass(treeBehaviour{}, ClassMeta{
		Flags: ClsInteractive | ClsValue, A11yRole: RoleTree, Caps: CapTree,
	})
	gridviewClass = NewClass(gridviewBehaviour{}, ClassMeta{
		Flags: ClsInteractive | ClsValue, A11yRole: RoleListBox,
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
		drawRow:     (*Renderer).treeDrawRow,
		marked:      treeMarked,
		mark:        treeMark,
		clearMarks:  treeClearMarks,
	}

	RegisterClass(listClass)
	RegisterClass(treeClass)
	RegisterClass(gridviewClass)
}

// Row views: the rows in view, as options of a list box or items of a tree.
func a11yRowItem(n *Node, i int, r *A11yNode) bool {
	ops := rowOpsOf(n)
	row := n.Scroll + i
	if i >= rvVisible(n) || row >= ops.count(n) {
		return false
	}
	if n.Class.Has(CapTree) {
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
