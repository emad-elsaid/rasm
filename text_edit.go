// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/textnav"
	"github.com/emad-elsaid/rasm/textedit"
)

// TextEdit holds text, selection, composition and undo state for an active edit.
type TextEdit struct {
	Text   string
	Len    int
	Caret  int
	Anchor int
	Mask   rune
	Scroll float32
	Undo   *textedit.History

	Ime ImeComp // the composition at the caret

	blinkT0              time.Duration
	blinkCaret, blinkLen int
}

// NewTextEdit seeds undo history with text and optionally selects it all.
func NewTextEdit(text string, selectAll bool) *TextEdit {
	te := &TextEdit{Text: text, Len: len(text), Anchor: -1}
	if selectAll {
		te.Caret = len(text)
		te.Anchor = 0
	} else {
		te.Caret = len(text)
	}

	te.Undo = textedit.NewHistory()
	te.Undo.Push(te.Text, te.Caret)

	return te
}

// DeleteSelection removes the selected text and reports whether there was a selection.
func (te *TextEdit) DeleteSelection() bool {
	a, b, ok := te.selection()
	if !ok {
		return false
	}

	te.deleteRange(a, b)

	return true
}

// CaretVisible reports the blink state, restarting the cycle after movement or a length change.
func (te *TextEdit) CaretVisible() bool {
	now := Now()
	if te.blinkT0 <= 0 || te.Caret != te.blinkCaret || te.Len != te.blinkLen {
		te.blinkT0 = now
		te.blinkCaret = te.Caret
		te.blinkLen = te.Len
	}

	return int((now-te.blinkT0)/caretBlink)&1 == 0
}

// NextToggle returns the deadline of the next caret blink.
func (te *TextEdit) NextToggle() time.Duration {
	now := Now()
	base := te.blinkT0 // Zero before the first blink.

	return base + (now - base).Truncate(caretBlink) + caretBlink
}

// Key handles editing shortcuts and records changes in the field's own undo history.
func (te *TextEdit) Key(ctx *Context, text, ks string, mods int) int {
	if mods&input.Ctrl != 0 && mods&input.Alt == 0 && (input.KeysymIs(ks, "z") || input.KeysymIs(ks, "y")) {
		redo := mods&input.Shift != 0 || input.KeysymIs(ks, "y")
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

		return textedit.Changed
	}

	before := te.Text
	res := applyTextKey(te, ctx, text, ks, mods)

	if res == textedit.Changed && before != te.Text {
		te.Undo.Push(te.Text, te.Caret)
	}

	return res
}

// SelectWord selects the word at the given byte index.
func (te *TextEdit) SelectWord(index int) {
	a, b := textnav.StrCursorStepBoundsUTF8(te.Text, scalar.ClampI(index, 0, te.Len))
	if a == b {
		te.Anchor, te.Caret = 0, te.Len
	} else {
		te.Anchor, te.Caret = a, b
	}
}

func (te *TextEdit) selection() (a, b int, ok bool) {
	if te.Anchor < 0 || te.Anchor == te.Caret {
		return 0, 0, false
	}

	a, b = te.Anchor, te.Caret
	if a > b {
		a, b = b, a
	}

	return a, b, true
}

func (te *TextEdit) deleteRange(a, b int) {
	te.Text = te.Text[:a] + te.Text[b:]
	te.Len = len(te.Text)
	te.Caret = a
	te.Anchor = -1
}

func (te *TextEdit) insert(s string) {
	te.DeleteSelection()

	// no line breaks in single-line fields
	s = strings.NewReplacer("\n", " ", "\r", " ").Replace(s)
	te.Text = te.Text[:te.Caret] + s + te.Text[te.Caret:]
	te.Len = len(te.Text)

	te.Caret += len(s)

	te.Anchor = -1
}

func (te *TextEdit) moveTo(to int, extend bool) {
	if extend {
		if te.Anchor < 0 {
			te.Anchor = te.Caret
		}
	} else {
		te.Anchor = -1
	}

	te.Caret = scalar.ClampI(to, 0, te.Len)
}

func (te *TextEdit) selectionShortcut(ctx *Context, ks string) bool {
	switch {
	case input.KeysymIs(ks, "a"):
		te.Anchor, te.Caret = 0, te.Len
	case input.KeysymIs(ks, "c"), input.KeysymIs(ks, "x"):
		a, b, selected := te.selection()
		if !selected {
			return true
		}

		if ctx != nil {
			ctx.Clipboard.Set(te.Text[a:b])
		}

		if input.KeysymIs(ks, "x") {
			te.DeleteSelection()
		}
	case input.KeysymIs(ks, "v"):
		if ctx != nil {
			te.insert(ctx.Clipboard.Get()) // Even an empty paste replaces the selection.
		}
	default:
		return false
	}

	return true
}

func (te *TextEdit) maskString() string {
	if te.Mask == 0 {
		return ""
	}

	return string(te.Mask)
}
