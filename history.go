// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// History groups edits by input interaction and rejects nested Undo and Redo calls with false.
type History struct {
	inInput     int
	applying    bool
	interaction uint
	entries     []undoEntry
	pos         int
	Limit       int // Entry budget; always keep the newest interaction whole. Nonpositive keeps all.
}

// Undo reverses one interaction group and reports whether any changes were undone.
func (h *History) Undo() bool {
	if h.applying || h.pos == 0 {
		return false
	}

	h.applying = true
	defer func() { h.applying = false }()

	undone := false
	group := h.entries[h.pos-1].interaction

	for h.pos > 0 && h.entries[h.pos-1].interaction == group {
		u := h.entries[h.pos-1]
		ctx := u.node.Ctx()
		h.pos--

		undoCapture(&u, 1)

		if ctx == nil || ctx.closed || u.node.Ctx() != ctx {
			continue
		}

		if h.pos >= len(h.entries) || h.entries[h.pos].node != u.node {
			continue
		}

		h.entries[h.pos] = u
		undoApply(&u, 0)

		undone = true
	}

	return undone
}

// Redo reapplies one interaction group and reports whether any changes were redone.
func (h *History) Redo() bool {
	if h.applying || h.pos >= len(h.entries) {
		return false
	}

	h.applying = true
	defer func() { h.applying = false }()

	group := h.entries[h.pos].interaction
	for h.pos < len(h.entries) && h.entries[h.pos].interaction == group {
		u := &h.entries[h.pos]
		h.pos++

		undoApply(u, 1)
	}

	return true
}

// Depth returns the number of undo and redo entries, counting each edit separately.
func (h *History) Depth() (undo, redo int) {
	return h.pos, len(h.entries) - h.pos
}

// forget drops the history of a departing subtree.
func (h *History) forget(subtree *Base) {
	if subtree.borrowedBody() != nil {
		return // Dismissing a popup returns its only child to the owner.
	}

	w := 0
	pos := h.pos
	newPos := pos

	for i := range h.entries {
		if h.entries[i].node.IsWithin(subtree) {
			var zero undoEntry

			h.entries[i] = zero

			if i < pos {
				newPos--
			}

			continue
		}

		if w != i {
			h.entries[w] = h.entries[i]

			var zero undoEntry

			h.entries[i] = zero
		}

		w++
	}

	h.entries = h.entries[:w]
	h.pos = min(newPos, w)
}
