// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ActiveEdit returns the active single-line editor, if any.
func (v *Editing) ActiveEdit() *TextEdit {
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
type Editing struct{ Edit *TextEdit }

func (v *Editing) editingState() *Editing {
	return v
}
