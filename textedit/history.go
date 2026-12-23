// SPDX-License-Identifier: GPL-3.0-or-later

// Package textedit provides text history, masking and edit results.
package textedit

// textUndoState is one snapshot of a text field: the text and the
// cursor position within it.
type textUndoState struct {
	cursor int
	text   string
}

// History stores text and cursor history for a single editing session.
type History struct {
	states []textUndoState
	pos    int // states up to the current one; 0: nothing pushed yet
}

// NewHistory returns an empty edit history.
func NewHistory() *History {
	return &History{}
}

// Push discards redo history and records the new text and cursor.
func (u *History) Push(text string, cursor int) {
	clear(u.states[u.pos:]) // the discarded redo tail keeps no strings

	u.states = append(u.states[:u.pos], textUndoState{cursor: cursor, text: text})
	u.pos++
}

// Undo steps back (-1) or forward (1) and returns false at the end of the history.
func (u *History) Undo(direction int) (text string, cursor int, ok bool) {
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

// Depth reports the available undo and redo steps.
func (u *History) Depth() (int, int) {
	return max(0, u.pos-1), len(u.states) - u.pos
}
