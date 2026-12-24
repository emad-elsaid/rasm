// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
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

// IndexAt returns the byte index nearest the given pixel position.
func (te *TextEdit) IndexAt(rd *Renderer, px float32) int {
	px += te.Scroll

	mask := te.maskString()
	content := te.Text

	if mask != "" {
		content = textedit.Mask(te.Text, te.Len, mask)
	}

	if line := rd.TextLayout(content, false); line != nil {
		index := line.HitTest(px)
		if mask != "" {
			return textedit.MaskOffset(te.Text, index/len(mask))
		}

		return index
	}

	prev := float32(0)

	i := 0
	for i < te.Len {
		nx := teStep(te, i, true, false)
		w := te.maskedWidth(rd, nx, mask)

		if px < (prev+w)*0.5 {
			return i
		}

		prev = w
		i = nx
	}

	return te.Len
}

// PlaceCaret positions the caret at px, optionally extending the selection.
func (te *TextEdit) PlaceCaret(rd *Renderer, px float32, extend bool) {
	te.moveTo(te.IndexAt(rd, px), extend)
}

// Draw draws the field's visible text, selection, IME composition and caret.
func (te *TextEdit) Draw(rd *Renderer, rect *image.Rectangle, color [4]uint8) {
	p := rd.Pad()
	inner := max(1, float32(rect.Dx()-2*p))
	mask := te.maskString()
	ime := &te.Ime
	textPx := te.maskedWidth(rd, te.Caret, mask)
	caretPx := textPx
	content := te.Text[:scalar.ClampI(te.Len, 0, len(te.Text))]
	caret := scalar.ClampI(te.Caret, 0, len(content))

	if mask != "" {
		caret = len(textedit.Mask(content, caret, mask))
		content = textedit.Mask(content, len(content), mask)
	}

	if ime.Text != "" {
		var cursor int

		content, cursor = ime.Compose(content, caret)

		if line := rd.TextLayout(content, false); line != nil {
			caretPx = line.Caret(cursor)
		}
	}

	if caretPx-te.Scroll > inner {
		te.Scroll = caretPx - inner
	} else if caretPx-te.Scroll < 0 {
		te.Scroll = caretPx
	}

	tx := float32(rect.Min.X+p) - te.Scroll
	h := float32(rect.Dy())
	rd.ClipPush(rect.Min.X+1, rect.Min.Y, rect.Dx()-2, rect.Dy())
	ime.SetAnchor(image.Rectangle{})

	te.drawSelection(rd, rect, tx, textPx, mask)

	rd.TextOut(tx, rd.TextBaseline(*rect), content, color, false)

	if ime.Text != "" {
		ime.Underline(rd, content, caret, tx, float32(rect.Max.Y), color)
	}

	m := 0.2 * h
	rd.Fill(scalar.FloorF(tx+caretPx), float32(rect.Min.Y)+m, max(1, scalar.FloorF(0.1*float32(rd.Unit())+0.5)),
		h-2*m, rd.Theme.Cursor)
	rd.ClipPop()
	ime.SetCandidate(int(scalar.FloorF(tx+caretPx))+5, rect.Max.Y+1)
	ime.SetCaret(int(scalar.FloorF(tx+caretPx)), rect.Min.Y,
		int(scalar.FloorF(0.1*float32(rd.Unit())+0.5)), rect.Dy())
}

func (te *TextEdit) drawSelection(rd *Renderer, rect *image.Rectangle, tx, textPx float32, mask string) {
	a, b, ok := te.selection()
	if !ok {
		return
	}

	ax := te.maskedWidth(rd, te.Anchor, mask)
	te.Ime.SetAnchor(Pixels(scalar.IRound(tx+ax), rect.Min.Y, 1, rect.Dy()))

	h := float32(rect.Dy())
	m := 0.15 * h

	if mask == "" {
		if line := rd.TextLayout(te.Text, false); line != nil {
			for x, y := range line.Selection(a, b) {
				rd.Fill(tx+x, float32(rect.Min.Y)+m, y-x, h-2*m, rd.Theme.Selection)
			}

			return
		}
	}

	rd.Fill(tx+min(ax, textPx), float32(rect.Min.Y)+m, max(ax, textPx)-min(ax, textPx), h-2*m, rd.Theme.Selection)
}

func (te *TextEdit) maskedWidth(rd *Renderer, n int, mask string) float32 {
	if mask == "" {
		if line := rd.TextLayout(te.Text, false); line != nil {
			return line.Caret(n)
		}

		return rd.TextWidth(te.Text[:n], false)
	}

	return rd.TextWidth(textedit.Mask(te.Text, n, mask), false)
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
