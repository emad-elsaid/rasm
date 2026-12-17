// The text edit undo stack (interface_undo.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// textUndoState is one snapshot of a text field: the text and the
// cursor position within it.
type textUndoState struct {
	cursor int
	text   string
}

// TextUndo is the undo stack of an active text edit
// (UndoStack_Text): Ctrl+Z / Ctrl+Shift+Z while typing. The C walks a
// doubly linked list with a current pointer; a slice with an index has
// the same observable behavior.
type TextUndo struct {
	states []textUndoState
	pos    int // states up to the current one; 0: nothing pushed yet
}

// NewTextUndo is bk_textedit_undo_stack_create.
func NewTextUndo() *TextUndo {
	return &TextUndo{}
}

// Push is bk_textedit_undo_push: clears all redo actions from the
// current state, then records the new one.
func (u *TextUndo) Push(text string, cursor int) {
	clear(u.states[u.pos:]) // the discarded redo tail keeps no strings
	u.states = append(u.states[:u.pos], textUndoState{cursor: cursor, text: text})
	u.pos++
}

// Undo is bk_textedit_undo: direction -1 steps back, 1 forward; ok is
// false when there is nothing to step to.
func (u *TextUndo) Undo(direction int) (text string, cursor int, ok bool) {
	if u.pos == 0 {
		return "", 0, false
	}
	if direction < 0 {
		if u.pos == 1 {
			return "", 0, false // nothing before the first state
		}
		u.pos--
	} else {
		if u.pos == len(u.states) {
			return "", 0, false // nothing after the last state
		}
		u.pos++
	}
	s := u.states[u.pos-1]

	return s.text, s.cursor, true
}
