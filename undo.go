// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/colors"

// undoEntry stores one widget's state before and after an edit.
type undoEntry struct {
	node        *Base
	kind        int
	v           [2]float64
	t           [2]string
	restore     [2]func()
	c           [2]colors.Color
	numbers     *[2][]float64
	interaction uint
	revision    uint
	pending     bool
	hasRedo     bool
}

// A parent can snapshot a child's model value for one interaction.
type childHistory interface {
	ChildUndo(child *Base) func()
}

type scalarValue interface {
	ScalarValue() float64
	SetValue(value float64)
}

type numericValues interface {
	Values() []float64
	SetValues(values []float64)
}

type numericPair interface {
	Values() (float64, float64)
	SetValues(first, second float64)
}

type colorValue interface {
	ColorValue() colors.Color
	SetValueColor(color colors.Color)
}

type undoTextField interface {
	TextValue() string
	SetTextValue(s string)
	SetValueString(s string)
}

// Undo kinds select the value captured for one edit.
const (
	UndoNumber      = 0
	UndoText        = 1
	UndoColor       = 2
	UndoNumbers     = 3
	UndoTextReplace = 4 // A discrete replacement that never merges with adjacent typing.
)

// StoreScalar applies a constrained value and records undo only for notifying edits that allow it.
func StoreScalar(owner *Base, dst *float64, value float64, notify, noUndo bool) {
	if value == *dst {
		return
	}

	if notify && !noUndo {
		ctx := owner.Ctx()

		RecordUndo(owner, UndoNumber)

		if ctx != nil && ctx.closed || owner.Ctx() != ctx {
			return
		}
	}

	*dst = value

	owner.Relayout()

	if notify {
		Changed(owner)
	} else {
		owner.Invalidate()
	}
}

// RecordUndo captures the widget state before an edit.
func RecordUndo(w Widget, kind int) {
	if n := BaseOf(w); n != nil {
		recordUndoImpl(n, kind)
	}
}

// RecordUndoPair commits a completed two-value gesture with its original values.
func RecordUndoPair(w Widget, a, b float64) {
	n := BaseOf(w)
	if n == nil {
		return
	}

	pair, ok := n.widget.(numericPair)
	if !ok {
		return
	}

	x, y := pair.Values()
	if x != a || y != b {
		recordEdit(undoEntry{node: n, kind: UndoNumbers, numbers: &[2][]float64{{a, b}, nil}})
	}
}

// recordUndoImpl captures the pre-edit state, grouping typing within 24 interactions.
func recordUndoImpl(n *Base, kind int) {
	recordEdit(undoEntry{node: n, kind: kind})
}

func recordEdit(u undoEntry) {
	n, kind := u.node, u.kind
	ctx := n.Ctx()

	if ctx == nil || ctx.closed || ctx.History.inInput == 0 || ctx.History.applying {
		return
	}

	for p := n; p != nil; p = p.logicalParent() {
		if p.Meta.Flags&ClsPopup != 0 {
			return // popup internals: the owner records
		}
	}

	if ctx.History.pendingKey {
		ctx.History.beginInteraction()
	}

	if alreadyRecorded(ctx, n, kind) || !captureEdit(ctx, &u) {
		return
	}

	u.interaction = ctx.History.interaction
	u.pending = u.restore[0] != nil || kind == UndoText && ctx.History.pos == len(ctx.History.entries)

	// drop the redo tail
	clear(ctx.History.entries[ctx.History.pos:])

	ctx.History.entries = ctx.History.entries[:ctx.History.pos]
	ctx.History.entries = append(ctx.History.entries, u)

	ctx.History.pos = len(ctx.History.entries)
	ctx.History.dirty = true
}

func captureEdit(ctx *Context, u *undoEntry) bool {
	n := u.node
	interaction := ctx.History.interaction
	owner := n.logicalParent()
	stillOwned := func() bool {
		return !ctx.closed && n.Ctx() == ctx && n.logicalParent() == owner
	}

	captureBaseline := func() bool {
		// Finish the same child's previous snapshot before its next capture consumes a redirect.
		if _, ok := owner.Widget().(childHistory); ok && (!ctx.History.captureChildren(owner, n) || !stillOwned()) {
			return false
		}

		return (u.numbers != nil || undoCapture(u, 0)) && stillOwned()
	}

	if !captureBaseline() {
		return false
	}

	if u.restore[0] != nil {
		ctx.History.captureChildren(owner, nil)

		if !stillOwned() {
			return false
		}
	}

	// Resume after any nested interaction started by a snapshot callback.
	if ctx.History.interaction != interaction {
		const maxRetries = 8

		for retries := 0; ctx.History.editedSince(n, interaction); retries++ {
			interaction = ctx.History.interaction

			if retries == maxRetries || !captureBaseline() {
				return false
			}
		}

		ctx.History.beginInteraction()
	}

	return true
}

