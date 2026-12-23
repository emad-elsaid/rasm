// SPDX-License-Identifier: GPL-3.0-or-later

// Package table displays typed rows with sortable, resizable columns.
package table

import (
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/widgets/list"
)

// Table keeps a filtered permutation of source indices and paints only visible rows.
type Table[T any] struct {
	rasm.Base
	list.State
	columns               []Column[T]
	data                  []T
	order                 []int
	filter                func(T) bool
	selected, sortBy      int
	descending            bool
	edges                 []int
	divider               int
	startLeft, startRight float64
}

// New copies columns and borrows data until SetData; each column needs a Text function.
func New[T any](columns []Column[T], data []T, o Opt) *Table[T] {
	w := &Table[T]{columns: slices.Clone(columns), sortBy: -1, selected: -1, edges: make([]int, len(columns)+1)}

	w.Init(model[T]{w})
	rasm.InitBase(w, &w.HoverIndex, &w.RowCount, &w.VerticalScroll, &w.IconItems)
	o.Apply(w)

	w.NoRename = true

	if o.Rows <= 0 {
		o.Rows = 8
	}

	w.SetRows(o.Rows)

	for j, c := range columns {
		if c.Weight <= 0 {
			w.columns[j].Weight = 1
		}

		w.Headers = append(w.Headers, c.Title)
	}

	if o.OnChange != nil {
		rasm.On(w, rasm.Handlers{ChangeArgs: func(_ rasm.Widget, a, _ float64) { o.OnChange(int(a)) }})
	}

	w.SetData(data)

	return w
}

// WidgetInfo identifies an interactive table to accessibility clients.
func (*Table[T]) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "table", Flags: rasm.ClsInteractive, A11yRole: rasm.RoleTable}
}

// SetData replaces the borrowed rows and clears selection, keeping the filter and sort.
func (w *Table[T]) SetData(data []T) {
	w.Stale()

	w.data = data
	w.selected = -1
	w.refresh()
}

// SetFilter keeps matching rows; nil restores all rows.
func (w *Table[T]) SetFilter(keep func(T) bool) {
	w.Stale()

	w.filter = keep
	w.Scroll = 0
	w.refresh()
}

// SortBy sorts stably by column, or restores source order for -1.
func (w *Table[T]) SortBy(column int, descending bool) {
	if column < -1 || column >= len(w.columns) {
		return
	}

	w.Stale()

	w.sortBy, w.descending = column, descending
	w.Scroll = 0
	w.refresh()
}

// Len returns the number of rows matching the filter.
func (w *Table[T]) Len() int {
	return len(w.order)
}

// Row returns a record by its zero-based position in the sorted, filtered view.
func (w *Table[T]) Row(index int) T {
	return w.data[w.order[index]]
}

// Selected returns the selected source index or -1.
func (w *Table[T]) Selected() int {
	if w.selected < 0 {
		return -1
	}

	return w.order[w.selected]
}

// SetHeaders replaces column titles; an empty slice hides the header without hiding data.
func (w *Table[T]) SetHeaders(titles []string) {
	if len(titles) == 0 {
		w.State.SetHeaders(nil)

		return
	}

	headers := make([]string, len(w.columns))
	for j := range w.columns {
		if j < len(titles) {
			w.columns[j].Title = titles[j]
		}

		headers[j] = w.columns[j].Title
	}

	w.State.SetHeaders(headers)
}

// Draw aligns the header and visible cells to the same column boundaries.
func (w *Table[T]) Draw(rd *rasm.Renderer) {
	w.layout()
	w.State.Draw(rd)
}

// Select silently selects a source index, clearing selection for hidden or missing rows.
func (w *Table[T]) Select(index int) {
	w.Stale()

	row := -1
	if index >= 0 {
		row = slices.Index(w.order, index)
	}

	if w.selected != row {
		w.selected = row
		w.Invalidate()
	}
}

// Press sorts a header, starts a divider drag or selects a body row.
func (w *Table[T]) Press(e *rasm.InputEvent) int {
	w.divider = 0
	if w.HeaderHeight() == 0 || e.Y >= w.Y+w.Top() {
		return w.State.Press(e)
	}

	col, d := w.headerAt(e.X)
	if d > 0 {
		w.divider = d
		w.startLeft, w.startRight = w.columns[d-1].Weight, w.columns[d].Weight
	} else if col >= 0 {
		desc := w.columns[col].Descending
		if col == w.sortBy {
			desc = !w.descending
		}

		w.SortBy(col, desc)
	}

	return 1
}

// Dbl treats rapid header clicks as separate sorts and keeps cells read-only.
func (w *Table[T]) Dbl(e *rasm.InputEvent) int {
	return w.Press(e)
}

// Drag redistributes the adjacent columns' width without moving other dividers.
func (w *Table[T]) Drag(e *rasm.InputEvent) int {
	d := w.divider
	if d == 0 {
		return 0
	}

	span := max(1, w.edges[d+1]-w.edges[d-1])
	total := w.startLeft + w.startRight
	minimum := min(0.5, float64(2*rasm.RendererOf(w).Unit())/float64(span))
	f := max(minimum, min(1-minimum, w.startLeft/total+float64(e.Dx)/float64(span)))

	w.columns[d-1].Weight, w.columns[d].Weight = f*total, (1-f)*total
	w.Invalidate()

	return 1
}

