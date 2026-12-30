// SPDX-License-Identifier: GPL-3.0-or-later

// Package list displays selectable, editable rows.
package list

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rows"
	"github.com/emad-elsaid/rasm/internal/scalar"
	picture "github.com/emad-elsaid/rasm/widgets/image"
)

// List presents scrollable rows with optional selection marks.
type List struct {
	rasm.Base
	rows.Editable

	OnChange    func(index int)
	OnRename    func(index int, name string)
	Items       []string // Read-only while mounted; replace rows with SetItems.
	NoUndo      bool
	Value       float64
	Marks       []byte
	sparseMarks map[int]bool
}

type model struct{ List *List }

// Init binds the list at its final address.
func (w *List) Init() {
	if w.Widget() != nil {
		return
	}

	rows.BindEditable(&w.Editable, w, model{w})

	if w.Rows <= 0 {
		w.Rows = 5
	}

	value := w.Value
	w.SetItems(w.Items)
	w.SetIcons(w.ItemIcons)
	w.SetValueSilent(value)
	rasm.On(w, rasm.Handlers{
		Change: func(rasm.Widget) {
			if w.OnChange != nil {
				w.OnChange(int(w.Value))
			}
		},
		Rename: func(_ rasm.Widget, index int, text string) {
			if w.OnRename != nil {
				w.OnRename(index, text)
			}
		},
	})
}

// SetItems cancels any rename, replaces the labels and silently clamps the selected index.
func (w *List) SetItems(items []string) {
	if w == nil {
		return
	}

	if w.RenameRow >= 0 {
		rows.CancelRename(&w.Editable)
	}

	w.Items = slices.Clone(items)
	w.Value = w.selection(w.Value)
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
	return w.Value
}

// SetValueSilent selects a row without notifying listeners.
func (w *List) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, w.selection(value), false, w.NoUndo)
}

// SetValue notifies listeners when the selected index changes.
func (w *List) SetValue(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, w.selection(value), true, w.NoUndo)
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

// ToText returns the label at the current value index.
func (w *List) ToText() (string, bool) {
	return w.ItemText(int(w.Value)), true
}

// Metadata exposes the rows as an interactive list box.
func (w *List) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "list", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: a11y.RoleListBox}
}

func (w *List) selection(value float64) float64 {
	if math.IsNaN(value) {
		return -1
	}

	return scalar.Clamp(math.Round(value), -1, float64(len(w.Items)-1))
}

// Columns computes boundaries for up to 16 columns, giving the first extra width.
func Columns(n, x0, w int) [17]int {
	return rows.Columns(n, x0, w)
}

// DrawItem paints a transitioning row and returns its current text color.
func DrawItem(rd *rasm.Renderer, key any, rect image.Rectangle, state int) color.NRGBA {
	return rows.DrawItem(rd, key, rect, state)
}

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
	return int(m.List.Value)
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

func (m model) DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, ink color.NRGBA) {
	w := m.List
	caption := w.RowLabel(row)

	r = picture.DrawIcon(rd, r, w.ItemIconAt(row), w.Items[row], ink, rasm.AlphaOr(w, 1, 0.5))
	caption.Paint(rd, r, w.Items[row], ink, rasm.AlignLeft, rd.Pad())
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
