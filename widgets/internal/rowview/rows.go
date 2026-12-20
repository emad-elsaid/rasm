// SPDX-License-Identifier: GPL-3.0-or-later

// Package rowview shares row layout, selection and editing across data views.
package rowview

import (
	"math"

	"github.com/emad-elsaid/rasm"
)

// State handles row geometry, input and drawing for a list or tree.
type State struct {
	model       Model
	NoScrollbar bool
	rasm.Base
	rasm.HoverIndex
	rasm.Editing
	rasm.RowCount
	rasm.VerticalScroll
	rasm.IconItems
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
	RenameBegin(row int)
	Rename(row int, text string) bool
	RenameEnd()
	PressRow(row int, e *rasm.InputEvent) bool
	RowH() int
	DrawRow(rd *rasm.Renderer, row int, r rasm.Rect, color [4]uint8)
	RowMarked(row int) bool
	Mark(row int, on bool)
	ResetMarks()
}

// New attaches a row model with no active rename.
func New(m Model) State {
	return State{model: m, RenameRow: -1}
}

// Pad returns the inset in pixels for the given renderer scale.
func Pad(nodes ...rasm.Widget) int {
	if len(nodes) == 0 {
		return rasm.IRound(0.15 * float32(rasm.NewRenderer().Unit()))
	}

	return rasm.IRound(0.15 * float32(rasm.RendererOf(nodes[0]).Unit()))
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
func (w *State) Measure(rd *rasm.Renderer) (int, int) {
	total := min(int64(w.Rows)*int64(w.RowHeight())+int64(2*Pad(w)+w.HeaderHeight()), math.MaxInt32)

	return 8 * rd.Unit(), int(total)
}

// Columns computes column boundaries, giving the first column extra width.
func Columns(n, x0, w int) [17]int {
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
func (w *State) PointerMove(e *rasm.InputEvent) int {
	hot := w.RowAt(e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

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
func (w *State) Press(e *rasm.InputEvent) int {
	if w.Edit != nil {
		return 1
	}
	if w.HeaderHeight() != 0 && e.Y < w.Y+w.Top() { // Handle column headings separately.
		ncols := min(16, len(w.Headers))
		xs := Columns(ncols, w.X+Pad(w), w.W-2*Pad(w)-w.BarWidth())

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
func (w *State) Dbl(e *rasm.InputEvent) int {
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
	ops.SelectRow(rasm.ClampI(i-dir, 0, count-1))
	if w.SelectionMode() >= 2 { // extended / single: the keyboard moves the selection
		ops.ResetMarks()
		ops.Mark(ops.Selected(), true)
		rasm.Emit(w, rasm.EvChange, nil, float64(ops.Selected()), 0)
	}
	w.ScrollIntoView()
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *State) Wheel(e *rasm.InputEvent) int {
	if rasm.EvShift(e) {
		return 0
	}
	if rasm.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		w.StepBy(dir)

		return 1
	}
	ns := rasm.ClampI(w.Scroll-e.Delta, 0, w.maxScroll())
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key handles row navigation and inline editing shortcuts.
func (w *State) Key(e *rasm.InputEvent) int {
	if w.Edit != nil {
		return rasm.EditKey(w, e)
	}
	ops := w.model
	if rasm.KeysymIs(e.Keysym, "Up") || rasm.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if rasm.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}
		w.StepBy(dir)

		return 1
	}
	if (rasm.KeysymIs(e.Keysym, "Home") || rasm.KeysymIs(e.Keysym, "End")) && ops.Count() != 0 {
		row := ops.Count() - 1
		if rasm.KeysymIs(e.Keysym, "Home") {
			row = 0
		}
		ops.SelectRow(row)
		w.ScrollIntoView()

		return 1
	}
	if rasm.KeysymIs(e.Keysym, "F2") && ops.Selected() >= 0 {
		w.BeginRename(ops.Selected())

		return 1
	}
	if rasm.ValueKey(w, e) {
		return 1
	}

	return 0
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *State) FinishEdit(confirm bool) {
	ops := w.model
	renamed := false
	if confirm && w.Edit != nil && w.Edit.Text != "" {
		renamed = ops.Rename(w.RenameRow, w.Edit.Text)
	}
	ops.RenameEnd() // release the retained target before the event
	if renamed {
		rasm.Emit(w, rasm.EvRename, nil, float64(w.RenameRow), 0)
	}
}

// Draw clamps the scroll offset and paints the visible rows.
func (w *State) Draw(rd *rasm.Renderer) {
	ops := w.model
	r := rasm.NodeRect(w)
	box := rd.Theme.Box
	if w.Meta.A11yRole == rasm.RoleTree || w.Meta.A11yRole == rasm.RoleTable {
		box.Inner = rd.Theme.FileBack
	}
	if !w.Enabled() {
		box.Inner[3] /= 2
	}
	br := r
	rd.WidgetBox(&box, br, w.Corners, nil)
	p, rh, sb, count := Pad(w), w.RowHeight(), w.BarWidth(), ops.Count()
	w.Scroll = rasm.ClampI(w.Scroll, 0, w.maxScroll())
	sel := ops.Selected()
	rd.ClipPush(w.X+1, w.Y+1, w.W-2, w.H-2)
	w.drawHeaders(rd, w.X+p, w.W-2*p-sb)
	if w.Meta.A11yRole == rasm.RoleTree || w.Meta.A11yRole == rasm.RoleTable {
		w.drawTreeStripes(rd, rh)
	}

	for i := w.Scroll; i < count; i++ {
		y := w.RowY(i)
		if y >= w.Y+w.H {
			break
		}
		row := rasm.R(w.X+p, y, w.W-2*p-sb, rh)
		st := 0
		if w.selectedRow(i, sel) {
			st |= rasm.STSelect
		}
		if i == w.Hot && w.Hovered() {
			st |= rasm.STHover
		}
		style := rasm.WidgetState(&rd.Theme.ListItem, st&rasm.STSelect)
		rd.WidgetListItemBut(&style, row, st)
		if w.Edit != nil && i == w.RenameRow {
			rd.TeDraw(w.Edit, &row, rd.Theme.ListItem.Text)
		} else {
			tc := rd.Theme.ListItem.Text
			if st&rasm.STSelect != 0 {
				tc = rd.Theme.ListItem.TextSel
			}
			if !w.Enabled() {
				tc[3] /= 2
			}
			ops.DrawRow(rd, i, row, tc)
		}
	}
	rd.ClipPop()
	if sb != 0 { // thin scrollbar
		top := w.Top()
		trackH := w.H - p - top
		vis := w.VisibleRows()
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(w.Y+top) + (float32(trackH)-th)*float32(w.Scroll)/float32(max(1, count-vis))
		c := rasm.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(float32(w.X+w.W-sb)-float32(p)*0.5, ty, float32(sb)*0.6, th, float32(sb)*0.3, rasm.CnrAll, c)
	}
}

// CursorAt requests a text cursor during inline renaming.
func (w *State) CursorAt(x, y int) int {
	if w.Edit != nil {
		return rasm.CursorText
	}

	return rasm.CursorDefault
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (w *State) SetNoScrollbar(on bool) {
	w.Stale()
	if w.NoScrollbar == on {
		return
	}
	w.NoScrollbar = on
	w.Relayout()
	w.Invalidate()
}

// SetHeaders replaces the column headings and reserves a header row when nonempty.
func (w *State) SetHeaders(headers []string) {
	w.Stale()
	w.Headers = append([]string(nil), headers...)
	w.Relayout()
	w.Invalidate()
}

// SelectionMode reports the row selection policy; tables always use a single active row.
func (w *State) SelectionMode() int {
	if w.Meta.A11yRole == rasm.RoleTable {
		return 0
	}

	return w.SelMode
}

// SetSelMode updates the row selection policy without changing marks.
func (w *State) SetSelMode(mode int) {
	w.Stale()
	w.SelMode = mode
	w.Invalidate()
}

// A11yItem exposes a visible row with the role of its data view.
func (w *State) A11yItem(i int, r *rasm.A11yNode) bool {
	ops := w.model
	row := w.Scroll + i
	if i < 0 || i >= w.VisibleRows() || row < 0 || row >= ops.Count() {
		return false
	}

	switch w.Meta.A11yRole {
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
	r.X = float32(w.X)
	r.Y = float32(w.RowY(row))
	r.W = float32(w.W - w.BarWidth())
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
	w.clickSelect(row, &rasm.InputEvent{})

	return 1
}

// RowHeight returns the configured row height or one widget unit by default.
func (w *State) RowHeight() int {
	h := w.model.RowH()
	if h > 0 {
		return h
	}

	return rasm.RendererOf(w).Unit()
}

// HeaderHeight returns the space reserved for column labels.
func (w *State) HeaderHeight() int {
	if len(w.Headers) > 0 {
		return rasm.RendererOf(w).Unit()
	}

	return 0
}

// Top returns the first row offset from the top of the view.
func (w *State) Top() int {
	return Pad(w) + w.HeaderHeight()
}

// VisibleRows returns the number of full rows in the viewport.
func (w *State) VisibleRows() int {
	return max(1, (w.H-Pad(w)-w.Top())/w.RowHeight())
}

// RowAt returns the index at a screen coordinate or -1.
func (w *State) RowAt(y int) int {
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
func (w *State) RowY(row int) int {
	return w.Y + w.Top() + (row-w.Scroll)*w.RowHeight()
}

// BarWidth returns the width reserved for the scrollbar.
func (w *State) BarWidth() int {
	if w.NoScrollbar {
		return 0
	}
	if w.model.Count() > w.VisibleRows() {
		return rasm.IRound(0.3 * float32(rasm.RendererOf(w).Unit()))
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
	w.Invalidate()
}

// BeginRename opens a row editor unless the view disables renaming.
func (w *State) BeginRename(row int) {
	if w.NoRename {
		return
	}
	ops := w.model
	w.RenameRow = row
	ops.RenameBegin(row)
	rasm.BeginEdit(w, ops.Text(row), true)
}

func (w *State) maxScroll() int {
	return max(0, w.model.Count()-w.VisibleRows())
}

func (w *State) drawHeaders(rd *rasm.Renderer, x0, width int) {
	hh := w.HeaderHeight()
	if hh == 0 {
		return
	}
	if h, ok := w.model.(interface {
		DrawHeader(*rasm.Renderer, rasm.Rect)
	}); ok {
		h.DrawHeader(rd, rasm.R(x0, w.Y+Pad(w), width, hh))

		return
	}
	ncols := min(16, len(w.Headers))
	xs := Columns(ncols, x0, width)
	line := rasm.RGBAAlpha(rd.Theme.Text, 0.12)
	y := w.Y + Pad(w)
	rd.FillF(float32(x0), float32(y+hh-1), float32(width), 1, line)
	tc := rd.Theme.Text
	tc[3] = 170

	for k := range ncols {
		r := rasm.R(xs[k], y, xs[k+1]-xs[k], hh)
		rd.TextIn(r, w.Headers[k], tc, rasm.AlignLeft, false)
		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func (w *State) selectedRow(row, sel int) bool {
	if w.SelectionMode() != 0 {
		return w.model.RowMarked(row)
	}

	return row == sel
}

// clickSelect applies browse, multiple or extended selection rules.
func (w *State) clickSelect(row int, e *rasm.InputEvent) {
	ops := w.model
	selMode := w.SelectionMode()
	if selMode == 0 {
		ops.SelectRow(row)

		return
	}

	active := ops.Selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		ops.ResetMarks()
		ops.Mark(row, true)
	case selMode == 1 || rasm.EvCtrl(e):
		ops.Mark(row, !ops.RowMarked(row))
	case rasm.EvShift(e) && active >= 0:
		ops.ResetMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			ops.Mark(r, true)
		}
	default:
		ops.ResetMarks()
		ops.Mark(row, true)
	}
	if !rasm.EvShift(e) {
		ops.SelectRow(row) // the active row (Shift keeps the anchor)
	}
	w.Invalidate()
	rasm.Emit(w, rasm.EvChange, nil, float64(row), 0)
}

// Alternating row colors continue below the last item.
func (w *State) drawTreeStripes(rd *rasm.Renderer, rh int) {
	color := rasm.RGBA(rd.Theme.FileRowAlternate)

	start := w.RowY(w.Scroll | 1)
	for y := start; y < w.Y+w.H; y += 2 * rh {
		rd.FillF(float32(w.X), float32(y), float32(w.W), float32(rh), color)
	}
}
