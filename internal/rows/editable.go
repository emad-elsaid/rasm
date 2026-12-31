// SPDX-License-Identifier: GPL-3.0-or-later

package rows

import (
	"image"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// Editable adds row renaming, icons and multiple selection to a viewport.
type Editable struct {
	Viewport

	Edit      *text.Editor
	ItemIcons []icons.Icon
	NoRename  bool
	SelMode   int
	RenameRow int
	actions   editableModel
	canceled  bool
}

type editableModel interface {
	rowModel
	RenameBegin(row int) string
	Rename(row int, name string) bool
	RenameEnd()
	RowMarked(row int) bool
	Mark(row int, on bool)
	ResetMarks()
}

// BindEditable connects the owner's viewport to its editable rows.
func BindEditable(w *Editable, owner rasm.Widget, m editableModel) {
	w.editable = w
	w.RenameRow = -1
	w.actions = m
	Bind(&w.Viewport, owner, m)
}

// Marked reports whether the row has a selection mark.
func (w *Editable) Marked(row int) bool {
	return w.actions.RowMarked(row)
}

// SetMark sets a selection mark without moving the active row.
func (w *Editable) SetMark(row int, on bool) {
	w.base.Stale()

	w.actions.Mark(row, on)
}

// ClearMarks removes all selection marks without moving the active row.
func (w *Editable) ClearMarks() {
	w.base.Stale()

	w.actions.ResetMarks()
}

// ItemIconAt returns the zero icon for an invalid index.
func (w *Editable) ItemIconAt(index int) icons.Icon {
	if index < 0 || index >= len(w.ItemIcons) {
		return icons.Icon{}
	}

	return w.ItemIcons[index]
}

// SetIcons copies icons in item order.
func (w *Editable) SetIcons(value []icons.Icon) {
	w.ItemIcons = slices.Clone(value)
	w.base.Relayout()
	w.base.Invalidate()
}

// Dbl begins renaming unless a row control handles the double-click.
func (w *Editable) Dbl(e *input.Event) int {
	ops := w.model
	i := w.RowAt(e.Y)

	if i < 0 || ops.PressRow(i, e) {
		return 1
	}

	ops.SelectRow(i)
	w.BeginRename(i)

	return 1
}

// FinishEdit releases the rename target before reporting a confirmed name change.
func (w *Editable) FinishEdit(confirm bool) {
	ops := w.actions

	renamed := false

	if confirm && w.Edit != nil && w.Edit.Text != "" {
		renamed = ops.Rename(w.RenameRow, w.Edit.Text)
	}

	ops.RenameEnd() // release the retained target before the event

	if renamed {
		rasm.Emit(w.base, rasm.EvRename, nil, float64(w.RenameRow), 0)
	}
}

// CursorAt requests a text cursor during inline renaming.
func (w *Editable) CursorAt(x, y int) int {
	if w.Edit != nil {
		return input.CursorText
	}

	return input.CursorDefault
}

// SetSelMode updates the row selection policy without changing marks.
func (w *Editable) SetSelMode(mode int) {
	w.base.Stale()

	w.SelMode = mode

	w.base.Invalidate()
}

// BeginRename opens a row editor unless the view disables renaming.
func (w *Editable) BeginRename(row int) {
	ops := w.actions
	if w.NoRename || row < 0 || row >= w.model.Count() {
		return
	}

	w.RenameRow = row
	w.canceled = false

	edit := textfield.BeginEdit(w.base, ops.RenameBegin(row), true)

	if edit == nil {
		if w.Edit == nil {
			w.RenameRow = -1

			ops.RenameEnd()
		}

		return
	}

	if w.canceled {
		CancelRename(w)

		return
	}

	w.Edit = edit
}

// ActiveEdit returns the current rename editor.
func (w *Editable) ActiveEdit() *text.Editor {
	return w.Edit
}

// ClearEdit drops the rename buffer on completion or detachment.
func (w *Editable) ClearEdit() {
	w.Edit = nil
	w.RenameRow = -1
	w.canceled = true
}

// CancelRename discards the editor even during focus transfer.
func CancelRename(w *Editable) {
	if ctx := w.base.Ctx(); ctx != nil && ctx.Focus == w.base {
		ctx.EndEdit(false)
	}

	w.ClearEdit()
}

// Ime exposes composition during a rename.
func (w *Editable) Ime() *text.Composition {
	if w.Edit == nil {
		return nil
	}

	return &w.Edit.Ime
}

// PlaceIME updates rename geometry when its row is visible.
func (w *Editable) PlaceIME(rd *rasm.Renderer) {
	if w.Edit == nil {
		return
	}

	w.Edit.Ime.CandValid, w.Edit.Ime.CaretValid = false, false
	w.Edit.Ime.SetAnchor(image.Rectangle{})

	if w.RenameRow < w.Scroll || w.RenameRow < 0 || w.RenameRow >= w.model.Count() {
		return
	}

	p := w.RowPad()
	rect := rasm.Pixels(w.base.X+p, w.RowY(w.RenameRow), w.base.W-2*p-w.BarWidth(), w.RowHeight())

	if !rect.Overlaps(rasm.NodeRect(w.base).Inset(1)) {
		return
	}

	textfield.PlaceEdit(w.Edit, rd, &rect)
}

// DeleteSelection removes the selected part of the row label before composition.
func (w *Editable) DeleteSelection() bool {
	return w.Edit != nil && w.Edit.DeleteSelection()
}

// DeleteSurrounding removes text around the caret during a rename.
func (w *Editable) DeleteSurrounding(before, after int) bool {
	return textfield.DeleteSurrounding(w.base, w.Edit, before, after)
}
