// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Undo kinds: 0 number, 1 text, 2 color.
const (
	UndoNumber = 0
	UndoText   = 1
	UndoColor  = 2
)

// undoEntry stores one widget's state before and after an edit.
type undoEntry struct {
	node        *Base
	kind        int
	v           [2]float64
	t           [2]string
	c           [2][4]float32
	interaction uint
}

type scalarValue interface {
	ScalarValue() float64
	SetValue(float64)
}

type colorValue interface {
	ColorValue() Color
	SetValueColor(Color)
}

type undoTextField interface {
	TextValue() string
	SetTextValue(string)
	SetValueString(string)
}

// RecordUndo captures the widget state before an edit.
func RecordUndo(w Widget, kind int) {
	if n := BaseOf(w); n != nil {
		recordUndoImpl(n, kind)
	}
}

// recordUndoImpl captures the pre-edit state, grouping typing within 24 interactions.
func recordUndoImpl(n *Base, kind int) {
	ctx := n.Ctx()
	if ctx == nil || ctx.InInput == 0 || ctx.InUndo {
		return
	}

	for p := range n.Lineage() {
		if p.Meta.Flags&ClsPopup != 0 {
			return // popup internals: the owner records
		}
	}

	if ctx.UndoPos > 0 {
		top := &ctx.Undo[ctx.UndoPos-1]
		span := 0

		if kind == UndoText {
			span = 24 // a typing burst is one step
		}

		if top.node == n && ctx.Interaction-top.interaction <= uint(span) {
			return // same interaction: keep the first "before"
		}
	}

	u := undoEntry{node: n, kind: kind, interaction: ctx.Interaction}
	if !undoCapture(&u, 0) {
		return
	}

	// drop the redo tail
	clear(ctx.Undo[ctx.UndoPos:])

	ctx.Undo = ctx.Undo[:ctx.UndoPos]
	if limit := ctx.UndoLimit; limit > 0 && len(ctx.Undo) >= limit {
		drop := len(ctx.Undo) - limit + 1
		clear(ctx.Undo[:drop])

		ctx.Undo = ctx.Undo[drop:]
	}

	ctx.Undo = append(ctx.Undo, u)
	ctx.UndoPos = len(ctx.Undo)
}

func undoCapture(u *undoEntry, slot int) bool {
	switch u.kind {
	case UndoNumber:
		value, ok := u.node.Widget.(scalarValue)
		if !ok {
			return false
		}

		u.v[slot] = value.ScalarValue()
	case UndoText:
		field, ok := u.node.Widget.(undoTextField)
		if !ok {
			return false
		}

		u.t[slot] = field.TextValue()
	case UndoColor:
		color, ok := u.node.Widget.(colorValue)
		if !ok {
			return false
		}

		u.c[slot] = color.ColorValue()
	default:
		return false
	}

	return true
}

func undoApply(ctx *Context, u *undoEntry, slot int) {
	n := u.node

	ctx.InUndo = true

	switch u.kind {
	case UndoNumber:
		if v, ok := n.Widget.(scalarValue); ok {
			v.SetValue(u.v[slot])
		}
	case UndoText:
		field, ok := n.Widget.(undoTextField)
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
		if v, ok := n.Widget.(colorValue); ok {
			v.SetValueColor(u.c[slot])
		}
	}

	ctx.InUndo = false
}
