// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// History groups edits by input interaction and rejects nested Undo and Redo calls with false.
type History struct {
	inInput     int
	applying    bool
	pendingKey  bool
	dirty       bool
	interaction uint
	captureFrom uint
	revision    uint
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

	requested := h.entries[h.pos-1].interaction
	h.captureChildren(nil, nil)

	if h.pos == 0 || h.entries[h.pos-1].interaction != requested {
		return false
	}

	h.finishInteraction()

	undone := false
	group := h.entries[h.pos-1].interaction

	for h.pos > 0 && h.entries[h.pos-1].interaction == group {
		u := h.entries[h.pos-1]
		ctx := u.node.Ctx()
		h.pos--

		if !u.hasRedo {
			undoCapture(&u, 1)
		}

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

// A nested key starts an interaction only if it records an edit.
func (h *History) beginKey() func() {
	if h.inInput == 1 {
		h.beginInteraction()

		return func() {}
	}

	pending := h.pendingKey

	h.pendingKey = true

	return func() { h.pendingKey = pending }
}

func (h *History) beginInteraction() {
	h.finishInteraction()

	h.pendingKey = false
	h.interaction++
}

func (h *History) endInput() {
	h.inInput--
	if h.inInput == 0 && h.dirty {
		h.dirty = false
		h.captureChildren(nil, nil)
		h.finishInteraction()
	}
}

// Keep redirects open through nested input until the same model is edited again.
func (h *History) captureChildren(owner, child *Base) bool {
	complete := true

	for i := h.pos - 1; i >= 0 && h.entries[i].interaction >= h.captureFrom; i-- {
		entry := &h.entries[i]
		if !entry.pending || entry.restore[0] == nil || child != nil && entry.node != child {
			continue
		}

		if owner != nil && entry.node.logicalParent() != owner {
			continue
		}

		h.revision++

		entry.revision = h.revision
		entry.pending = false

		u := *entry

		u.hasRedo = undoCapture(&u, 1)

		// Removal can shift the entry left; a newer capture supersedes this one.
		j := min(i, len(h.entries)-1)
		for j >= 0 && h.entries[j].revision != u.revision {
			j--
		}

		if j < 0 {
			complete = false
			i = min(i, h.pos)

			continue
		}

		i = min(j, h.pos)
		if j >= h.pos {
			continue
		}

		h.entries[i] = u
	}

	if owner == nil {
		h.captureFrom = h.interaction
	}

	return complete
}

func (h *History) editedSince(n *Base, interaction uint) bool {
	for i := h.pos - 1; i >= 0 && h.entries[i].interaction > interaction; i-- {
		if h.entries[i].node == n {
			return true
		}
	}

	return false
}

func (h *History) finishInteraction() {
	if h.pos == 0 || h.pos != len(h.entries) {
		return
	}

	last := &h.entries[h.pos-1]
	if last.interaction != h.interaction {
		return
	}

	merge := last.pending && last.kind == UndoText && last.restore[0] == nil

	for i := h.pos - 1; i >= 0 && h.entries[i].interaction == h.interaction; i-- {
		entry := &h.entries[i]
		if entry.restore[0] == nil {
			entry.pending = false
		}
	}

	if merge && h.pos > 1 {
		prev := &h.entries[h.pos-2]
		if prev.kind == UndoText && prev.restore[0] == nil && prev.node == last.node &&
			h.interaction-prev.interaction <= 24 {
			*last = undoEntry{}
			h.pos--

			h.entries = h.entries[:h.pos]

			return
		}
	}

	if limit := h.Limit; limit > 0 && len(h.entries) > limit {
		drop := len(h.entries) - limit
		for drop > 0 && h.entries[drop-1].interaction == h.interaction {
			drop--
		}

		for drop > 0 && h.entries[drop].interaction == h.entries[drop-1].interaction {
			drop++
		}

		clear(h.entries[:drop])

		h.entries = h.entries[drop:]

		h.pos -= drop
	}
}
