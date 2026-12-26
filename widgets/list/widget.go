// SPDX-License-Identifier: GPL-3.0-or-later

// Package list displays selectable, editable rows.
package list

import (
	"cmp"
	"image"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// List presents scrollable rows with optional selection marks.
type List struct {
	rasm.Base
	State
	ChoiceItems
	ItemIndex
	Marks       []byte
	sparseMarks map[int]bool
}

// New builds a scrollable, renameable list with value selected.
func New(items []string, value int, o Opt) *List {
	widget := &List{}

	widget.Init(model{widget})
	rasm.InitBase(
		widget,
		&widget.HoverIndex,
		&widget.RowCount,
		&widget.VerticalScroll,
		&widget.IconItems,
		&widget.ChoiceItems,
		&widget.ItemIndex,
	)

	o.Apply(widget)

	rows := o.Rows
	if rows <= 0 {
		rows = 5
	}

	widget.SetRows(rows)
	widget.SetItems(items)

	if len(o.Icons) > 0 {
		widget.SetIcons(o.Icons)
	}

	widget.SetValueInitial(float64(value))

	if o.OnChange != nil || o.OnRename != nil {
		cb, ren := o.OnChange, o.OnRename

		rasm.On(widget, rasm.Handlers{
			Change: func(rasm.Widget) {
				if cb != nil {
					cb(int(widget.Value))
				}
			},
			Rename: func(_ rasm.Widget, index int, text string) {
				if ren != nil {
					ren(index, text)
				}
			},
		})
	}

	return widget
}

// ClearSelection silently removes the active row without changing multiple-selection marks.
func (w *List) ClearSelection() {
	w.Stale()

	if w.Value != -1 {
		w.Value = -1
		w.Invalidate()
	}
}

// ViewItems returns the list's row labels.
func ViewItems(n *List) []string {
	if n == nil {
		return nil
	}

	return append([]string(nil), n.Items...)
}

// SetListViewItems replaces the labels and clamps the selected index.
func SetListViewItems(n *List, items []string) {
	if n != nil {
		n.SetItems(items)
	}
}

// Scroll returns the vertical scroll offset in rows.
func Scroll(w *List) int {
	if w == nil {
		return 0
	}

	return w.Scroll
}

// Editing reports whether a row is being renamed.
func Editing(w *List) bool {
	return w != nil && w.Edit != nil
}

// Marked reports whether the row has a selection mark.
func (w *List) Marked(row int) bool {
	return model{w}.RowMarked(row)
}

// SetMark sets a selection mark without moving the active row.
func (w *List) SetMark(row int, on bool) {
	w.Stale()
	model{w}.Mark(row, on)
}

// ClearMarks removes all selection marks without moving the active row.
func (w *List) ClearMarks() {
	w.Stale()
	model{w}.ResetMarks()
}

// ToText returns the label at the current value index.
func (w *List) ToText() (string, bool) {
	return model{w}.Text(int(w.Value)), true
}

// WidgetInfo exposes the rows as an interactive list box.
func (w *List) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "list", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: rasm.RoleListBox}
}

type model struct{ List *List }

func (m model) Count() int {
	w := m.List

	return len(w.Items)
}

func (m model) Text(row int) string {
	w := m.List

	return w.ItemText(row)
}

func (m model) Selected() int {
	w := m.List
	if len(w.Items) != 0 {
		return int(w.Value)
	}

	return -1
}

func (m model) SelectRow(row int) {
	w := m.List
	w.SetValue(float64(row))
}

func (m model) Rename(row int, text string) bool {
	w := m.List
	if row < 0 || row >= len(w.Items) {
		return false
	}

	w.Items[row] = text

	return true
}

func (m model) DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, color [4]uint8) {
	w := m.List
	icon := w.ItemIconAt(row)
	caption := w.RowLabel(row)
	caption.Present(r, w.Items[row], icon, color, rasm.AlignLeft)
	rasm.DrawTree(caption, rd)
}

