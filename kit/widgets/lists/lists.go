// Data views: the list, the tree (outliner) and the grid view (preview
// tiles). Faithful port of upstream kit/intern/kit_views.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import (
	"math"
	"slices"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// math.MaxInt32 is INT_MAX in the C.
// -- row view core ----------------------------------------------------

type rowView struct {
	NoScrollbar bool
	kit.Base
	kit.HoverIndex
	kit.Editing
	kit.RowCount
	kit.VerticalScroll
	kit.IconItems
	headers   []string
	SelMode   int
	RenameRow int
}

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
	rowMarked(row int) bool
	mark(row int, on bool)
	resetMarks()
}

func rvPad(nodes ...kit.Widget) int {
	rd := kit.NewRenderer()
	if len(nodes) != 0 {
		rd = kit.RendererOf(nodes[0])
	}

	return kit.IRound(0.15 * float32(rd.Unit()))
}

// View reports the first row, visible count and total on axis zero.
func (w *rowView) View(axis int) (first, vis, total int) {
	if axis == 0 {
		return w.Scroll, w.visibleRows(), w.rows().count()
	}

	return 0, 1, 1
}

// SetView sets the first row on axis zero without clamping it.
func (w *rowView) SetView(axis, first int) {
	if axis == 0 {
		w.Scroll = first
	}
}

// Measure reserves eight units of width and room for the requested rows and header.
func (w *rowView) Measure(rd *kit.Renderer) (int, int) {
	total := min(int64(w.Rows)*int64(w.rowHeight())+int64(2*rvPad(w)+w.headerHeight()), math.MaxInt32)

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

// PointerMove updates the hovered row and redraws on change.
func (w *rowView) PointerMove(e *kit.InputEvent) int {
	hot := w.rowAt(e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

		return 1
	}

	return 0
}

// Leave clears the hovered row.
func (w *rowView) Leave() int {
	w.Hot = -1

	return 1
}

// Press dispatches heading clicks and row selection unless a rename is active.
func (w *rowView) Press(e *kit.InputEvent) int {
	if w.Edit != nil {
		return 1
	}
	if w.headerHeight() != 0 && e.Y < w.Y+w.top() { // column heading: Tk's heading command
		ncols := min(16, len(w.headers))
		xs := rvColumns(ncols, w.X+rvPad(w), w.W-2*rvPad(w)-w.barWidth())

		for k := range ncols {
			if e.X >= xs[k] && e.X < xs[k+1] {
				kit.Emit(w, kit.EvClick, nil, float64(k), 0)
				break
			}
		}

		return 1
	}
	ops := w.rows()
	i := w.rowAt(e.Y)
	if i >= 0 && !ops.pressRow(i, e) {
		w.clickSelect(i, e)
	}

	return 1
}

// Dbl begins renaming unless a row control handles the double-click.
func (w *rowView) Dbl(e *kit.InputEvent) int {
	ops := w.rows()
	i := w.rowAt(e.Y)
	if i < 0 || ops.pressRow(i, e) {
		return 1
	}
	ops.selectRow(i)
	w.beginRename(i)

	return 1
}

// StepBy moves toward earlier rows for positive steps and reveals the selection.
func (w *rowView) StepBy(dir int) {
	ops := w.rows()
	count := ops.count()
	if count == 0 {
		return
	}
	i := ops.selected()
	start := max(i, 0)
	ops.selectRow(kit.ClampI(start-dir, 0, count-1))
	if w.SelMode >= 2 { // extended / single: the keyboard moves the selection
		ops.resetMarks()
		ops.mark(ops.selected(), true)
		kit.Emit(w, kit.EvChange, nil, float64(ops.selected()), 0)
	}
	w.scrollIntoView()
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *rowView) Wheel(e *kit.InputEvent) int {
	if kit.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		w.StepBy(dir)

		return 1
	}
	ns := kit.ClampI(w.Scroll-e.Delta, 0, w.maxScroll())
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key handles row navigation and inline editing shortcuts.
func (w *rowView) Key(e *kit.InputEvent) int {
	if w.Edit != nil {
		return kit.EditKey(w, e)
	}
	ops := w.rows()
	if kit.KeysymIs(e.Keysym, "Up") || kit.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if kit.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}
		w.StepBy(dir)

		return 1
	}
	if (kit.KeysymIs(e.Keysym, "Home") || kit.KeysymIs(e.Keysym, "End")) && ops.count() != 0 {
		row := ops.count() - 1
		if kit.KeysymIs(e.Keysym, "Home") {
			row = 0
		}
		ops.selectRow(row)
		w.scrollIntoView()

		return 1
	}
	if kit.KeysymIs(e.Keysym, "F2") && ops.selected() >= 0 {
		w.beginRename(ops.selected())

		return 1
	}
	if kit.ValueKey(w, e) {
		return 1
	}

	return 0
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *rowView) FinishEdit(confirm bool) {
	ops := w.rows()
	renamed := false
	if confirm && w.Edit != nil && w.Edit.Text != "" {
		renamed = ops.rename(w.RenameRow, w.Edit.Text)
	}
	ops.renameEnd() // release the retained target before the event
	if renamed {
		kit.Emit(w, kit.EvRename, nil, float64(w.RenameRow), 0)
	}
}

