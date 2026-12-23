// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/textnav"
)

// Text edit key results.
const (
	TENone = iota
	TEChanged
	TEConfirm
	TECancel
	TENext
	TEPrev
)

func teStep(te *TextEdit, pos int, next, word bool) int {
	dir := textnav.CursorDirPrev
	if next {
		dir = textnav.CursorDirNext
	}

	jump := textnav.CursorJumpNone
	if word {
		jump = textnav.CursorJumpDelim
	}

	return textnav.StrCursorStepUTF8(te.Text, pos, dir, jump, true)
}

// TeKey handles editing shortcuts and records changes in the field's own undo history.
func TeKey(te *TextEdit, ctx *Context, text, ks string, mods int) int {
	if mods&Ctrl != 0 && mods&Alt == 0 && (KeysymIs(ks, "z") || KeysymIs(ks, "y")) {
		redo := mods&Shift != 0 || KeysymIs(ks, "y")
		dir := -1

		if redo {
			dir = 1
		}

		if s, pos, ok := te.Undo.Undo(dir); ok {
			te.Text = s
			te.Len = len(s)
			te.Caret = scalar.ClampI(pos, 0, te.Len)
			te.Anchor = -1
		}

		return TEChanged
	}

	before := te.Text
	res := applyTextKey(te, ctx, text, ks, mods)

	if res == TEChanged && before != te.Text {
		te.Undo.Push(te.Text, te.Caret)
	}

	return res
}

func applyTextKey(te *TextEdit, ctx *Context, text, ks string, mods int) int {
	ctrl, shift := mods&Ctrl != 0, mods&Shift != 0

	if KeysymIs(ks, "ISO_Left_Tab") { // X11's Shift+Tab
		return TEPrev
	}

	if KeysymIs(ks, "Tab") {
		if shift {
			return TEPrev
		}

		return TENext // Tab advances to the next field.
	}

	if KeysymIs(ks, "Return") || KeysymIs(ks, "KP_Enter") {
		return TEConfirm
	}

	if KeysymIs(ks, "Escape") {
		return TECancel
	}

	if ctrl && te.selectionShortcut(ctx, ks) {
		return TEChanged
	}

	switch {
	case KeysymIs(ks, "Left"), KeysymIs(ks, "Right"):
		right := KeysymIs(ks, "Right")
		a, b, selected := te.selection()

		switch {
		case !selected || shift:
			te.moveTo(teStep(te, te.Caret, right, ctrl), shift)
		case right:
			te.moveTo(b, false)
		default:
			te.moveTo(a, false)
		}
	case KeysymIs(ks, "Home"), KeysymIs(ks, "Up"):
		te.moveTo(0, shift)
	case KeysymIs(ks, "End"), KeysymIs(ks, "Down"):
		te.moveTo(te.Len, shift)

	case KeysymIs(ks, "BackSpace"):
		if !te.DeleteSelection() && te.Caret > 0 {
			te.deleteRange(teStep(te, te.Caret, false, ctrl), te.Caret)
		}
	case KeysymIs(ks, "Delete"):
		if !te.DeleteSelection() && te.Caret < te.Len {
			c := te.Caret
			te.deleteRange(c, teStep(te, c, true, ctrl))
		}
	case text != "" && KeysymIs(ks, "Paste"), text != "" && text[0] >= 0x20 && text[0] != 0x7f && !ctrl:
		te.insert(text)
	default:
		return TENone
	}

	return TEChanged
}

// TeSelectWord selects the word at the given byte index.
func TeSelectWord(te *TextEdit, index int) {
	a, b := textnav.StrCursorStepBoundsUTF8(te.Text, scalar.ClampI(index, 0, te.Len))
	if a == b {
		te.Anchor, te.Caret = 0, te.Len
	} else {
		te.Anchor, te.Caret = a, b
	}
}

const caretBlink = 530 * time.Millisecond

// MaskText replaces each rune in the first n bytes with one copy of mask.
func MaskText(s string, n int, mask string) string {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	var b strings.Builder

	for i := range n {
		if s[i]&0xC0 != 0x80 {
			b.WriteString(mask)
		}
	}

	return b.String()
}
