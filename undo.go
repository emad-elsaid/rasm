// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/colors"

// Undo kinds select the value captured for one edit.
const (
	UndoNumber  = 0
	UndoText    = 1
	UndoColor   = 2
	UndoNumbers = 3
)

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

// recordUndoImpl captures the pre-edit state, grouping typing within 24 interactions.
func recordUndoImpl(n *Base, kind int) {
	recordEdit(undoEntry{node: n, kind: kind})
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

	if ctx == nil || ctx.closed || ctx.History.inInput == 0 || ctx.History.applying {
		return
	}

	for p := n; p != nil; p = p.logicalParent() {
		if p.Meta.Flags&ClsPopup != 0 {
			return // popup internals: the owner records
		}
	}

	if alreadyRecorded(ctx, n, kind) {
		return
	}

	u.interaction = ctx.History.interaction
	if u.numbers == nil && !undoCapture(&u, 0) {
		return
	}

	if ctx.closed || n.Ctx() != ctx {
		return
	}

	// drop the redo tail
	clear(ctx.History.entries[ctx.History.pos:])

	ctx.History.entries = ctx.History.entries[:ctx.History.pos]
	ctx.History.entries = append(ctx.History.entries, u)

	if limit := ctx.History.Limit; limit > 0 && len(ctx.History.entries) > limit {
		drop := len(ctx.History.entries) - limit
		for drop > 0 && ctx.History.entries[drop-1].interaction == u.interaction {
			drop--
		}

		for drop > 0 && ctx.History.entries[drop].interaction == ctx.History.entries[drop-1].interaction {
			drop++
		}

		clear(ctx.History.entries[:drop])

		ctx.History.entries = ctx.History.entries[drop:]
	}

	ctx.History.pos = len(ctx.History.entries)
}

func alreadyRecorded(ctx *Context, n *Base, kind int) bool {
	for i := ctx.History.pos - 1; i >= 0; i-- {
		entry := &ctx.History.entries[i]
		if entry.interaction != ctx.History.interaction {
			// A model restore can undo more than the field's text.
			return kind == UndoText && entry.kind == kind && entry.node == n && entry.restore[0] == nil &&
				i == ctx.History.pos-1 && ctx.History.pos == len(ctx.History.entries) && ctx.History.interaction-entry.interaction <= 24
		}

		if entry.node == n && entry.kind == kind {
			return true
		}
	}

	return false
}

func undoCapture(u *undoEntry, slot int) bool {
	if owner, ok := u.node.logicalParent().Widget().(childHistory); ok && (u.kind == UndoNumber || u.kind == UndoText) {
		ctx := u.node.Ctx()

		u.restore[slot] = owner.ChildUndo(u.node)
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
	case UndoText:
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
	case UndoText:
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