// Draw clamps the scroll offset and paints the visible rows.
func (w *rowView) Draw(rd *kit.Renderer) {
	ops := w.rows()
	r := kit.NodeRect(w)
	box := rd.Theme.Box
	if kit.Is[*Tree](w) {
		box.Inner = rd.Theme.FileBack
	}
	if !w.Enabled() {
		box.Inner[3] /= 2
	}
	br := r
	rd.WidgetBox(&box, br, w.Corners, nil)
	p, rh, sb, count := rvPad(w), w.rowHeight(), w.barWidth(), ops.count()
	w.Scroll = kit.ClampI(w.Scroll, 0, w.maxScroll())
	sel := ops.selected()
	rd.ClipPush(w.X+1, w.Y+1, w.W-2, w.H-2)
	w.drawHeaders(rd, w.X+p, w.W-2*p-sb)
	if kit.Is[*Tree](w) {
		w.drawTreeStripes(rd, rh)
	}

	for i := w.Scroll; i < count; i++ {
		y := w.rowY(i)
		if y >= w.Y+w.H {
			break
		}
		row := kit.R(w.X+p, y, w.W-2*p-sb, rh)
		st := 0
		if w.selectedRow(i, sel) {
			st |= kit.STSelect
		}
		if i == w.Hot && w.Hovered() {
			st |= kit.STHover
		}
		style := kit.WidgetState(&rd.Theme.ListItem, st&kit.STSelect)
		rd.WidgetListItemBut(&style, row, st)
		if w.Edit != nil && i == w.RenameRow {
			rd.TeDraw(w.Edit, &row, rd.Theme.ListItem.Text)
		} else {
			tc := rd.Theme.ListItem.Text
			if st&kit.STSelect != 0 {
				tc = rd.Theme.ListItem.TextSel
			}
			if !w.Enabled() {
				tc[3] /= 2
			}
			ops.drawRow(rd, i, row, tc)
		}
	}
	rd.ClipPop()
	if sb != 0 { // thin Blender scrollbar
		top := w.top()
		trackH := w.H - p - top
		vis := w.visibleRows()
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(w.Y+top) + (float32(trackH)-th)*float32(w.Scroll)/float32(max(1, count-vis))
		c := kit.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(float32(w.X+w.W-sb)-float32(p)*0.5, ty, float32(sb)*0.6, th, float32(sb)*0.3, kit.CnrAll, c)
	}
}

