// SPDX-License-Identifier: GPL-3.0-or-later

// Package table displays typed rows with sortable, resizable columns.
package table

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rows"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Table keeps a filtered permutation of source indices and paints only visible rows.
type Table[T any] struct {
	rasm.Base
	rows.Viewport

	OnChange              func(index int)
	Columns               []Column[T]
	Data                  []T
	dataID                *byte
	order                 []int
	filter                func(T) bool
	selected, sortBy      int
	descending            bool
	edges                 []int
	divider               int
	startLeft, startRight float64
}

type model[T any] struct{ table *Table[T] }

// Column formats one field; sorting defaults to lexical order of the displayed text.
type Column[T any] struct {
	Title      string
	Text       func(T) string
	Compare    func(a, b T) int
	Align      int
	Weight     float64
	Descending bool
}

// Init copies columns and borrows Data until SetData.
func (w *Table[T]) Init() {
	if w.Widget() != nil {
		return
	}

	w.Columns = slices.Clone(w.Columns)
	w.sortBy, w.selected = -1, -1
	w.edges = make([]int, len(w.Columns)+1)
	rows.Bind(&w.Viewport, w, model[T]{w})

	w.Striped = true
	if w.Rows <= 0 {
		w.Rows = 8
	}

	for j, c := range w.Columns {
		if c.Text == nil {
			panic("table: missing column Text")
		}

		if c.Weight <= 0 {
			w.Columns[j].Weight = 1
		}

		w.Headers = append(w.Headers, c.Title)
	}

	rasm.On(w, rasm.Handlers{ChangeArgs: func(_ rasm.Widget, a, _ float64) {
		if w.OnChange != nil {
			w.OnChange(int(a))
		}
	}})
	w.SetData(w.Data)
}

// Metadata identifies an interactive table to accessibility clients.
func (*Table[T]) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "table", Flags: rasm.ClsInteractive, A11yRole: a11y.RoleTable}
}

// ToText leaves the clipboard unchanged for rows with multiple cells.
func (*Table[T]) ToText() (string, bool) {
	return "", false
}

// SetData replaces the borrowed rows and clears selection, keeping the filter and sort.
func (w *Table[T]) SetData(data []T) {
	w.Stale()

	w.Data = data
	w.dataID = new(byte)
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
	if column < -1 || column >= len(w.Columns) {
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
	return w.Data[w.order[index]]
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
		w.Viewport.SetHeaders(nil)

		return
	}

	headers := make([]string, len(w.Columns))
	for j := range w.Columns {
		if j < len(titles) {
			w.Columns[j].Title = titles[j]
		}

		headers[j] = w.Columns[j].Title
	}

	w.Viewport.SetHeaders(headers)
}

// Placed aligns the header and visible cells after scrollbar visibility is known.
func (w *Table[T]) Placed(rd *rasm.Renderer) {
	w.Viewport.Placed(rd)
	w.layout()
}

// Select silently selects a source index, clearing selection for hidden or missing rows.
func (w *Table[T]) Select(index int) {
	w.Stale()

	row := -1
	if index >= 0 {
		row = slices.Index(w.order, index)
	}

	w.SetValueSilent(row)
}

// Press sorts a header, starts a divider drag or selects a body row.
func (w *Table[T]) Press(e *input.Event) int {
	w.divider = 0
	if w.HeaderHeight() == 0 || e.Y >= w.Box().Y+w.Top() {
		return w.Viewport.Press(e)
	}

	col, d := w.headerAt(e.X)
	if d > 0 {
		w.divider = d
		w.startLeft, w.startRight = w.Columns[d-1].Weight, w.Columns[d].Weight
	} else if col >= 0 {
		desc := w.Columns[col].Descending
		if col == w.sortBy {
			desc = !w.descending
		}

		w.SortBy(col, desc)
	}

	return 1
}

// Dbl treats rapid header clicks as separate sorts and keeps cells read-only.
func (w *Table[T]) Dbl(e *input.Event) int {
	return w.Press(e)
}

// Drag redistributes the adjacent columns' width without moving other dividers.
func (w *Table[T]) Drag(e *input.Event) int {
	d := w.divider
	if d == 0 {
		return 0
	}

	span := max(1, w.edges[d+1]-w.edges[d-1])
	total := w.startLeft + w.startRight
	minimum := min(0.5, float64(2*rasm.RendererOf(w).Unit())/float64(span))
	f := max(minimum, min(1-minimum, w.startLeft/total+float64(e.Dx)/float64(span)))

	w.Columns[d-1].Weight, w.Columns[d].Weight = f*total, (1-f)*total
	w.layout()
	w.Invalidate()

	return 1
}

// Release finishes a column resize.
func (w *Table[T]) Release(*input.Event) int {
	w.divider = 0

	return 1
}

// Cancel restores the widths from the start of a drag.
func (w *Table[T]) Cancel() {
	if d := w.divider; d > 0 {
		w.Columns[d-1].Weight, w.Columns[d].Weight = w.startLeft, w.startRight
		w.divider = 0
		w.layout()
		w.Invalidate()
	}
}

// CursorAt distinguishes sortable headings from draggable column boundaries.
func (w *Table[T]) CursorAt(x, y int) int {
	if w.divider > 0 {
		return input.CursorEW
	}

	if w.HeaderHeight() != 0 && y < w.Box().Y+w.Top() {
		col, d := w.headerAt(x)
		if d > 0 {
			return input.CursorEW
		}

		if col >= 0 {
			return input.CursorHand
		}
	}

	return input.CursorDefault
}