func (m model) RowMarked(row int) bool {
	w := m.List

	if row >= 0 && row < len(w.Marks) {
		return w.Marks[row] != 0
	}

	return w.sparseMarks[row]
}

func (m model) Mark(row int, on bool) {
	w := m.List

	if row < 0 {
		return
	}

	if row >= len(w.Marks) && row < len(w.Items) {
		w.Marks = append(w.Marks, make([]byte, len(w.Items)-len(w.Marks))...)
		for i := range w.sparseMarks {
			if i < len(w.Marks) {
				w.Marks[i] = 1
				delete(w.sparseMarks, i)
			}
		}
	}

	switch {
	case row < len(w.Marks):
		if on {
			w.Marks[row] = 1
		} else {
			w.Marks[row] = 0
		}
	case on:
		if w.sparseMarks == nil {
			w.sparseMarks = make(map[int]bool)
		}

		w.sparseMarks[row] = true
	default:
		delete(w.sparseMarks, row)
	}

	w.Invalidate()
}

func (m model) ResetMarks() {
	w := m.List
	clear(w.Marks)
	clear(w.sparseMarks)
	w.Invalidate()
}

func (model) RowH() int {
	return 0
}

func (model) PressRow(int, *input.Event) bool {
	return false
}

func (model) RenameBegin(int) {}

func (model) RenameEnd() {}

// State handles row geometry, input and drawing for a list or tree.
type State struct {
	labels      []*text.Text
	model       Model
	marks       marking
	Striped     bool
	NoScrollbar bool

	HoverIndex
	textfield.Editing
	RowCount
	scroll.VerticalScroll
	IconItems
	Headers   []string
	NoRename  bool
	SelMode   int
	RenameRow int
}

// Model supplies the row data and widget-specific interactions.
type Model interface {
	Count() int
	Text(row int) string
	Selected() int
	SelectRow(row int)
	PressRow(row int, e *input.Event) bool
	RowH() int
	DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, color [4]uint8)
}

type renaming interface {
	RenameBegin(row int)
	Rename(row int, text string) bool
	RenameEnd()
}

type marking interface {
	RowMarked(row int) bool
	Mark(row int, on bool)
	ResetMarks()
}

// Init attaches a row model with no active rename.
func (w *State) Init(m Model) {
	w.model, w.RenameRow = m, -1
	w.marks, _ = m.(marking)
}

// Pad returns the inset in pixels for the given renderer scale.
func Pad(nodes ...rasm.Widget) int {
	if len(nodes) == 0 {
		return scalar.IRound(0.15 * float32(rasm.NewRenderer().Unit()))
	}

	return scalar.IRound(0.15 * float32(rasm.RendererOf(nodes[0]).Unit()))
}

// View reports the first row, visible count and total on axis zero.
func (w *State) View(axis int) (first, vis, total int) {
	if axis == 0 {
		return w.Scroll, w.VisibleRows(), w.model.Count()
	}

	return 0, 1, 1
}

// SetView sets the first row on axis zero without clamping it.
func (w *State) SetView(axis, first int) {
	if axis == 0 {
		w.Scroll = first
	}
}

// Measure reserves eight units of width and room for the requested rows and header.
func (w *State) Measure(rd *rasm.Renderer) (float32, float32) {
	row := float32(w.model.RowH())
	if row <= 0 {
		row = rd.LayoutUnit()
	}

	height := float32(w.Rows)*row + 0.3*rd.LayoutUnit()
	if len(w.Headers) > 0 {
		height += rd.LayoutUnit()
	}

	return 8 * rd.LayoutUnit(), min(height, math.MaxInt32)
}