// CursorAt requests a text cursor during inline renaming.
func (w *rowView) CursorAt(x, y int) int {
	if w.Edit != nil {
		return kit.CursorText
	}

	return kit.CursorDefault
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (w *rowView) SetNoScrollbar(on bool) {
	w.Stale()
	if w.NoScrollbar == on {
		return
	}
	w.NoScrollbar = on
	w.Relayout()
	w.Invalidate()
}

// SetHeaders replaces the column headings and reserves a header row when nonempty.
func (w *rowView) SetHeaders(headers []string) {
	w.Stale()
	w.headers = append([]string(nil), headers...)
	w.Relayout()
	w.Invalidate()
}

// SelectionMode reports the row selection policy.
func (w *rowView) SelectionMode() int {
	return w.SelMode
}

// SetSelMode updates the row selection policy without changing marks.
func (w *rowView) SetSelMode(mode int) {
	w.Stale()
	w.SelMode = mode
	w.Invalidate()
}

// A11yItem exposes a visible row as a list option or tree item.
func (w *rowView) A11yItem(i int, r *kit.A11yNode) bool {
	ops := w.rows()
	row := w.Scroll + i
	if i >= w.visibleRows() || row >= ops.count() {
		return false
	}
	if kit.Is[*Tree](w) {
		r.Role = kit.RoleTreeItem
	} else {
		r.Role = kit.RoleListBoxOption
	}
	r.Name = ops.text(row)
	r.Flags = kit.A11ySelectable | kit.A11yClickable
	if w.selectedRow(row, ops.selected()) {
		r.Flags |= kit.A11ySelected
	}
	r.X = float32(w.X)
	r.Y = float32(w.rowY(row))
	r.W = float32(w.W - w.barWidth())
	r.H = float32(w.rowHeight())

	return true
}

// A11yDo selects a row relative to the first visible row on an accessibility click.
func (w *rowView) A11yDo(item, action int) int {
	if item < 0 || action != kit.A11yClick {
		return 0
	}
	w.clickSelect(w.Scroll+item, &kit.InputEvent{})

	return 1
}

func (w *rowView) rows() rows {
	return w.Widget.(rows)
}

// rowHeight is rv_row_h: one widget unit unless the view says otherwise.
func (w *rowView) rowHeight() int {
	h := w.rows().rowH()
	if h > 0 {
		return h
	}

	return kit.RendererOf(w).Unit()
}

func (w *rowView) headerHeight() int {
	if len(w.headers) > 0 {
		return kit.RendererOf(w).Unit()
	}

	return 0
}

func (w *rowView) top() int {
	return rvPad(w) + w.headerHeight()
}

func (w *rowView) visibleRows() int {
	return max(1, (w.H-rvPad(w)-w.top())/w.rowHeight())
}

func (w *rowView) maxScroll() int {
	return max(0, w.rows().count()-w.visibleRows())
}

func (w *rowView) rowAt(y int) int {
	if y < w.Y+w.top() {
		return -1
	}
	i := (y-w.Y-w.top())/w.rowHeight() + w.Scroll
	if i >= 0 && i < w.rows().count() {
		return i
	}

	return -1
}

func (w *rowView) rowY(row int) int {
	return w.Y + w.top() + (row-w.Scroll)*w.rowHeight()
}

func (w *rowView) barWidth() int {
	if w.NoScrollbar {
		return 0
	}
	if w.rows().count() > w.visibleRows() {
		return kit.IRound(0.3 * float32(kit.RendererOf(w).Unit()))
	}

	return 0
}

func (w *rowView) scrollIntoView() {
	i, vis := w.rows().selected(), w.visibleRows()
	if i < 0 {
		return
	}
	if i < w.Scroll {
		w.Scroll = i
	} else if i >= w.Scroll+vis {
		w.Scroll = i - vis + 1
	}
	w.Invalidate()
}

func (w *rowView) drawHeaders(rd *kit.Renderer, x0, width int) {
	hh := w.headerHeight()
	if hh == 0 {
		return
	}
	ncols := min(16, len(w.headers))
	xs := rvColumns(ncols, x0, width)
	line := kit.RGBAAlpha(rd.Theme.Text, 0.12)
	y := w.Y + rvPad(w)
	rd.FillF(float32(x0), float32(y+hh-1), float32(width), 1, line)
	tc := rd.Theme.Text
	tc[3] = 170

	for k := range ncols {
		r := kit.R(xs[k], y, xs[k+1]-xs[k], hh)
		rd.TextIn(r, w.headers[k], tc, kit.AlignLeft, false)
		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func (w *rowView) selectedRow(row, sel int) bool {
	if w.SelMode != 0 {
		return w.rows().rowMarked(row)
	}

	return row == sel
}

// clickSelect is rv_click_select: Tk's browse/multiple/extended modes.
func (w *rowView) clickSelect(row int, e *kit.InputEvent) {
	ops := w.rows()
	selMode := w.SelMode
	if selMode == 0 {
		ops.selectRow(row)

		return
	}

	active := ops.selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		ops.resetMarks()
		ops.mark(row, true)
	case selMode == 1 || kit.EvCtrl(e):
		ops.mark(row, !ops.rowMarked(row))
	case kit.EvShift(e) && active >= 0:
		ops.resetMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			ops.mark(r, true)
		}
	default:
		ops.resetMarks()
		ops.mark(row, true)
	}
	if !kit.EvShift(e) {
		ops.selectRow(row) // the active row (Shift keeps the anchor)
	}
	w.Invalidate()
	kit.Emit(w, kit.EvChange, nil, float64(row), 0)
}

func (w *rowView) beginRename(row int) {
	ops := w.rows()
	w.RenameRow = row
	ops.renameBegin(row)
	kit.BeginEdit(w, ops.text(row), true)
}

// Blender's Outliner continues alternating rows below the last item.
func (w *rowView) drawTreeStripes(rd *kit.Renderer, rh int) {
	color := kit.RGBA(rd.Theme.FileRowAlternate)

	start := w.rowY(w.Scroll | 1)
	for y := start; y < w.Y+w.H; y += 2 * rh {
		rd.FillF(float32(w.X), float32(y), float32(w.W), float32(rh), color)
	}
}

// -- ListView ---------------------------------------------------------

// listMarkMax bounds a mark row: C grows the slice to any index.
const listMarkMax = 1 << 20

// List presents scrollable rows with optional selection marks.
type List struct {
	rowView
	kit.ChoiceItems
	kit.ItemIndex
	Marks []byte
}

// Marked reports whether the row has a selection mark.
func (w *List) Marked(row int) bool {
	return w.rowMarked(row)
}

// SetMark sets a selection mark without moving the active row.
func (w *List) SetMark(row int, on bool) {
	w.Stale()
	w.mark(row, on)
}

// ClearMarks removes all selection marks without moving the active row.
func (w *List) ClearMarks() {
	w.Stale()
	w.resetMarks()
}

// ToText returns the label at the current value index.
func (w *List) ToText() (string, bool) {
	return w.text(int(w.Value)), true
}

// WidgetInfo exposes the rows as an interactive list box.
func (w *List) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "list", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox}
}

