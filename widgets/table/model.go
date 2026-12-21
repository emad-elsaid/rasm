// SPDX-License-Identifier: GPL-3.0-or-later

package table

import (
	"strings"

	"github.com/emad-elsaid/rasm"
)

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