// Columns computes column boundaries, giving the first column extra width.
func Columns(n, x0, w int) [17]int {
	var xs [17]int

	if n <= 1 {
		xs[0] = x0
		xs[1] = x0 + w

		return xs
	}

	var first int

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
func (w *State) PointerMove(e *input.Event) int {
	hot := w.RowAt(e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.RowCount.OwnerBase().Invalidate()

		return 1
	}

	return 0
}

// Leave clears the hovered row.
func (w *State) Leave() int {
	w.Hot = -1

	return 1
}

// Press dispatches heading clicks and row selection unless a rename is active.
func (w *State) Press(e *input.Event) int {
	owner := w.RowCount.OwnerBase()
	if w.Edit != nil {
		return 1
	}

	if w.HeaderHeight() != 0 && e.Y < owner.Y+w.Top() { // Handle column headings separately.
		ncols := min(16, len(w.Headers))
		xs := Columns(ncols, owner.X+Pad(owner), owner.W-2*Pad(owner)-w.BarWidth())

		for k := range ncols {
			if e.X >= xs[k] && e.X < xs[k+1] {
				rasm.Emit(owner, rasm.EvClick, nil, float64(k), 0)

				break
			}
		}

		return 1
	}

	ops := w.model
	i := w.RowAt(e.Y)

	if i >= 0 && !ops.PressRow(i, e) {
		w.clickSelect(i, e)
	}

	return 1
}

// Dbl begins renaming unless a row control handles the double-click.
func (w *State) Dbl(e *input.Event) int {
	ops := w.model
	i := w.RowAt(e.Y)

	if i < 0 || ops.PressRow(i, e) {
		return 1
	}

	ops.SelectRow(i)
	w.BeginRename(i)

	return 1
}

// StepBy moves toward earlier rows for positive steps and reveals the selection.
func (w *State) StepBy(dir int) {
	ops := w.model
	count := ops.Count()

	if count == 0 {
		return
	}

	i := ops.Selected()
	ops.SelectRow(scalar.ClampI(i-dir, 0, count-1))

	if w.SelectionMode() >= 2 { // extended / single: the keyboard moves the selection
		w.marks.ResetMarks()
		w.marks.Mark(ops.Selected(), true)
		rasm.Emit(w.RowCount.OwnerBase(), rasm.EvChange, nil, float64(ops.Selected()), 0)
	}

	w.ScrollIntoView()
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *State) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	if e.Ctrl() {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}

		w.StepBy(dir)

		return 1
	}

	ns := scalar.ClampI(w.Scroll-e.Delta, 0, w.maxScroll())
	if ns != w.Scroll {
		w.Scroll = ns
		w.RowCount.OwnerBase().Invalidate()

		return 1
	}

	return 0
}

// Key handles row navigation and inline editing shortcuts.
func (w *State) Key(e *input.Event) int {
	owner := w.RowCount.OwnerBase()
	if w.Edit != nil {
		return w.EditKey(e)
	}

	ops := w.model

	if input.KeysymIs(e.Keysym, "Up") || input.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if input.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}

		w.StepBy(dir)

		return 1
	}

	if (input.KeysymIs(e.Keysym, "Home") || input.KeysymIs(e.Keysym, "End")) && ops.Count() != 0 {
		row := ops.Count() - 1
		if input.KeysymIs(e.Keysym, "Home") {
			row = 0
		}

		ops.SelectRow(row)
		w.ScrollIntoView()

		return 1
	}

	if input.KeysymIs(e.Keysym, "F2") && ops.Selected() >= 0 {
		w.BeginRename(ops.Selected())

		return 1
	}

	if rasm.ValueKey(owner, e) {
		return 1
	}

	return 0
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *State) FinishEdit(confirm bool) {
	ops, ok := w.model.(renaming)
	if !ok {
		return
	}

	renamed := false

	if confirm && w.Edit != nil && w.Edit.Text != "" {
		renamed = ops.Rename(w.RenameRow, w.Edit.Text)
	}

	ops.RenameEnd() // release the retained target before the event

	if renamed {
		rasm.Emit(w.RowCount.OwnerBase(), rasm.EvRename, nil, float64(w.RenameRow), 0)
	}
}

