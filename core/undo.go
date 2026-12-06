// The text edit undo stack and float precision display.
// Faithful port of upstream kit/intern/blender/interface_undo.cc and
// the calc_float_precision excerpt of interface_utils.cc.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import "math"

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
	states  []textUndoState
	current int // -1: nothing pushed yet
}

// NewTextUndo is bk_textedit_undo_stack_create.
func NewTextUndo() *TextUndo { return &TextUndo{current: -1} }

// Push is bk_textedit_undo_push: clears all redo actions from the
// current state, then records the new one.
func (u *TextUndo) Push(text string, cursor int) {
	u.states = u.states[:u.current+1]
	u.states = append(u.states, textUndoState{cursor: cursor, text: text})
	u.current++
}

// Undo is bk_textedit_undo: direction -1 steps back, 1 forward; ok is
// false when there is nothing to step to.
func (u *TextUndo) Undo(direction int) (text string, cursor int, ok bool) {
	if u.current < 0 {
		return "", 0, false
	}
	if direction < 0 {
		if u.current == 0 {
			return "", 0, false // nothing before the first state
		}
		u.current--
	} else {
		if u.current == len(u.states)-1 {
			return "", 0, false // nothing after the last state
		}
		u.current++
	}
	s := u.states[u.current]
	return s.text, s.cursor, true
}

// uiPrecisionFloatMax is UI_PRECISION_FLOAT_MAX.
const uiPrecisionFloatMax = 6

var pow10Neg = [uiPrecisionFloatMax + 1]float64{1e0, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6}

const maxPow = 10000000.0 // pow(10, UI_PRECISION_FLOAT_MAX)

// CalcFloatPrecision is calc_float_precision (UI_calc_float_precision):
// the decimals a number field displays so 0.0000123456 is not drawn as
// "0.000".
func CalcFloatPrecision(prec int, value float64) int {
	// clamp first (Blender asserts; kit nodes take any precision)
	prec = clampi(prec, 0, uiPrecisionFloatMax)

	// the number of decimal places needed to display the number, only
	// for small values: 10.0001 does not get the same treatment
	value = math.Abs(value)
	if value < pow10Neg[prec] && value > 1.0/maxPow {
		valueI := int(math.Round(value * maxPow))
		if valueI != 0 {
			const precSpan = 3 // show: 0.01001, 5 would allow 0.0100001
			testPrec := 0
			precMin := -1
			decFlag := 0
			i := uiPrecisionFloatMax
			for i != 0 && valueI != 0 {
				if valueI%10 != 0 {
					decFlag |= 1 << i
					precMin = i
				}
				valueI /= 10
				i--
			}

			// a small value whose second-to-last digit is nonzero uses it
			testPrec = precMin
			decFlag = (decFlag >> (precMin + 1)) & ((1 << precSpan) - 1)
			for decFlag != 0 {
				testPrec++
				decFlag >>= 1
			}

			prec = max(testPrec, prec)
		}
	}

	return clampi(prec, 0, uiPrecisionFloatMax)
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
