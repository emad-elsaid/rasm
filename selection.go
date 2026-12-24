// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// SelectionEditor extends a selection using the editor's own text layout.
type SelectionEditor interface {
	Dragger
	SelectingText() bool
	ReverseSelection()
	CollapseSelection()
}

type selectionOverlay struct {
	content            *overlayLines
	owner              *Base
	handles            [2]image.Rectangle
	menu               [4]image.Rectangle
	action             int
	pressed            image.Rectangle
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

// SelectedIndex returns the active page index.
func (v *Selection) SelectedIndex() int {
	return v.Current
}

// SetCurrent selects the active item by index.
func (v *Selection) SetCurrent(i int) {
	n := v.owner
	n.Stale()

	v.Current = i

	n.Relayout()
	n.Invalidate()
}

// Selection tracks the active page of a tab or sidebar.
type Selection struct {
	component
	Current int
}