// DrawTree clamps the scroll offset and paints the visible rows.
func (w *State) DrawTree(rd *rasm.Renderer) {
	owner := w.RowCount.OwnerBase()
	box := rd.Theme.Box

	if w.Striped {
		box.Inner = rd.Theme.FileBack
	}

	if !owner.Enabled() {
		box.Inner[3] /= 2
	}

	rd.Box(rasm.NodeRect(owner), owner.Corners, &box)

	p, rh, sb, count := Pad(owner), w.RowHeight(), w.BarWidth(), w.model.Count()

	w.Scroll = scalar.ClampI(w.Scroll, 0, w.maxScroll())

	sel := w.model.Selected()

	rd.ClipPush(owner.X+1, owner.Y+1, owner.W-2, owner.H-2)
	w.drawHeaders(rd, owner.X+p, owner.W-2*p-sb)

	if w.Striped {
		w.drawTreeStripes(rd, rh)
	}

	for i := w.Scroll; i < count; i++ {
		y := w.RowY(i)
		if y >= owner.Y+owner.H {
			break
		}

		row := rasm.Pixels(owner.X+p, y, owner.W-2*p-sb, rh)

		tc := DrawItem(rd, i, row, w.rowState(i, sel))
		if w.Edit != nil && i == w.RenameRow {
			textfield.DrawEdit(w.Edit, rd, &row, rd.Theme.ListItem.Text)
		} else {
			w.model.DrawRow(rd, i, row, tc)
		}
	}

	rd.ClipPop()

	if sb != 0 { // thin scrollbar
		top := w.Top()
		trackH := owner.H - p - top
		vis := w.VisibleRows()
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(owner.Y+top) + (float32(trackH)-th)*float32(w.Scroll)/float32(max(1, count-vis))
		c := colors.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(
			float32(owner.X+owner.W-sb)-float32(p)*0.5,
			ty,
			float32(sb)*0.6,
			th,
			float32(sb)*0.3,
			rasm.CnrAll,
			c,
		)
	}
}

// Arrange recycles one caption per visible row plus the header.
func (w *State) Arrange(rd *rasm.Renderer) {
	owner := w.RowCount.OwnerBase()
	count := 2 + max(0, owner.H)/w.RowHeight()

	w.labels = text.Recycle(rd, owner, w.labels, count)
}

// RowLabel returns the visible row's child, with -1 reserved for the header.
func (w *State) RowLabel(row int) *text.Text {
	if row < 0 {
		return w.labels[0]
	}

	return w.labels[1+row-w.Scroll]
}

