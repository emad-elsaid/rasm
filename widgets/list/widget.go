// SPDX-License-Identifier: GPL-3.0-or-later

// Package list displays selectable, editable rows.
package list

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rowview"
	"github.com/emad-elsaid/rasm/internal/widgetstate"
)

// List presents scrollable rows with optional selection marks.
type List struct {
	rasm.Base
	rowview.State
	widgetstate.ChoiceItems
	widgetstate.ItemIndex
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
