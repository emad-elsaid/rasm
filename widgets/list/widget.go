// SPDX-License-Identifier: GPL-3.0-or-later

// Package list displays selectable, editable rows.
package list

import (
	"image"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	editing "github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// List presents scrollable rows with optional selection marks.
type List struct {
	rasm.Base
	Edit   *editing.Editor
	Items  []string // Read-only while mounted; replace rows with SetItems.
	NoUndo bool

	value   float64
	labels  []*text.Text
	model   rowModel
	marker  marking
	modelID *byte

	Rows        int
	Hot         int
	Scroll      int
	ItemIcons   []icons.Icon
	Striped     bool
	NoScrollbar bool
	Headers     []string
	NoRename    bool
	SelMode     int
	RenameRow   int
	Marks       []byte
	sparseMarks map[int]bool
}

// rowModel supplies the row data and widget-specific interactions.
type rowModel interface {
	Count() int
	Text(row int) string
	Selected() int
	SelectRow(row int)
	PressRow(row int, e *input.Event) bool
	RowH() int
	DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, color [4]uint8)
}

type renaming interface {
	RenameBegin(row int) string
	Rename(row int, name string) bool
	RenameEnd()
}

type marking interface {
	RowMarked(row int) bool
	Mark(row int, on bool)
	ResetMarks()
}