func (w *Table[T]) refresh() {
	selected := w.Selected()

	w.order = w.order[:0]
	for j, v := range w.Data {
		if w.filter == nil || w.filter(v) {
			w.order = append(w.order, j)
		}
	}

	if w.sortBy >= 0 && len(w.order) > 1 {
		w.sortRows(w.Columns[w.sortBy])
	}

	w.Select(selected)

	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, w.Len()-w.VisibleRows()))
	w.layout()
	w.Invalidate()
}

func (w *Table[T]) sortRows(col Column[T]) {
	if col.Compare != nil {
		slices.SortStableFunc(w.order, func(a, b int) int {
			if w.descending {
				a, b = b, a
			}

			return col.Compare(w.Data[a], w.Data[b])
		})

		return
	}

	type key struct {
		text   string
		source int
	}

	keys := make([]key, len(w.order))
	for i, source := range w.order {
		keys[i] = key{col.Text(w.Data[source]), source}
	}

	slices.SortFunc(keys, func(a, b key) int {
		order := strings.Compare(a.text, b.text)
		if order == 0 {
			return cmp.Compare(a.source, b.source)
		}

		if w.descending {
			return -order
		}

		return order
	})

	for i, k := range keys {
		w.order[i] = k.source
	}
}

func (w *Table[T]) headerAt(x int) (col, divider int) {
	pad := w.RowPad()
	w.layout()

	for j := 1; j < len(w.Columns); j++ {
		if scalar.AbsInt(x-w.edges[j]) <= max(3, pad) {
			return -1, j
		}
	}

	for j := range w.Columns {
		if x >= w.edges[j] && x < w.edges[j+1] {
			return j, 0
		}
	}

	return -1, 0
}

func (w *Table[T]) layout() {
	pad := w.RowPad()
	x, width := w.Box().X+pad, w.Box().W-2*pad-w.BarWidth()

	var total, used float64

	for _, c := range w.Columns {
		total += c.Weight
	}

	w.edges[0] = x
	for j, c := range w.Columns {
		used += c.Weight

		w.edges[j+1] = x + int(float64(max(0, width))*used/total+0.5)
	}
}

func (m model[T]) Count() int {
	return m.table.Len()
}

func (m model[T]) Selected() int {
	return m.table.selected
}

func (m model[T]) SelectRow(row int) {
	m.table.SetValue(row)
}

// ScalarValue reports the visible selection, or -1 when no row is selected.
func (w *Table[T]) ScalarValue() float64 {
	return float64(w.selected)
}

// SetValue selects a visible row and notifies listeners with its source index.
func (w *Table[T]) SetValue(row int) {
	if row < 0 || row >= w.Len() || w.selected == row {
		return
	}

	w.SetValueSilent(row)
	rasm.Emit(w, rasm.EvChange, nil, float64(w.Selected()), 0)
}

// SetValueSilent selects a visible row without emitting a change.
func (w *Table[T]) SetValueSilent(row int) {
	if row >= -1 && row < w.Len() && w.selected != row {
		w.selected = row
		w.Invalidate()
	}
}

// ClearSelection deselects the active row.
func (w *Table[T]) ClearSelection() {
	w.Select(-1)
}

func (m model[T]) RowID(row int) a11y.ID {
	return a11y.ItemID(m.table.dataID, m.table.order[row])
}

func (m model[T]) Text(row int) string {
	w := m.table

	var text strings.Builder

	for j, c := range w.Columns {
		if j > 0 {
			text.WriteString(", ")
		}

		text.WriteString(c.Title + ": " + c.Text(w.Row(row)))
	}

	return text.String()
}

func (m model[T]) DrawHeader(rd *rasm.Renderer, r image.Rectangle) {
	w := m.table
	line := colors.RGBAAlpha(rd.Theme.Text, 0.18)
	rd.FillF(float32(r.Min.X), float32(r.Max.Y-1), float32(r.Dx()), 1, line)

	for j, c := range w.Columns {
		cell := rasm.Pixels(w.edges[j]+rd.Offset().X, r.Min.Y, w.edges[j+1]-w.edges[j], r.Dy())
		if j > 0 {
			rd.FillF(float32(cell.Min.X), float32(cell.Min.Y+2), 1, float32(cell.Dy()-4), line)
		}

		title := c.Title

		if j == w.sortBy {
			if w.descending {
				title += " ↓"
			} else {
				title += " ↑"
			}
		}

		w.RowLabel(-1).PaintStyled(rd, cell, title, rd.Theme.Text, c.Align, rd.Pad(), j == w.sortBy)
	}
}

func (m model[T]) DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, ink color.NRGBA) {
	w := m.table

	record := w.Row(row)
	for j, c := range w.Columns {
		cell := rasm.Pixels(w.edges[j]+rd.Offset().X, r.Min.Y, w.edges[j+1]-w.edges[j], r.Dy())
		caption := w.RowLabel(row)
		caption.Paint(rd, cell, c.Text(record), ink, c.Align, rd.Pad())
	}
}

func (model[T]) RowH() int {
	return 0
}

func (model[T]) PressRow(int, *input.Event) bool {
	return false
}