// Release finishes a column resize.
func (w *Table[T]) Release(*rasm.InputEvent) int {
	w.divider = 0

	return 1
}

// Cancel restores the widths from the start of a drag.
func (w *Table[T]) Cancel() {
	if d := w.divider; d > 0 {
		w.columns[d-1].Weight, w.columns[d].Weight = w.startLeft, w.startRight
		w.divider = 0
		w.Invalidate()
	}
}

// CursorAt distinguishes sortable headings from draggable column boundaries.
func (w *Table[T]) CursorAt(x, y int) int {
	if w.divider > 0 {
		return rasm.CursorEW
	}

	if w.HeaderHeight() != 0 && y < w.Y+w.Top() {
		col, d := w.headerAt(x)
		if d > 0 {
			return rasm.CursorEW
		}

		if col >= 0 {
			return rasm.CursorHand
		}
	}

	return rasm.CursorDefault
}

func (w *Table[T]) refresh() {
	selected := w.Selected()

	w.order = w.order[:0]
	for j, v := range w.data {
		if w.filter == nil || w.filter(v) {
			w.order = append(w.order, j)
		}
	}

	if w.sortBy >= 0 {
		col := w.columns[w.sortBy]
		slices.SortStableFunc(w.order, func(a, b int) int {
			if w.descending {
				a, b = b, a
			}

			if col.Compare != nil {
				return col.Compare(w.data[a], w.data[b])
			}

			return strings.Compare(col.Text(w.data[a]), col.Text(w.data[b]))
		})
	}

	w.Select(selected)

	w.Scroll = core.ClampI(w.Scroll, 0, max(0, w.Len()-w.VisibleRows()))
	w.Invalidate()
}

func (w *Table[T]) headerAt(x int) (int, int) {
	pad := list.Pad(w)
	w.layout()

	for j := 1; j < len(w.columns); j++ {
		if core.AbsInt(x-w.edges[j]) <= max(3, pad) {
			return -1, j
		}
	}

	for j := range w.columns {
		if x >= w.edges[j] && x < w.edges[j+1] {
			return j, 0
		}
	}

	return -1, 0
}

func (w *Table[T]) layout() {
	pad := list.Pad(w)
	x, width := w.X+pad, w.W-2*pad-w.BarWidth()

	var total, used float64

	for _, c := range w.columns {
		total += c.Weight
	}

	w.edges[0] = x
	for j, c := range w.columns {
		used += c.Weight

		w.edges[j+1] = x + int(float64(max(0, width))*used/total+0.5)
	}
}

type model[T any] struct{ table *Table[T] }

func (m model[T]) Count() int {
	return m.table.Len()
}

func (m model[T]) Selected() int {
	return m.table.selected
}

func (m model[T]) SelectRow(row int) {
	w := m.table
	if row < 0 || row >= w.Len() || w.selected == row {
		return
	}

	w.selected = row
	w.Invalidate()
	rasm.Emit(w, rasm.EvChange, nil, float64(w.Selected()), 0)
}

func (m model[T]) Text(row int) string {
	w := m.table

	var text strings.Builder

	for j, c := range w.columns {
		if j > 0 {
			text.WriteString(", ")
		}

		text.WriteString(c.Title + ": " + c.Text(w.Row(row)))
	}

	return text.String()
}

func (m model[T]) DrawHeader(rd *rasm.Renderer, r rasm.Rect) {
	w := m.table
	line := rasm.RGBAAlpha(rd.Theme.Text, 0.18)
	rd.FillF(float32(r.Xmin), float32(r.Ymax-1), float32(r.W()), 1, line)

	for j, c := range w.columns {
		cell := rasm.R(w.edges[j], r.Ymin, w.edges[j+1]-w.edges[j], r.H())
		if j > 0 {
			rd.FillF(float32(cell.Xmin), float32(cell.Ymin+2), 1, float32(cell.H()-4), line)
		}

		title := c.Title

		if j == w.sortBy {
			if w.descending {
				title += " ↓"
			} else {
				title += " ↑"
			}
		}

		rd.TextInPad(cell, title, rd.Theme.Text, c.Align, j == w.sortBy, rd.Pad())
	}
}

func (m model[T]) DrawRow(rd *rasm.Renderer, row int, r rasm.Rect, color [4]uint8) {
	w := m.table

	record := w.Row(row)
	for j, c := range w.columns {
		cell := rasm.R(w.edges[j], r.Ymin, w.edges[j+1]-w.edges[j], r.H())
		rd.TextInPad(cell, c.Text(record), color, c.Align, false, rd.Pad())
	}
}

func (model[T]) RowH() int {
	return 0
}

func (model[T]) PressRow(int, *rasm.InputEvent) bool {
	return false
}

func (model[T]) RenameBegin(int) {}

func (model[T]) RenameEnd() {}

func (model[T]) Rename(int, string) bool {
	return false
}

func (model[T]) RowMarked(int) bool {
	return false
}

func (model[T]) Mark(int, bool) {}

func (model[T]) ResetMarks() {}
