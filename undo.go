// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/colors"

// Undo kinds select the value captured for one edit.
const (
	UndoNumber      = 0
	UndoText        = 1
	UndoColor       = 2
	UndoNumbers     = 3
	UndoTextReplace = 4 // A discrete replacement that never merges with adjacent typing.
	undoAction      = 5
	UndoSelection   = 6 // Consecutive choices share the first and last names.
)

// undoEntry stores one widget's state before and after an edit.
type undoEntry struct {
	node        *Base
	kind        int
	v           [2]float64
	t           [2]string
	c           [2]colors.Color
	numbers     *[2][]float64
	interaction uint
	pending     bool
	apply       func(redo bool)
}

type stringValue interface {
	Value() string
	SetValue(value string)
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

// StoreScalar applies a constrained value and records undo only for notifying edits that allow it.
func StoreScalar(owner *Base, dst *float64, value float64, notify, noUndo bool) {
	if value == *dst {
		return
	}

	if notify && !noUndo {
		RecordUndo(owner, UndoNumber)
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

// recordUndoImpl captures the pre-edit state, grouping typing within 24 interactions.
func recordUndoImpl(n *Base, kind int) {
	recordEdit(undoEntry{node: n, kind: kind})
}

// RecordUndoAction records a widget-owned edit with fixed undo and redo states.
func RecordUndoAction(w Widget, apply func(redo bool)) {
	if n := BaseOf(w); n != nil && apply != nil {
		recordEdit(undoEntry{node: n, kind: undoAction, apply: apply})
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

func recordEdit(u undoEntry) {
	n, kind := u.node, u.kind
	ctx := n.Ctx()

	if ctx == nil || ctx.History.inInput == 0 || ctx.History.applying {
		return
	}

	for p := range n.Lineage() {
		if p.Meta.Flags&ClsPopup != 0 {
			return // popup internals: the owner records
		}
	}

	if ctx.History.pendingKey {
		ctx.History.beginInteraction()
	}

	if kind != undoAction && alreadyRecorded(ctx, n, kind) {
		return
	}

	u.interaction = ctx.History.interaction
	if u.numbers == nil && !undoCapture(&u, 0) {
		return
	}

	u.pending = kind == UndoSelection || kind == UndoText && ctx.History.pos == len(ctx.History.entries)

	// drop the redo tail
	clear(ctx.History.entries[ctx.History.pos:])

	ctx.History.entries = ctx.History.entries[:ctx.History.pos]
	ctx.History.entries = append(ctx.History.entries, u)

	ctx.History.pos = len(ctx.History.entries)
}

func alreadyRecorded(ctx *Context, n *Base, kind int) bool {
	for i := ctx.History.pos - 1; i >= 0; i-- {
		entry := &ctx.History.entries[i]
		if entry.interaction != ctx.History.interaction {
			break
		}

		if kind == UndoSelection {
			if entry.kind != kind || entry.node != n || ctx.History.pos != len(ctx.History.entries) {
				return false
			}

			entry.pending = true

			return true
		}

		if entry.node != n {
			continue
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

func undoCapture(u *undoEntry, slot int) bool {
	switch u.kind {
	case UndoSelection:
		value, ok := u.node.widget.(stringValue)
		if !ok {
			return false
		}

		if slot == 0 || u.pending {
			u.t[slot] = value.Value()
		}
	case undoAction:
		return u.apply != nil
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

	switch u.kind {
	case UndoSelection:
		if v, ok := n.widget.(stringValue); ok {
			v.SetValue(u.t[slot])
		}
	case undoAction:
		u.apply(slot == 1)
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
			field.SetTextValue(u.t[slot])
			Emit(n, EvChange, nil, 0, 0)
		} else {
			field.SetValueString(u.t[slot])
		}
	default:
		if v, ok := n.widget.(colorValue); ok {
			v.SetValueColor(u.c[slot])
		}
	}
}