// CursorAt requests a text cursor during inline renaming.
func (w *State) CursorAt(x, y int) int {
	if w.Edit != nil {
		return input.CursorText
	}

	return input.CursorDefault
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (w *State) SetNoScrollbar(on bool) {
	owner := w.RowCount.OwnerBase()
	owner.Stale()

	if w.NoScrollbar == on {
		return
	}

	w.NoScrollbar = on

	owner.Relayout()
	owner.Invalidate()
}

// SetHeaders replaces the column headings and reserves a header row when nonempty.
func (w *State) SetHeaders(headers []string) {
	owner := w.RowCount.OwnerBase()
	owner.Stale()

	w.Headers = append([]string(nil), headers...)

	owner.Relayout()
	owner.Invalidate()
}

// SelectionMode reports the row selection policy; tables always use a single active row.
func (w *State) SelectionMode() int {
	if w.marks == nil {
		return 0
	}

	return w.SelMode
}

// SetSelMode updates the row selection policy without changing marks.
func (w *State) SetSelMode(mode int) {
	owner := w.RowCount.OwnerBase()
	owner.Stale()

	w.SelMode = mode

	owner.Invalidate()
}

// A11yItem exposes a visible row with the role of its data view.
func (w *State) A11yItem(i int, r *rasm.A11yNode) bool {
	owner := w.RowCount.OwnerBase()
	ops := w.model
	row := w.Scroll + i

	if i < 0 || i >= w.VisibleRows() || row < 0 || row >= ops.Count() {
		return false
	}

	switch owner.Meta.A11yRole {
	case rasm.RoleTree:
		r.Role = rasm.RoleTreeItem
	case rasm.RoleTable:
		r.Role = rasm.RoleRow
	default:
		r.Role = rasm.RoleListBoxOption
	}

	r.Name = ops.Text(row)
	r.Flags = rasm.A11ySelectable | rasm.A11yClickable

	if w.selectedRow(row, ops.Selected()) {
		r.Flags |= rasm.A11ySelected
	}

	r.X = float32(owner.X)
	r.Y = float32(w.RowY(row))
	r.W = float32(owner.W - w.BarWidth())
	r.H = float32(w.RowHeight())

	return true
}

// A11yDo selects a row relative to the first visible row on an accessibility click.
func (w *State) A11yDo(item, action int) int {
	if item < 0 || item >= w.VisibleRows() || action != rasm.A11yClick {
		return 0
	}

	row := w.Scroll + item
	if row < 0 || row >= w.model.Count() {
		return 0
	}

	w.clickSelect(row, &input.Event{})

	return 1
}

// RowHeight returns the configured row height or one widget unit by default.
func (w *State) RowHeight() int {
	h := w.model.RowH()
	if h > 0 {
		return h
	}

	return rasm.RendererOf(w.RowCount.OwnerBase()).Unit()
}

// HeaderHeight returns the space reserved for column labels.
func (w *State) HeaderHeight() int {
	if len(w.Headers) > 0 {
		return rasm.RendererOf(w.RowCount.OwnerBase()).Unit()
	}

	return 0
}

// Top returns the first row offset from the top of the view.
func (w *State) Top() int {
	return Pad(w.RowCount.OwnerBase()) + w.HeaderHeight()
}

// VisibleRows returns the number of full rows in the viewport.
func (w *State) VisibleRows() int {
	owner := w.RowCount.OwnerBase()

	return max(1, (owner.H-Pad(owner)-w.Top())/w.RowHeight())
}

// RowAt returns the index at a screen coordinate or -1.
func (w *State) RowAt(y int) int {
	owner := w.RowCount.OwnerBase()
	if y < owner.Y+w.Top() {
		return -1
	}

	i := (y-owner.Y-w.Top())/w.RowHeight() + w.Scroll
	if i >= 0 && i < w.model.Count() {
		return i
	}

	return -1
}

// RowY returns the top of the row in screen coordinates.
func (w *State) RowY(row int) int {
	return w.RowCount.OwnerBase().Y + w.Top() + (row-w.Scroll)*w.RowHeight()
}

// BarWidth returns the width reserved for the scrollbar.
func (w *State) BarWidth() int {
	if w.NoScrollbar {
		return 0
	}

	if w.model.Count() > w.VisibleRows() {
		return scalar.IRound(0.3 * float32(rasm.RendererOf(w.RowCount.OwnerBase()).Unit()))
	}

	return 0
}

// ScrollIntoView reveals the selected row.
func (w *State) ScrollIntoView() {
	i, vis := w.model.Selected(), w.VisibleRows()
	if i < 0 {
		return
	}

	if i < w.Scroll {
		w.Scroll = i
	} else if i >= w.Scroll+vis {
		w.Scroll = i - vis + 1
	}

	w.RowCount.OwnerBase().Invalidate()
}

// BeginRename opens a row editor unless the view disables renaming.
func (w *State) BeginRename(row int) {
	ops, ok := w.model.(renaming)
	if !ok || w.NoRename {
		return
	}

	w.RenameRow = row
	ops.RenameBegin(row)
	w.BeginEdit(w.RowCount.OwnerBase(), w.model.Text(row), true)
}

func (w *State) maxScroll() int {
	return max(0, w.model.Count()-w.VisibleRows())
}

func (w *State) drawHeaders(rd *rasm.Renderer, x0, width int) {
	owner := w.RowCount.OwnerBase()
	hh := w.HeaderHeight()

	if hh == 0 {
		return
	}

	if h, ok := w.model.(interface {
		DrawHeader(*rasm.Renderer, image.Rectangle)
	}); ok {
		h.DrawHeader(rd, rasm.Pixels(x0, owner.Y+Pad(owner), width, hh))

		return
	}

	ncols := min(16, len(w.Headers))
	xs := Columns(ncols, x0, width)
	line := colors.RGBAAlpha(rd.Theme.Text, 0.12)
	y := owner.Y + Pad(owner)
	rd.FillF(float32(x0), float32(y+hh-1), float32(width), 1, line)

	tc := rd.Theme.Text

	tc[3] = 170

	for k := range ncols {
		r := rasm.Pixels(xs[k], y, xs[k+1]-xs[k], hh)
		caption := w.RowLabel(-1)
		caption.Plain(r, w.Headers[k], tc, rasm.AlignLeft, rd.Pad())
		rasm.DrawTree(caption, rd)

		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func (w *State) rowState(row, sel int) int {
	owner := w.RowCount.OwnerBase()
	st := 0

	if w.selectedRow(row, sel) {
		st |= rasm.STSelect
	}

	if row == w.Hot && owner.Hovered() {
		st |= rasm.STHover
	}

	if !owner.Enabled() {
		st |= rasm.STDisabled
	}

	return st
}

func (w *State) selectedRow(row, sel int) bool {
	if w.SelectionMode() != 0 {
		return w.marks.RowMarked(row)
	}

	return row == sel
}

// clickSelect applies browse, multiple or extended selection rules.
func (w *State) clickSelect(row int, e *input.Event) {
	owner := w.RowCount.OwnerBase()
	ops := w.model
	selMode := w.SelectionMode()

	if selMode == 0 {
		ops.SelectRow(row)

		return
	}

	active := ops.Selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		w.marks.ResetMarks()
		w.marks.Mark(row, true)
	case selMode == 1 || e.Ctrl():
		w.marks.Mark(row, !w.marks.RowMarked(row))
	case e.Shift() && active >= 0:
		w.marks.ResetMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			w.marks.Mark(r, true)
		}
	default:
		w.marks.ResetMarks()
		w.marks.Mark(row, true)
	}

	if !e.Shift() {
		ops.SelectRow(row) // the active row (Shift keeps the anchor)
	}

	owner.Invalidate()
	rasm.Emit(owner, rasm.EvChange, nil, float64(row), 0)
}

// Alternating row colors continue below the last item.
func (w *State) drawTreeStripes(rd *rasm.Renderer, rh int) {
	owner := w.RowCount.OwnerBase()
	color := colors.RGBA(rd.Theme.FileRowAlternate)

	start := w.RowY(w.Scroll | 1)
	for y := start; y < owner.Y+owner.H; y += 2 * rh {
		rd.FillF(float32(owner.X), float32(y), float32(owner.W), float32(rh), color)
	}
}

// Viewport tracks whole-row scrolling for fixed-height text views.
type Viewport struct {
	First int
	Rows  int
}

// Init starts at the first row and defaults to a ten-row view.
func (v *Viewport) Init(rows int) {
	if rows <= 0 {
		rows = 10
	}

	*v = Viewport{Rows: rows}
}

// LastStart returns the first row of the last page.
func (v *Viewport) LastStart(n *rasm.Base, rd *rasm.Renderer, count int) int {
	return max(0, count-max(1, n.H/rd.Unit()))
}

// ScrollRows moves by whole rows and lets the parent scroll at either end.
func (v *Viewport) ScrollRows(n *rasm.Base, end, delta int) int {
	next := scalar.ClampI(v.First-delta, 0, end)
	if next == v.First {
		return 0
	}

	v.First = next

	n.Invalidate()

	return 1
}

// DrawRows clips the viewport and paints only rows intersecting it.
func (v *Viewport) DrawRows(n *rasm.Base, rd *rasm.Renderer, count int, draw func(index, y int)) {
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	defer rd.ClipPop()

	y := n.Y
	for i := v.First; i < count && y < n.Y+n.H; i++ {
		draw(i, y)

		y += rd.Unit()
	}
}

// DrawItem paints a transitioning row and returns its current text color.
func DrawItem(rd *rasm.Renderer, key any, rect image.Rectangle, state int) [4]uint8 {
	w := rasm.WidgetState(&rd.Theme.ListItem, state&rasm.STSelect)
	listHover(&w, state)

	if state&rasm.STSelect != 0 {
		w.Text = w.TextSel
	}

	if state&rasm.STDisabled != 0 {
		w.Text[3] /= 2
	}

	w = rd.ItemState(key, w, state)
	rd.Box(rect, rasm.CnrAll, &w)

	return w.Text
}

func listHover(w *theme.WCol, state int) {
	if state&rasm.STHover != 0 {
		colors.BlendRGB((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.2)

		if state&rasm.STSelect != 0 {
			w.Inner[3] = 255
		} else {
			w.Inner[3] = 20
		}
	}
}

// ChoiceItems stores ordered item labels.
type ChoiceItems struct {
	rasm.Binding
	Items []string
}

// SetItems replaces the ordered list of item labels.
func (v *ChoiceItems) SetItems(value []string) {
	n := v.OwnerBase()
	n.Stale()

	v.Items = append([]string(nil), value...)
	if s, ok := n.Widget.(interface{ ClampItems(int) }); ok {
		s.ClampItems(len(value))
	}

	n.Relayout()
	n.Invalidate()
}

// ItemText returns the item at index i or an empty string outside the list.
func (n *ChoiceItems) ItemText(i int) string {
	if n == nil {
		return ""
	}

	items := n.Items
	if i >= 0 && i < len(items) {
		return items[i]
	}

	return ""
}

// ItemIcon asks the widget for an item's icon or returns the zero icon without a provider.
func (n *ChoiceItems) ItemIcon(i int) icons.Icon {
	if n != nil {
		if w, ok := n.OwnerBase().Widget.(ItemIconProvider); ok {
			return w.ItemIconAt(i)
		}
	}

	return icons.Icon{}
}

// ItemIndex stores a nonnegative integral selection without numeric formatting options.
type ItemIndex struct{ number.Scalar }

// Bounds reports the zero lower bound and unit increment of a selection.
func (*ItemIndex) Bounds() (float64, float64, float64, bool, bool) {
	return 0, 0, 1, true, false
}

// Clamp rounds the selection to a nonnegative index.
func (*ItemIndex) Clamp(v float64) float64 {
	return math.Floor(max(v, 0) + 0.5)
}

// IconItems stores per-item icons for widgets that present icon-bearing items.
type IconItems struct {
	rasm.Binding
	ItemIcons []icons.Icon
}

// ItemIconAt returns the zero icon for an invalid index.
func (i *IconItems) ItemIconAt(index int) icons.Icon {
	if index < 0 || index >= len(i.ItemIcons) {
		return icons.Icon{}
	}

	return i.ItemIcons[index]
}

// SetIcons copies icons in item order.
func (v *IconItems) SetIcons(value []icons.Icon) {
	n := v.OwnerBase()
	n.Stale()

	v.ItemIcons = slices.Clone(value)

	if c, ok := n.Widget.(IconObserver); ok {
		c.IconsChanged()
	}

	n.Relayout()
	n.Invalidate()
}

// IconObserver refreshes widget state after an icon list changes.
type IconObserver interface {
	IconsChanged()
}

// ItemIconProvider supplies optional row icons.
type ItemIconProvider interface {
	ItemIconAt(index int) icons.Icon
}

// HoveredIndex returns the hovered item or -1.
func (v *HoverIndex) HoveredIndex() int {
	return v.Hot
}

// HoverIndex records the hovered sub-item, with -1 meaning none.
type HoverIndex struct{ Hot int }

// AttachTo initializes the component when its owner is constructed.
func (v *HoverIndex) AttachTo(_ *rasm.Base) {
	v.Hot = cmp.Or(v.Hot, -1)
}

// RowCount sizes a viewport in rows.
type RowCount struct {
	rasm.Binding
	Rows int
}

// SetRows sets the requested row count.
func (v *RowCount) SetRows(r int) {
	n := v.OwnerBase()
	n.Stale()

	v.Rows = r

	n.Relayout()
}

// AttachTo initializes the component when its owner is constructed.
func (v *RowCount) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	v.Rows = cmp.Or(v.Rows, 5)
}
