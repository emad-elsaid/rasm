// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/textnav"
	"github.com/emad-elsaid/rasm/textedit"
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

func applyTextKey(te *TextEdit, ctx *Context, text, ks string, mods int) int {
	ctrl, shift := mods&input.Ctrl != 0, mods&input.Shift != 0

	if input.KeysymIs(ks, "ISO_Left_Tab") { // X11's Shift+Tab
		return textedit.Prev
	}

	if input.KeysymIs(ks, "Tab") {
		if shift {
			return textedit.Prev
		}

		return textedit.Next // Tab advances to the next field.
	}

	if input.KeysymIs(ks, "Return") || input.KeysymIs(ks, "KP_Enter") {
		return textedit.Confirm
	}

	if input.KeysymIs(ks, "Escape") {
		return textedit.Cancel
	}

	if ctrl && te.selectionShortcut(ctx, ks) {
		return textedit.Changed
	}

	switch {
	case input.KeysymIs(ks, "Left"), input.KeysymIs(ks, "Right"):
		moveHorizontal(te, ctx, input.KeysymIs(ks, "Right"), ctrl, shift)
	case input.KeysymIs(ks, "Home"), input.KeysymIs(ks, "Up"):
		te.moveTo(0, shift)
	case input.KeysymIs(ks, "End"), input.KeysymIs(ks, "Down"):
		te.moveTo(te.Len, shift)

	case input.KeysymIs(ks, "BackSpace"):
		if !te.DeleteSelection() && te.Caret > 0 {
			te.deleteRange(teStep(te, te.Caret, false, ctrl), te.Caret)
		}
	case input.KeysymIs(ks, "Delete"):
		if !te.DeleteSelection() && te.Caret < te.Len {
			c := te.Caret
			te.deleteRange(c, teStep(te, c, true, ctrl))
		}
	case text != "" && input.KeysymIs(ks, "Paste"), text != "" && text[0] >= 0x20 && text[0] != 0x7f && !ctrl:
		te.insert(text)
	default:
		return textedit.None
	}

	return textedit.Changed
}

func moveHorizontal(te *TextEdit, ctx *Context, right, word, extend bool) {
	a, b, selected := te.selection()

	var line *gpu.TextRun

	if ctx != nil && ctx.RD != nil && !word && te.Mask == 0 {
		line = ctx.RD.TextLayout(te.Text, false)
	}

	if line != nil && (!selected || extend) {
		te.moveTo(line.Move(te.Caret, right), extend)

		return
	}

	if line != nil && line.Caret(a) > line.Caret(b) {
		a, b = b, a
	}

	switch {
	case !selected || extend:
		te.moveTo(teStep(te, te.Caret, right, word), extend)
	case right:
		te.moveTo(b, false)
	default:
		te.moveTo(a, false)
	}
}

const caretBlink = 530 * time.Millisecond
