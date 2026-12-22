// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// SelectionEditor extends a selection using the editor's own text layout.
type SelectionEditor interface {
	Dragger
	SelectingText() bool
	ReverseSelection()
	CollapseSelection()
}

type selectionOverlay struct {
	owner              *Base
	handles            [2]Rect
	menu               [4]Rect
	action             int
	pressed            Rect
	held               bool
	dx, dy             int
	reverse, collapsed bool
}

func touchActions() [4]editAction {
	return [...]editAction{editCut, editCopy, editPaste, editSelectAll}
}

func touchEditor(ctx *Context) DoublePresser {
	n := ctx.Grab
	if n == nil || n != ctx.Focus || !n.Has(CapTextInput|CapMultilineInput) || n.Has(CapNoIme) {
		return nil
	}

	if editor, ok := n.Widget.(SelectionEditor); !ok || !editor.SelectingText() {
		return nil
	}

	editor, _ := n.Widget.(DoublePresser)

	return editor
}
