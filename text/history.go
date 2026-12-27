// SPDX-License-Identifier: GPL-3.0-or-later

package text

// textUndoState is one snapshot of a text field: the text and the
// cursor position within it.
type textUndoState struct {
	cursor int
	text   string
}

// History keeps up to 16 MiB of snapshot text per session, always retaining the last edit and its predecessor.
type History struct {
	states []textUndoState
	pos    int // states up to the current one; 0: nothing pushed yet
	bytes  int64
}

// NewHistory returns an empty edit history.
func NewHistory() *History {
	return &History{}
}

// Push discards redo history and records the new text and cursor.
func (u *History) Push(text string, cursor int) {
	for _, s := range u.states[u.pos:] {
		u.bytes -= int64(len(s.text))
	}

	clear(u.states[u.pos:])

	u.states = append(u.states[:u.pos], textUndoState{cursor: cursor, text: text})

	u.bytes += int64(len(text))

	for u.bytes > 16<<20 && len(u.states) > 2 {
		u.bytes -= int64(len(u.states[0].text))

		u.states[0] = textUndoState{}
		u.states = u.states[1:]
	}

	u.pos = len(u.states)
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
func (u *History) Depth() (undo, redo int) {
	return max(0, u.pos-1), len(u.states) - u.pos
}