// New builds a scrollable, renameable list with value selected.
func New(items []string, value int, o Opt) *List {
	widget := &List{}

	widget.Init(model{widget})
	rasm.InitBase(widget)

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

	widget.SetValueSilent(float64(value))

	if o.OnChange != nil || o.OnRename != nil {
		cb, ren := o.OnChange, o.OnRename

		rasm.On(widget, rasm.Handlers{
			Change: func(rasm.Widget) {
				if cb != nil {
					cb(int(widget.value))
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

// SetItems cancels any flat-list rename, replaces the labels and silently clamps the selected index.
func (w *List) SetItems(items []string) {
	if w == nil {
		return
	}

	if _, flat := w.model.(model); flat && w.RenameRow >= 0 {
		w.cancelRename()
	}

	w.Items = slices.Clone(items)
	w.value = w.selection(w.value)
	w.Relayout()
	w.Invalidate()
}

// ItemText returns the row label or an empty string outside the list.
func (w *List) ItemText(i int) string {
	if i < 0 || i >= len(w.Items) {
		return ""
	}

	return w.Items[i]
}

// ScalarValue returns the active row index or -1 for no selection.
func (w *List) ScalarValue() float64 {
	return w.value
}

// SetValueSilent selects a row without notifying listeners.
func (w *List) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.value, w.selection(value), false, w.NoUndo)
}

// SetValue notifies listeners when the selected index changes.
func (w *List) SetValue(value float64) {
	rasm.StoreScalar(&w.Base, &w.value, w.selection(value), true, w.NoUndo)
}

// ClearSelection silently removes the active row without changing multiple-selection marks.
func (w *List) ClearSelection() {
	w.Stale()

	if w.value != -1 {
		w.value = -1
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
	return w.marker != nil && w.marker.RowMarked(row)
}

// SetMark sets a selection mark without moving the active row.
func (w *List) SetMark(row int, on bool) {
	w.Stale()

	if w.marker != nil {
		w.marker.Mark(row, on)
	}
}

// ClearMarks removes all selection marks without moving the active row.
func (w *List) ClearMarks() {
	w.Stale()

	if w.marker != nil {
		w.marker.ResetMarks()
	}
}

// ToText returns the label at the current value index.
func (w *List) ToText() (string, bool) {
	return w.ItemText(int(w.value)), true
}

// WidgetInfo exposes the rows as an interactive list box.
func (w *List) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "list", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: a11y.RoleListBox}
}

// Init attaches a model whose row indices stay stable until the next Init unless it supplies RowID(int) a11y.ID.
func (w *List) Init(m rowModel) {
	w.model, w.Hot, w.RenameRow = m, -1, -1
	w.marker, _ = m.(marking)
	w.modelID = nil
}

// RowPad returns the row inset in pixels at the current scale.
func (w *List) RowPad() int {
	return scalar.IRound(0.15 * float32(rasm.RendererOf(w).Unit()))
}

// HoveredIndex returns the hovered row or -1.
func (w *List) HoveredIndex() int {
	return w.Hot
}

// SetRows sets the requested number of rows.
func (w *List) SetRows(rows int) {
	w.Rows = rows
	w.Relayout()
}

// SetScroll sets the first visible row, clamped on the next draw.
func (w *List) SetScroll(first int) {
	w.Scroll = first
	w.Relayout()
	w.Invalidate()
}

// ItemIconAt returns the zero icon for an invalid index.
func (w *List) ItemIconAt(index int) icons.Icon {
	if index < 0 || index >= len(w.ItemIcons) {
		return icons.Icon{}
	}

	return w.ItemIcons[index]
}

// SetIcons copies icons in item order.
func (w *List) SetIcons(value []icons.Icon) {
	w.ItemIcons = slices.Clone(value)
	w.Relayout()
	w.Invalidate()
}

// View reports the first row, visible count and total on axis zero.
func (w *List) View(axis int) (first, vis, total int) {
	if axis == 0 {
		return w.Scroll, w.VisibleRows(), w.model.Count()
	}

	return 0, 1, 1
}

// SetView sets the first row on axis zero without clamping it.
func (w *List) SetView(axis, first int) {
	if axis == 0 {
		w.Scroll = first
	}
}

// Measure reserves eight units of width and room for the requested rows and header.
func (w *List) Measure(rd *rasm.Renderer) (width, height float32) {
	row := float32(w.model.RowH())
	if row <= 0 {
		row = rd.LayoutUnit()
	}

	height = float32(w.Rows)*row + 0.3*rd.LayoutUnit()
	if len(w.Headers) > 0 {
		height += rd.LayoutUnit()
	}

	return 8 * rd.LayoutUnit(), min(height, math.MaxInt32)
}

// Columns computes boundaries for up to 16 columns, giving the first extra width.
func Columns(n, x0, w int) [17]int {
	var xs [17]int

	n = min(n, 16)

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
func (w *List) PointerMove(e *input.Event) int {
	hot := w.RowAt(e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

		return 1
	}

	return 0
}

// Leave clears the hovered row.
func (w *List) Leave() int {
	w.Hot = -1

	return 1
}

// Press dispatches heading clicks and row selection unless a rename is active.
func (w *List) Press(e *input.Event) int {
	if w.Edit != nil {
		return 1
	}

	if w.HeaderHeight() != 0 && e.Y < w.Y+w.Top() { // Handle column headings separately.
		ncols := min(16, len(w.Headers))
		xs := Columns(ncols, w.X+w.RowPad(), w.W-2*w.RowPad()-w.BarWidth())

		for k := range ncols {
			if e.X >= xs[k] && e.X < xs[k+1] {
				rasm.Emit(w, rasm.EvClick, nil, float64(k), 0)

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
func (w *List) Dbl(e *input.Event) int {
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
func (w *List) StepBy(dir int) {
	ops := w.model
	count := ops.Count()

	if count == 0 {
		return
	}

	i := ops.Selected()
	ops.SelectRow(scalar.Clamp(i-dir, 0, count-1))

	if w.SelectionMode() >= 2 { // extended / single: the keyboard moves the selection
		w.marker.ResetMarks()
		w.marker.Mark(ops.Selected(), true)
		rasm.Emit(w, rasm.EvChange, nil, float64(ops.Selected()), 0)
	}

	w.ScrollIntoView()
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *List) Wheel(e *input.Event) int {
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

	ns := scalar.Clamp(w.Scroll-e.Delta, 0, w.maxScroll())
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key handles row navigation and inline editing shortcuts.
func (w *List) Key(e *input.Event) int {
	if w.Edit != nil {
		return textfield.EditKey(&w.Base, w.Edit, e)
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

	if rasm.ValueKey(w, e) {
		return 1
	}

	return 0
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *List) FinishEdit(confirm bool) {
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
		rasm.Emit(w, rasm.EvRename, nil, float64(w.RenameRow), 0)
	}
}

// DrawTree clamps the scroll offset and paints the visible rows.
func (w *List) DrawTree(rd *rasm.Renderer) {
	box := rd.Theme.Box

	if w.Striped {
		box.Inner = rd.Theme.FileBack
	}

	if !w.Enabled() {
		box.Inner[3] /= 2
	}

	rd.Box(rasm.NodeRect(w), w.Corners, &box)

	p, rh, sb, count := w.RowPad(), w.RowHeight(), w.BarWidth(), w.model.Count()

	w.Scroll = scalar.Clamp(w.Scroll, 0, w.maxScroll())

	sel := w.model.Selected()

	rd.ClipPush(w.X+1, w.Y+1, w.W-2, w.H-2)
	w.drawHeaders(rd, w.X+p, w.W-2*p-sb)

	if w.Striped {
		w.drawTreeStripes(rd, rh)
	}

	for i := w.Scroll; i < count; i++ {
		y := w.RowY(i)
		if y >= w.Y+w.H {
			break
		}

		row := rasm.Pixels(w.X+p, y, w.W-2*p-sb, rh)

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
		trackH := w.H - p - top
		vis := w.VisibleRows()
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(w.Y+top) + (float32(trackH)-th)*float32(w.Scroll)/float32(max(1, count-vis))
		c := colors.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(
			float32(w.X+w.W-sb)-float32(p)*0.5,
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
func (w *List) Arrange(rd *rasm.Renderer) {
	count := 2 + max(0, w.H)/w.RowHeight()

	w.labels = text.Recycle(rd, &w.Base, w.labels, count)
}

// RowLabel returns the visible row's child, with -1 reserved for the header.
func (w *List) RowLabel(row int) *text.Text {
	if row < 0 {
		return w.labels[0]
	}

	return w.labels[1+row-w.Scroll]
}

// CursorAt requests a text cursor during inline renaming.
func (w *List) CursorAt(x, y int) int {
	if w.Edit != nil {
		return input.CursorText
	}

	return input.CursorDefault
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (w *List) SetNoScrollbar(on bool) {
	w.Stale()

	if w.NoScrollbar == on {
		return
	}

	w.NoScrollbar = on

	w.Relayout()
	w.Invalidate()
}

// SetHeaders replaces the column headings and reserves a header row when nonempty.
func (w *List) SetHeaders(headers []string) {
	w.Headers = append([]string(nil), headers...)
	w.Relayout()
	w.Invalidate()
}

// SelectionMode reports the row selection policy; tables always use a single active row.
func (w *List) SelectionMode() int {
	if w.marker == nil {
		return 0
	}

	return w.SelMode
}

// SetSelMode updates the row selection policy without changing marks.
func (w *List) SetSelMode(mode int) {
	w.Stale()

	w.SelMode = mode

	w.Invalidate()
}

// A11yItem exposes a visible row with the role of its data view.
func (w *List) A11yItem(i int, r *a11y.Node) bool {
	ops := w.model
	row := w.Scroll + i

	if i < 0 || i >= w.VisibleRows() || row < 0 || row >= ops.Count() {
		return false
	}

	switch w.Meta.A11yRole {
	case a11y.RoleTree:
		r.Role = a11y.RoleTreeItem
	case a11y.RoleTable:
		r.Role = a11y.RoleRow
	default:
		r.Role = a11y.RoleListBoxOption
	}

	if ids, ok := ops.(interface{ RowID(row int) a11y.ID }); ok {
		r.ID = ids.RowID(row)
	} else {
		if w.modelID == nil {
			w.modelID = new(byte)
		}

		r.ID = a11y.ItemID(w.modelID, row)
	}

	r.Name = ops.Text(row)
	r.Flags = a11y.Selectable | a11y.Clickable

	if w.selectedRow(row, ops.Selected()) {
		r.Flags |= a11y.Selected
	}

	r.X = float32(w.X)
	r.Y = float32(w.RowY(row))
	r.W = float32(w.W - w.BarWidth())
	r.H = float32(w.RowHeight())

	return true
}

// A11yDo selects a row relative to the first visible row on an accessibility click.
func (w *List) A11yDo(item, action int) int {
	if item < 0 || item >= w.VisibleRows() || action != a11y.Click {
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
func (w *List) RowHeight() int {
	h := w.model.RowH()
	if h > 0 {
		return h
	}

	return rasm.RendererOf(w).Unit()
}

// HeaderHeight returns the space reserved for column labels.
func (w *List) HeaderHeight() int {
	if len(w.Headers) > 0 {
		return rasm.RendererOf(w).Unit()
	}

	return 0
}

// Top returns the first row offset from the top of the view.
func (w *List) Top() int {
	return w.RowPad() + w.HeaderHeight()
}

// VisibleRows returns the number of full rows in the viewport.
func (w *List) VisibleRows() int {
	return max(1, (w.H-w.RowPad()-w.Top())/w.RowHeight())
}

// RowAt returns the index at a screen coordinate or -1.
func (w *List) RowAt(y int) int {
	if y < w.Y+w.Top() {
		return -1
	}

	i := (y-w.Y-w.Top())/w.RowHeight() + w.Scroll
	if i >= 0 && i < w.model.Count() {
		return i
	}

	return -1
}

// RowY returns the top of the row in screen coordinates.
func (w *List) RowY(row int) int {
	return w.Y + w.Top() + (row-w.Scroll)*w.RowHeight()
}

// BarWidth returns the width reserved for the scrollbar.
func (w *List) BarWidth() int {
	if w.NoScrollbar {
		return 0
	}

	if w.model.Count() > w.VisibleRows() {
		return scalar.IRound(0.3 * float32(rasm.RendererOf(w).Unit()))
	}

	return 0
}

// ScrollIntoView reveals the selected row if it exists.
func (w *List) ScrollIntoView() {
	if m, ok := w.model.(interface{ SelectedRowAndCount() (int, int) }); ok {
		w.scrollToRow(m.SelectedRowAndCount())

		return
	}

	w.ScrollRowIntoView(w.model.Selected())
}

// ScrollRowIntoView reveals a row without changing the selection and ignores out-of-range indices.
func (w *List) ScrollRowIntoView(i int) {
	if i >= 0 {
		w.scrollToRow(i, w.model.Count())
	}
}

// BeginRename opens a row editor unless the view disables renaming.
func (w *List) BeginRename(row int) {
	ops, ok := w.model.(renaming)
	if !ok || w.NoRename || row < 0 || row >= w.model.Count() {
		return
	}

	w.RenameRow = row

	edit := textfield.BeginEdit(w, ops.RenameBegin(row), true)

	if edit == nil {
		if w.Edit == nil {
			w.RenameRow = -1

			ops.RenameEnd()
		}

		return
	}

	if _, flat := ops.(model); flat && w.RenameRow < 0 {
		w.cancelRename()

		return
	}

	w.Edit = edit
}

// ActiveEdit returns the current rename editor.
func (w *List) ActiveEdit() *editing.Editor {
	return w.Edit
}

// ClearEdit drops the rename buffer on completion or detachment.
func (w *List) ClearEdit() {
	w.Edit = nil

	if _, flat := w.model.(model); flat {
		w.RenameRow = -1
	}
}

// Ime exposes composition during a rename.
func (w *List) Ime() *editing.Composition {
	if w.Edit == nil {
		return nil
	}

	return &w.Edit.Ime
}

// DeleteSelection removes the selected part of the row label before composition.
func (w *List) DeleteSelection() bool {
	return w.Edit != nil && w.Edit.DeleteSelection()
}

// DeleteSurrounding removes text around the caret during a rename.
func (w *List) DeleteSurrounding(before, after int) bool {
	return textfield.DeleteSurrounding(&w.Base, w.Edit, before, after)
}

func (w *List) cancelRename() {
	if ctx := w.Ctx(); ctx != nil && ctx.Focus == &w.Base {
		ctx.EndEdit(false)
	}

	w.ClearEdit()
}

func (w *List) scrollToRow(i, count int) {
	if i < 0 || i >= count {
		return
	}

	vis := w.VisibleRows()

	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, count-vis))

	if i < w.Scroll {
		w.Scroll = i
	} else if i >= w.Scroll+vis {
		w.Scroll = i - vis + 1
	}

	w.Invalidate()
}

func (w *List) maxScroll() int {
	return max(0, w.model.Count()-w.VisibleRows())
}

func (w *List) drawHeaders(rd *rasm.Renderer, x0, width int) {
	hh := w.HeaderHeight()

	if hh == 0 {
		return
	}

	h, ok := w.model.(interface {
		DrawHeader(rd *rasm.Renderer, bounds image.Rectangle)
	})
	if ok {
		h.DrawHeader(rd, rasm.Pixels(x0, w.Y+w.RowPad(), width, hh))

		return
	}

	ncols := min(16, len(w.Headers))
	xs := Columns(ncols, x0, width)
	line := colors.RGBAAlpha(rd.Theme.Text, 0.12)
	y := w.Y + w.RowPad()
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

func (w *List) rowState(row, sel int) int {
	st := 0

	if w.selectedRow(row, sel) {
		st |= rasm.STSelect
	}

	if row == w.Hot && w.Hovered() {
		st |= rasm.STHover
	}

	if !w.Enabled() {
		st |= rasm.STDisabled
	}

	return st
}

func (w *List) selection(value float64) float64 {
	if math.IsNaN(value) {
		return -1
	}

	return scalar.Clamp(math.Round(value), -1, float64(len(w.Items)-1))
}

func (w *List) selectedRow(row, sel int) bool {
	if w.SelectionMode() != 0 {
		return w.marker.RowMarked(row)
	}

	return row == sel
}

// clickSelect applies browse, multiple or extended selection rules.
func (w *List) clickSelect(row int, e *input.Event) {
	ops := w.model
	selMode := w.SelectionMode()

	if selMode == 0 {
		ops.SelectRow(row)

		return
	}

	active := ops.Selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		w.marker.ResetMarks()
		w.marker.Mark(row, true)
	case selMode == 1 || e.Ctrl():
		w.marker.Mark(row, !w.marker.RowMarked(row))
	case e.Shift() && active >= 0:
		w.marker.ResetMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			w.marker.Mark(r, true)
		}
	default:
		w.marker.ResetMarks()
		w.marker.Mark(row, true)
	}

	if !e.Shift() {
		ops.SelectRow(row) // the active row (Shift keeps the anchor)
	}

	w.Invalidate()
	rasm.Emit(w, rasm.EvChange, nil, float64(row), 0)
}

// Alternating row colors continue below the last item.
func (w *List) drawTreeStripes(rd *rasm.Renderer, rh int) {
	color := colors.RGBA(rd.Theme.FileRowAlternate)

	start := w.RowY(w.Scroll | 1)
	for y := start; y < w.Y+w.H; y += 2 * rh {
		rd.FillF(float32(w.X), float32(y), float32(w.W), float32(rh), color)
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

type model struct{ List *List }

func (m model) Count() int {
	w := m.List

	return len(w.Items)
}

func (m model) RowID(row int) a11y.ID {
	return a11y.ItemID(&m.List.Items[0], row)
}

func (m model) Text(row int) string {
	w := m.List

	return w.ItemText(row)
}

func (m model) Selected() int {
	return int(m.List.value)
}

func (m model) SelectRow(row int) {
	w := m.List
	w.SetValue(float64(row))
}

func (m model) Rename(row int, name string) bool {
	w := m.List
	if row < 0 || row >= len(w.Items) {
		return false
	}

	w.Items[row] = name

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

func (m model) RenameBegin(row int) string {
	return m.Text(row)
}

func (model) RenameEnd() {}
