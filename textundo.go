// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// textUndoState is one snapshot of a text field: the text and the
// cursor position within it.
type textUndoState struct {
	cursor int
	text   string
}

// TextUndo stores text and cursor history for a single editing session.
type TextUndo struct {
	states []textUndoState
	pos    int // states up to the current one; 0: nothing pushed yet
}

// NewTextUndo returns an empty edit history.
func NewTextUndo() *TextUndo {
	return &TextUndo{}
}

// Push discards redo history and records the new text and cursor.
func (u *TextUndo) Push(text string, cursor int) {
	clear(u.states[u.pos:]) // the discarded redo tail keeps no strings

	u.states = append(u.states[:u.pos], textUndoState{cursor: cursor, text: text})
	u.pos++
}

// Undo steps back (-1) or forward (1) and returns false at the end of the history.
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