func alreadyRecorded(ctx *Context, n *Base, kind int) bool {
	h := &ctx.History
	owner := n.logicalParent()

	for i := h.pos - 1; i >= 0 && h.entries[i].interaction == h.interaction; i-- {
		entry := &h.entries[i]
		if entry.node != n && entry.restore[0] != nil && entry.node.logicalParent() == owner {
			break
		}

		if entry.node != n {
			continue
		}

		if entry.restore[0] != nil {
			if h.pos != len(h.entries) || !coalesceChild(owner, entry, kind) {
				return false
			}

			entry.revision = 0
			entry.hasRedo = false
			entry.pending = true
			h.dirty = true

			return true
		}

		if entry.kind == kind || entry.kind == UndoTextReplace && kind == UndoText {
			return true
		}

		if entry.kind == UndoText && kind == UndoTextReplace {
			entry.kind = UndoTextReplace

			return true
		}
	}

	return false
}

func coalesceChild(owner *Base, entry *undoEntry, kind int) bool {
	previous := entry.kind
	if kind == UndoNumber {
		return previous == kind
	}

	if previous != UndoText && previous != UndoTextReplace || kind != UndoText && kind != UndoTextReplace {
		return false
	}

	if w, ok := owner.Widget().(interface{ CoalesceChildText(child *Base) bool }); ok {
		return w.CoalesceChildText(entry.node)
	}

	return entry.pending && previous == UndoText && kind == UndoText
}

func childSnapshot(owner childHistory, child *Base, modelRedo bool) func() {
	if redo, ok := owner.(interface{ ChildRedo(child *Base) func() }); ok && modelRedo {
		return redo.ChildRedo(child)
	}

	return owner.ChildUndo(child)
}

func undoCapture(u *undoEntry, slot int) bool {
	if owner, ok := u.node.logicalParent().Widget().(childHistory); ok &&
		(u.kind == UndoNumber || u.kind == UndoText || u.kind == UndoTextReplace) {
		ctx := u.node.Ctx()

		u.restore[slot] = childSnapshot(owner, u.node, slot == 1 && u.restore[0] != nil)
		if u.restore[slot] != nil {
			return true
		}

		if ctx == nil || ctx.closed || u.node.Ctx() != ctx {
			return false
		}
	}

	switch u.kind {
	case UndoNumber:
		value, ok := u.node.widget.(scalarValue)
		if !ok {
			return false
		}

		u.v[slot] = value.ScalarValue()
	case UndoNumbers:
		if u.numbers == nil {
			u.numbers = new([2][]float64)
		}

		switch field := u.node.widget.(type) {
		case numericValues:
			u.numbers[slot] = field.Values()
		case numericPair:
			a, b := field.Values()

			u.numbers[slot] = []float64{a, b}
		default:
			return false
		}
	case UndoText, UndoTextReplace:
		field, ok := u.node.widget.(undoTextField)
		if !ok {
			return false
		}

		u.t[slot] = field.TextValue()
	case UndoColor:
		color, ok := u.node.widget.(colorValue)
		if !ok {
			return false
		}

		u.c[slot] = color.ColorValue()
	default:
		return false
	}

	return true
}

func undoApply(u *undoEntry, slot int) {
	n := u.node

	if restore := u.restore[slot]; restore != nil {
		restore()

		return
	}

	switch u.kind {
	case UndoNumber:
		if v, ok := n.widget.(scalarValue); ok {
			v.SetValue(u.v[slot])
		}
	case UndoNumbers:
		values := u.numbers[slot]

		switch v := n.widget.(type) {
		case numericValues:
			v.SetValues(values)
		case numericPair:
			v.SetValues(values[0], values[1])
		}
	case UndoText, UndoTextReplace:
		field, ok := n.widget.(undoTextField)
		if !ok {
			break
		}

		if n.Has(CapMultilineInput) {
			ctx := n.Ctx()

			field.SetTextValue(u.t[slot])

			if ctx != nil && !ctx.closed && n.Ctx() == ctx {
				ctx.Emit(n, EvChange, nil, 0, 0)
			}
		} else {
			field.SetValueString(u.t[slot])
		}
	default:
		if v, ok := n.widget.(colorValue); ok {
			v.SetValueColor(u.c[slot])
		}
	}
}