func (w *List) count() int {
	return len(w.Items)
}

func (w *List) text(row int) string {
	return w.ItemText(row)
}

func (w *List) selected() int {
	if len(w.Items) != 0 {
		return int(w.Value)
	}

	return -1
}

func (w *List) selectRow(row int) {
	w.SetValue(float64(row))
}

func (w *List) rename(row int, text string) bool {
	if row < 0 || row >= len(w.Items) {
		return false
	}
	w.Items[row] = text

	return true
}

func (w *List) drawRow(rd *kit.Renderer, row int, r kit.Rect, color [4]uint8) {
	icon := w.ItemIconAt(row)
	rd.TextIcon(r, w.Items[row], icon, color, kit.AlignLeft, w.Enabled())
}

func (w *List) rowMarked(row int) bool {
	return row >= 0 && row < len(w.Marks) && w.Marks[row] != 0
}

func (w *List) mark(row int, on bool) {
	if row < 0 || row >= listMarkMax {
		return
	}
	if row >= len(w.Marks) {
		count := min(max(row+1, len(w.Items)), listMarkMax)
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

func (w *List) resetMarks() {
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

// -- TreeView ---------------------------------------------------------

// Tree presents expandable items as a flattened sequence of visible rows.
type Tree struct {
	rowView
	toggling *TreeItem
	data     treeData
}

// TreeItem is BKTreeItem: one tree row and its children.
type TreeItem struct {
	Values      []string // extra columns
	label       string
	Icon        int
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

// treeClearItems is tree_clear_items: drop a subtree's cached tree pointer.
func treeClearItems(it *TreeItem, tree *Tree) {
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
		if kid.ref == nil {
			TreeItemDestroy(kid)
		}
	}
	it.kids = nil
	it.label = ""
	it.Values = nil
}

// SetValues is BK_tree_item_set_values.
func (it *TreeItem) SetValues(values []string) {
	it.Values = append([]string(nil), values...)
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
		t := &tree.data
		t.roots = slices.DeleteFunc(t.roots, func(r *TreeItem) bool { return r == it })
		if t.selected == it {
			tree.data.selected = nil
		}
		treeFlatten(tree)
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

// TreeSetRoots is BK_tree_set_roots.
func TreeSetRoots(n *Tree, roots []*TreeItem) {
	t := &n.data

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

	return kit.IRound(0.7 * float32(kit.RendererOf(n).Unit())) // tree_view.cc: indent 0.7 units
}

func treeColX(n *Tree, k int) int {
	t := &n.data
	right := n.X + n.W - rvPad(n) - n.barWidth()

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

func treeSetToggle(n *Tree, it *TreeItem, col, value int) {
	if it.Toggle(col) != (value != 0) {
		it.SetToggle(col, value != 0)
		n.Invalidate()
		n.emitToggle(it, col, float64(value))
	}
}

// treeOpen is tree_open: user expand/collapse, Tk's TreeviewOpen/Close.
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
	n *Tree,
	it *TreeItem,
	part, icon int,
	cx, cy float32,
	color [4]uint8,
	alpha float32,
) {
	t := &n.data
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
func (w *Tree) Drag(e *kit.InputEvent) int {
	t := &w.data
	if t.toggleCol != 0 { // drag down a toggle column (outliner)
		row := w.rowAt(e.Y)
		if row >= 0 {
			treeSetToggle(w, t.rows[row], t.toggleCol-1, t.toggleValue)
		}

		return 1
	}

	return 0
}

// Release ends the current toggle-column drag.
func (w *Tree) Release(e *kit.InputEvent) int {
	w.data.toggleCol = 0

	return 1
}

// Key handles branch expansion and parent navigation before row shortcuts.
func (w *Tree) Key(e *kit.InputEvent) int {
	t := &w.data
	if w.Edit == nil && t.selected != nil &&
		(kit.KeysymIs(e.Keysym, "Left") || kit.KeysymIs(e.Keysym, "Right")) {
		treeBranchKey(w, t.selected, e)
		w.Invalidate()

		return 1
	}

	return w.rowView.Key(e)
}

func treeBranchKey(n *Tree, it *TreeItem, e *kit.InputEvent) {
	if kit.KeysymIs(e.Keysym, "Right") && len(it.kids) != 0 {
		treeOpen(n, it, true, kit.EvShift(e))
	} else if kit.KeysymIs(e.Keysym, "Left") {
		if it.Expanded && len(it.kids) != 0 {
			treeOpen(n, it, false, kit.EvShift(e))
		} else if it.parent != nil {
			parent := it.parent
			n.data.selected = parent
			kit.Emit(n, kit.EvChange, parent.ref, float64(n.selected()), 0)
			n.scrollIntoView()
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
	if row := n.selected(); row >= 0 {
		n.beginRename(row)
	}
}

// ContextItems offers subtree expansion, collapse and rename only for a selection.
func (w *Tree) ContextItems() []kit.MenuItem {
	if w.data.selected == nil {
		return nil
	}

	return []kit.MenuItem{
		{Text: "Expand All", Checked: -1, Enabled: 1, Data: w, Fn: treeExpandAll},
		{Text: "Collapse All", Checked: -1, Enabled: 1, Data: w, Fn: treeCollapseAll},
		{Text: "-", Checked: -1, Enabled: 1, Data: w},
		{Text: "Rename", Shortcut: "F2", Checked: -1, Enabled: 1, Data: w, Fn: treeRenameSelected},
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

// SetRowHeight sets the row height in pixels, using the default for nonpositive values or NaN.
func (w *Tree) SetRowHeight(px float64) {
	w.Stale()
	if h := treeMetric(px); h != w.data.rowH {
		w.data.rowH = h
		w.Relayout()
		w.Invalidate()
	}
}

// RowHeight returns the effective row height in pixels.
func (w *Tree) RowHeight() int {
	return w.rowHeight()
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
func (*Tree) Reset() {} // the C's reset is empty

// TreeSelected is BK_tree_selected.
func TreeSelected(n *Tree) *TreeItem {
	if n == nil {
		return nil
	}

	return n.data.selected
}

// TreeSelect is BK_tree_select.
func TreeSelect(n *Tree, it *TreeItem) {
	n.data.selected = it
	n.Invalidate()
}

// TreeRowCount is BK_tree_row_count.
func TreeRowCount(n *Tree) int {
	if n == nil {
		return 0
	}

	return n.count()
}

// TreeRow is BK_tree_row.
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

// TreeRowRect is BK_tree_row_rect.
func TreeRowRect(n *Tree, row int) kit.Rect {
	if n == nil {
		return kit.Rect{}
	}

	return kit.R(n.X+rvPad(n), n.rowY(row), n.W-2*rvPad(n)-n.barWidth(), n.rowHeight())
}

// TreeSetRowIcon is BK_tree_set_row_icon.
func TreeSetRowIcon(n *Tree, draw RowIconFn, user any) {
	t := &n.data
	t.rowIcon = draw
	t.rowIconUsr = user
	n.Invalidate()
}

// NodeClearMarks is BK_node_clear_marks.
func NodeClearMarks(widget kit.Widget) {
	n := kit.BaseOf(widget)
	if n == nil {
		return
	}
	if tree := kit.As[*Tree](n); tree != nil {
		t := &tree.data
		t.rowIcon = nil
		t.rowIconUsr = nil
	}

	for _, kid := range n.Kids {
		NodeClearMarks(kid)
	}
}

// IconsChanged is bk_tree_columns_from_icons.
func (w *Tree) IconsChanged() {
	t := &w.data

	t.ncolumns = min(4, len(w.ItemIconsS)/2)
	for i := 0; i < t.ncolumns*2 && i < len(w.ItemIcons); i++ {
		t.columns[i] = w.ItemIcons[i]
	}
}

// WidgetInfo exposes hierarchical rows as a selectable tree.
func (w *Tree) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "tree", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleTree}
}

func (w *Tree) count() int {
	treeFlatten(w)

	return len(w.data.rows)
}

func (w *Tree) text(row int) string {
	treeFlatten(w)
	if row >= 0 && row < len(w.data.rows) {
		return w.data.rows[row].Label()
	}

	return ""
}

func (w *Tree) selected() int {
	treeFlatten(w)

	return slices.Index(w.data.rows, w.data.selected)
}

func (w *Tree) selectRow(row int) {
	t := &w.data
	treeFlatten(w)
	if row >= 0 && row < len(t.rows) {
		it := t.rows[row]
		if it != t.selected {
			w.data.selected = it
			w.Invalidate()
			kit.Emit(w, kit.EvChange, it.ref, float64(row), 0)
		}
	}
}

func (w *Tree) renameBegin(row int) {
	t := &w.data
	treeFlatten(w)
	var it *TreeItem
	if row >= 0 && row < len(t.rows) {
		it = t.rows[row]
	}
	t.renameItem = it
}

func (w *Tree) renameEnd() {
	w.data.renameItem = nil
}

func (w *Tree) rename(row int, text string) bool {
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

func (w *Tree) rowH() int {
	return w.data.rowH
}

func (w *Tree) pressRow(row int, e *kit.InputEvent) bool {
	t := &w.data
	it := t.rows[row]
	ind := treeIndent(w)
	ax := w.X + rvPad(w) + t.depth[row]*ind
	if len(it.kids) != 0 && e.X >= ax && e.X < ax+ind {
		treeOpen(w, it, !it.Expanded, kit.EvShift(e)) // Shift: recursively
		w.Invalidate()

		return true
	}

	for k := range t.ncolumns {
		cx := treeColX(w, k)
		if e.X >= cx && e.X < cx+kit.RendererOf(w).Unit() {
			value := !it.Toggle(k)
			treeSetToggle(w, it, k, kit.Btoi(value))
			t.toggleCol = k + 1
			t.toggleValue = kit.Btoi(value)

			return true
		}
	}

	return false
}

func (w *Tree) drawRow(rd *kit.Renderer, row int, r kit.Rect, color [4]uint8) {
	t := &w.data
	it := t.rows[row]
	depth, ind := t.depth[row], treeIndent(w)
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
		treeRowMark(rd, w, it, RowIconDisclosure, icon, float32(ax)+float32(ind)*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, color, 1)
	}
	right := r.Xmax
	if t.ncolumns != 0 {
		right = treeColX(w, 0)
	}
	ncols := min(16, max(len(w.headers), len(it.Values)+1))
	xs := rvColumns(ncols, r.Xmin, right-r.Xmin)
	lrX := ax + ind - kit.RendererOf(w).Pad()/2
	if t.flat {
		lrX = r.Xmin
	}
	lr := kit.Rect{Xmin: lrX, Ymin: r.Ymin, Xmax: xs[1], Ymax: r.Ymax}
	if t.rowIcon != nil {
		// The kit's metrics, the host's mark: the label keeps its place.
		tr := lr
		if it.Icon != 0 {
			treeRowMark(rd, w, it, RowIconItem, it.Icon, kit.TextIconCX(lr, it.Label()),
				float32(lr.Ymin)+float32(lr.H())*0.5, color, 1)
			tr.Xmin = kit.TextLabelX(lr)
		}
		rd.TextIn(tr, it.Label(), color, kit.AlignLeft, false)
	} else {
		rd.TextIcon(lr, it.Label(), it.Icon, color, kit.AlignLeft, w.Enabled())
	}

	for k := 1; k < ncols && k-1 < len(it.Values); k++ {
		cr := kit.R(xs[k], r.Ymin, xs[k+1]-xs[k], r.H())
		rd.TextIn(cr, it.Values[k-1], color, kit.AlignLeft, false)
	}

	for k := range t.ncolumns {
		on := kit.Btoi(it.Toggle(k))
		icon := t.columns[k*2+on]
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

func (w *Tree) rowMarked(row int) bool {
	treeFlatten(w)

	return row >= 0 && row < len(w.data.rows) && w.data.rows[row].Marked
}

func (w *Tree) mark(row int, on bool) {
	treeFlatten(w)
	if row >= 0 && row < len(w.data.rows) {
		w.data.rows[row].Marked = on
		w.Invalidate()
	}
}

func (w *Tree) resetMarks() {
	for _, root := range w.data.roots {
		treeUnmark(root)
	}
	w.Invalidate()
}

func (t *Tree) emitToggle(item *TreeItem, column int, value float64) {
	previous := t.toggling
	t.toggling = item
	defer func() { t.toggling = previous }()
	kit.Emit(t, kit.EvToggle, item.ref, float64(column), value)
}

// -- GridView (preview tiles) -----------------------------------------

// Gridview lays out selectable previews in scrollable rows of square tiles.
type Gridview struct {
	kit.Base
	kit.HoverIndex
	kit.ChoiceItems
	kit.VerticalScroll
	kit.ItemIndex
	kit.IconItems
	Tile   float32
	colors [][4]float32
}

// SetTile sets the tile size in renderer units and requests layout.
func (w *Gridview) SetTile(tile float32) {
	w.Stale()
	w.Tile = tile
	w.Relayout()
	w.Invalidate()
}

func tilePx(n *Gridview) int {
	tile := 4.0
	if v := float64(n.Tile); v > 0 {
		tile = v
	}

	return kit.IRound(float32(tile * float64(kit.RendererOf(n).Unit())))
}

func gridCols(n *Gridview) int {
	p := kit.RendererOf(n).Pad()

	return max(1, (n.W-p)/(tilePx(n)+p))
}

func gridTile(n *Gridview, i int) kit.Rect {
	t, p, cols := tilePx(n), kit.RendererOf(n).Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols

	return kit.R(
		kit.IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)),
		n.Y+p+(r-n.Scroll)*(t+p),
		t,
		t,
	)
}

func gridIndexAt(n *Gridview, x, y int) int {
	for i := range len(n.Items) {
		r := gridTile(n, i)
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}

	return -1
}

func gridVisibleRows(n *Gridview) int {
	return max(1, n.H/(tilePx(n)+kit.RendererOf(n).Pad()))
}

func gridContentRows(n *Gridview) int {
	return (len(n.Items) + gridCols(n) - 1) / gridCols(n)
}

// Destroy releases the tile color buffer.
func (w *Gridview) Destroy() {
	w.colors = nil
}

// GridviewColors returns the tile colors.
func GridviewColors(n *Gridview) [][4]float32 {
	if n == nil {
		return nil
	}
	out := make([][4]float32, len(n.colors))
	copy(out, n.colors)

	return out
}

// GridviewSetColors is BK_gridview_set_colors.
func GridviewSetColors(n *Gridview, colors [][4]float32) {
	n.colors = slices.Clone(colors)
	n.Invalidate()
}

// Measure reserves two columns and HeightUnits padded rows.
func (w *Gridview) Measure(rd *kit.Renderer) (int, int) {
	t, p := tilePx(w), kit.RendererOf(w).Pad()
	width := t*2 + 3*p
	h := int(float32(w.HeightUnits)*float32(t+p) + float32(p))

	return width, h
}

// PointerMove invalidates the grid when the hovered tile changes.
func (w *Gridview) PointerMove(e *kit.InputEvent) int {
	hot := gridIndexAt(w, e.X, e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

		return 1
	}

	return 0
}

// Press selects the tile under the pointer.
func (w *Gridview) Press(e *kit.InputEvent) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
	}

	return 1
}

// Dbl selects and activates the double-clicked tile.
func (w *Gridview) Dbl(e *kit.InputEvent) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
		w.Activate()
	}

	return 1
}

// Wheel scrolls by rows or steps the selection with Ctrl.
func (w *Gridview) Wheel(e *kit.InputEvent) int {
	if kit.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		w.SetValue(float64(kit.ClampI(int(w.Value)-dir, 0, len(w.Items)-1)))

		return 1
	}
	ns := kit.ClampI(w.Scroll-e.Delta, 0, max(0, gridContentRows(w)-gridVisibleRows(w)))
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key moves by tile or row with arrow keys and reveals the selection.
func (w *Gridview) Key(e *kit.InputEvent) int {
	move := 0

	switch {
	case kit.KeysymIs(e.Keysym, "Left"):
		move = -1
	case kit.KeysymIs(e.Keysym, "Right"):
		move = 1
	case kit.KeysymIs(e.Keysym, "Up"):
		move = -gridCols(w)
	case kit.KeysymIs(e.Keysym, "Down"):
		move = gridCols(w)
	}
	if move != 0 && len(w.Items) != 0 {
		w.SetValue(float64(kit.ClampI(int(w.Value)+move, 0, len(w.Items)-1)))
		r := int(w.Value) / gridCols(w)
		vis := gridVisibleRows(w)
		w.Scroll = min(max(w.Scroll, r-vis+1), r)

		return 1
	}
	if kit.ValueKey(w, e) {
		return 1
	}

	return 0
}

// Draw paints visible tile previews and labels.
func (grid *Gridview) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(grid)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, grid.Corners, nil)
	rd.ClipPush(grid.X+1, grid.Y+1, grid.W-2, grid.H-2)
	uu := float32(rd.Unit())

	for i := range len(grid.Items) {
		t := gridTile(grid, i)
		if t.Ymax < grid.Y || t.Ymin > grid.Y+grid.H {
			continue
		}
		sel := i == int(grid.Value)
		hot := i == grid.Hot && grid.Hovered()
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
		if i < len(grid.colors) && grid.colors[i][3] > 0 {
			rd.RoundBox(float32(t.Xmin)+pad, float32(t.Ymin)+pad, pw, ph, 0.2*uu, kit.CnrAll, grid.colors[i])
		} else {
			icon := grid.ItemIconAt(i)
			rd.Icon(icon, float32(t.Xmin)+float32(t.W())*0.5,
				float32(t.Ymin)+pad+ph*0.5, nil, 1, min(pw, ph)*0.6)
		}
		lr := kit.R(t.Xmin, t.Ymax-int(1.15*uu), t.W(), int(uu))
		col := rd.Theme.ListItem.Text
		if sel {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIn(lr, grid.Items[i], col, kit.AlignCenter, false)
	}
	rd.ClipPop()
}

// ToText returns the selected label or an empty string for an invalid index.
func (w *Gridview) ToText() (string, bool) {
	return w.ItemText(int(w.Value)), true
}

// Leave clears the hovered tile.
func (w *Gridview) Leave() int {
	w.Hot = -1

	return 1
}

// StepBy moves toward earlier items for positive steps and clamps at the ends.
func (w *Gridview) StepBy(dir int) {
	w.SetValue(float64(kit.ClampI(int(w.Value)-dir, 0, max(0, len(w.Items)-1))))
}

// Activate emits an activation event with the current tile index.
func (w *Gridview) Activate() {
	kit.Emit(w, kit.EvActivate, nil, w.Value, 0)
}

// WidgetInfo exposes the selectable tiles as a list box.
func (w *Gridview) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "gridview", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox}
}
