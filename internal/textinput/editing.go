// SPDX-License-Identifier: GPL-3.0-or-later

package textinput

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
)

// ActiveEdit returns the active single-line editor, if any.
func (v *Editing) ActiveEdit() *text.Editor {
	return v.Edit
}

// SelectingText reports whether a single-line edit is active.
func (v *Editing) SelectingText() bool {
	return v.Edit != nil
}

// ReverseSelection makes the fixed endpoint the moving caret.
func (v *Editing) ReverseSelection() {
	if te := v.Edit; te != nil && te.Anchor >= 0 {
		te.Anchor, te.Caret = te.Caret, te.Anchor
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (v *Editing) CollapseSelection() {
	if v.Edit != nil {
		v.Edit.Anchor = -1
	}
}

// Editing holds the live single-line editor for a field or a row rename.
type Editing struct {
	Edit  *text.Editor
	owner *rasm.Base
}

// DeleteSurrounding sends deletions through the field's normal key handler.
func (v *Editing) DeleteSurrounding(before, after int) bool {
	if v.Edit == nil || v.owner == nil {
		return false
	}

	ctx := v.owner.Ctx()
	if ctx == nil || ctx.Focus != v.owner {
		return false
	}

	e := v.Edit

	start, end := text.SurroundingRange(e.Text, e.Caret, before, after)
	if start == end {
		return false
	}

	e.Anchor, e.Caret = start, end

	return ctx.Key("", "Delete", 0) != 0
}

// HandleKey supplies the focused field's clipboard and layout to its editor.
func (v *Editing) HandleKey(ctx *rasm.Context, e *input.Event) int {
	if ctx == nil {
		return v.Edit.Key(nil, nil, e.Text, e.Keysym, e.Mods)
	}

	var metrics text.Metrics

	if ctx.RD != nil {
		metrics = ctx.RD
	}

	edit := v.Edit
	result := edit.Key(&ctx.Clipboard, metrics, e.Text, e.Keysym, e.Mods)

	if v.Edit != edit {
		return text.None
	}

	return result
}

// ClearEdit drops a finished or detached session.
func (v *Editing) ClearEdit() {
	v.Edit = nil
	v.owner = nil
}

// Ime exposes composition only for active, unmasked edits.
func (v *Editing) Ime() *text.Composition {
	if v.Edit == nil || v.Edit.Mask != 0 {
		return nil
	}

	return &v.Edit.Ime
}

// DeleteSelection removes the selection when composition starts.
func (v *Editing) DeleteSelection() bool {
	return v.Edit != nil && v.Edit.DeleteSelection()
}

// HasSelection reports whether a range is selected.
func (v *Editing) HasSelection() bool {
	if v.Edit == nil {
		return false
	}

	_, _, ok := v.Edit.Selection()

	return ok
}

// EditDepth returns the undo and redo counts for the active session.
func (v *Editing) EditDepth() (int, int) {
	if v.Edit == nil {
		return 0, 0
	}

	return v.Edit.Undo.Depth()
}

// BeginEdit commits any other focused field before starting a new edit.
func (v *Editing) BeginEdit(w rasm.Widget, value string, selectAll bool) {
	n := rasm.BaseOf(w)

	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != nil && ctx.Focus != n {
		ctx.EndEdit(true)
	}

	edit := text.NewEditor(value, selectAll)
	if style, ok := n.Widget.(interface{ InputStyle() (string, rune) }); ok {
		_, edit.Mask = style.InputStyle()
	}

	v.owner = n
	v.Edit = edit

	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}

	n.Invalidate()
}

// EditKey handles a key in the active edit and returns zero if no edit is active.
func (v *Editing) EditKey(e *input.Event) int {
	n := v.owner

	if v.Edit == nil {
		return 0
	}

	ctx := n.Ctx()
	res := v.HandleKey(ctx, e)

	if (res == text.Confirm || res == text.Cancel) && ctx != nil {
		ctx.EndEdit(res == text.Confirm)
	} else if (res == text.Next || res == text.Prev) && ctx != nil {
		ctx.EndEdit(true)

		dir := 1
		if res == text.Prev {
			dir = -1
		}

		rasm.EditNext(n, dir)
	}

	n.Invalidate()

	return 1
}
