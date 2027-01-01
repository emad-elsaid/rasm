// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Clipboard exchanges plain text with an editor.
type Clipboard interface {
	PasteText() (string, bool)
	Set(s string)
}

// Metrics maps edited text to visual positions.
type Metrics interface {
	TextLayout(s string, bold bool) *Run
	TextWidth(s string, bold bool) float32
}

// Editor tracks an active edit with caret and selection offsets in bytes of Text.
type Editor struct {
	Text        string
	Caret       int
	Anchor      int
	Mask        rune
	Scroll      float32
	CaretOffset int // horizontal pixels relative to the editor rectangle
	Undo        *History

	Ime Composition // the composition at the caret
}

// NewEditor seeds undo history with text and optionally selects it all.
func NewEditor(text string, selectAll bool) *Editor {
	te := &Editor{}
	te.initHistory(text, len(text))

	if selectAll {
		te.Anchor = 0
	}

	return te
}

// Reset replaces externally updated content, retaining the mask and caret position.
func (te *Editor) Reset(value string) {
	if value == te.Text {
		return
	}

	caret := cursorClampPos(value, te.Caret)
	if caret > 0 && caret < len(value) {
		caret, _ = graphemeEdge(value, caret+1, false)
	}

	te.initHistory(value, caret)
}

// DeleteSelection removes the selected text and reports whether there was a selection.
func (te *Editor) DeleteSelection() bool {
	a, b, ok := te.Selection()
	if !ok {
		return false
	}

	te.deleteRange(a, b)

	return true
}

// Key handles editing shortcuts and records changes in the field's own undo history.
func (te *Editor) Key(clip Clipboard, rd Metrics, text, ks string, mods int) int {
	if mods&input.Ctrl != 0 && mods&input.Alt == 0 && (input.KeysymIs(ks, "z") || input.KeysymIs(ks, "y")) {
		redo := mods&input.Shift != 0 || input.KeysymIs(ks, "y")
		dir := -1

		if redo {
			dir = 1
		}

		if s, pos, ok := te.Undo.Undo(dir); ok {
			te.Text = s
			te.Caret = scalar.Clamp(pos, 0, len(te.Text))
			te.Anchor = -1
		}

		return Changed
	}

	before := te.Text
	res := applyTextKey(te, clip, rd, text, ks, mods)

	if res == Changed && before != te.Text {
		te.Undo.Push(te.Text, te.Caret)
	}

	return res
}

// SelectWord selects the word at the given byte index.
func (te *Editor) SelectWord(index int) {
	a, b := StrCursorStepBoundsUTF8(te.Text, scalar.Clamp(index, 0, len(te.Text)))
	if a == b {
		te.Anchor, te.Caret = 0, len(te.Text)
	} else {
		te.Anchor, te.Caret = a, b
	}
}

// IndexAt returns the byte index nearest the given pixel position.
func (te *Editor) IndexAt(rd Metrics, px float32) int {
	px += te.Scroll

	mask := te.MaskString()
	content := te.Text

	if mask != "" {
		content = Mask(te.Text, len(te.Text), mask)
	}

	if line := rd.TextLayout(content, false); line != nil {
		index := line.HitTest(px)
		if mask != "" {
			return MaskOffset(te.Text, index/len(mask))
		}

		return index
	}

	prev := float32(0)

	if mask != "" {
		for i := 0; i < len(content); i += len(mask) {
			w := rd.TextWidth(content[:i+len(mask)], false)
			if px < (prev+w)*0.5 {
				return MaskOffset(te.Text, i/len(mask))
			}

			prev = w
		}

		return len(te.Text)
	}

	i := 0
	for i < len(te.Text) {
		nx := Step(te.Text, i, true, false)
		w := te.MaskedWidth(rd, nx, mask)

		if px < (prev+w)*0.5 {
			return i
		}

		prev = w
		i = nx
	}

	return len(te.Text)
}

// PlaceCaret positions the caret at px, optionally extending the selection.
func (te *Editor) PlaceCaret(rd Metrics, px float32, extend bool) {
	te.moveTo(te.IndexAt(rd, px), extend)
}

// MaskedWidth locates the caret in the displayed line.
func (te *Editor) MaskedWidth(rd Metrics, n int, mask string) float32 {
	if mask == "" {
		if line := rd.TextLayout(te.Text, false); line != nil {
			return line.Caret(n)
		}

		return rd.TextWidth(te.Text[:n], false)
	}

	return rd.TextWidth(Mask(te.Text, n, mask), false)
}

// Selection returns the ordered selected byte range.
func (te *Editor) Selection() (a, b int, ok bool) {
	return Selection(te.Anchor, te.Caret)
}

// MaskString returns the display character for protected input.
func (te *Editor) MaskString() string {
	if te.Mask == 0 {
		return ""
	}

	return string(te.Mask)
}

func (te *Editor) initHistory(value string, caret int) {
	*te = Editor{Text: value, Caret: caret, Anchor: -1, Mask: te.Mask, Undo: NewHistory()}
	te.Undo.Push(value, caret)
}

func (te *Editor) deleteRange(a, b int) {
	te.Text = te.Text[:a] + te.Text[b:]
	te.Caret = a
	te.Anchor = -1
}

func (te *Editor) insert(s string) {
	te.DeleteSelection()

	// no line breaks in single-line fields
	s = strings.NewReplacer("\n", " ", "\r", " ").Replace(s)
	te.Text = te.Text[:te.Caret] + s + te.Text[te.Caret:]

	te.Caret += len(s)

	te.Anchor = -1
}

func (te *Editor) moveTo(to int, extend bool) {
	if extend {
		if te.Anchor < 0 {
			te.Anchor = te.Caret
		}
	} else {
		te.Anchor = -1
	}

	te.Caret = scalar.Clamp(to, 0, len(te.Text))
}

func (te *Editor) selectionShortcut(clip Clipboard, ks string) bool {
	switch {
	case input.KeysymIs(ks, "a"):
		te.Anchor, te.Caret = 0, len(te.Text)
	case input.KeysymIs(ks, "c"), input.KeysymIs(ks, "x"):
		a, b, selected := te.Selection()
		if !selected {
			return true
		}

		if clip != nil {
			clip.Set(te.Text[a:b])
		}

		if input.KeysymIs(ks, "x") {
			te.DeleteSelection()
		}
	case input.KeysymIs(ks, "v"):
		if clip != nil {
			if s, ok := clip.PasteText(); ok {
				te.insert(s)
			}
		}
	default:
		return false
	}

	return true
}

func applyTextKey(te *Editor, clip Clipboard, rd Metrics, text, ks string, mods int) int {
	ctrl, shift := mods&input.Ctrl != 0, mods&input.Shift != 0

	if input.KeysymIs(ks, "ISO_Left_Tab") { // X11's Shift+Tab
		return Prev
	}

	if input.KeysymIs(ks, "Tab") {
		if shift {
			return Prev
		}

		return Next // Tab advances to the next field.
	}

	if input.KeysymIs(ks, "Return") || input.KeysymIs(ks, "KP_Enter") {
		return Confirm
	}

	if input.KeysymIs(ks, "Escape") {
		return Cancel
	}

	if ctrl && te.selectionShortcut(clip, ks) {
		return Changed
	}

	switch {
	case input.KeysymIs(ks, "Left"), input.KeysymIs(ks, "Right"):
		moveHorizontal(te, rd, input.KeysymIs(ks, "Right"), ctrl, shift)
	case input.KeysymIs(ks, "Home"), input.KeysymIs(ks, "Up"):
		te.moveTo(0, shift)
	case input.KeysymIs(ks, "End"), input.KeysymIs(ks, "Down"):
		te.moveTo(len(te.Text), shift)

	case input.KeysymIs(ks, "BackSpace"):
		if !te.DeleteSelection() && te.Caret > 0 {
			te.deleteRange(Step(te.Text, te.Caret, false, ctrl), te.Caret)
		}
	case input.KeysymIs(ks, "Delete"):
		if !te.DeleteSelection() && te.Caret < len(te.Text) {
			c := te.Caret
			te.deleteRange(c, Step(te.Text, c, true, ctrl))
		}
	case text != "" && input.KeysymIs(ks, "Paste"), text != "" && text[0] >= 0x20 && text[0] != 0x7f && !ctrl:
		te.insert(text)
	default:
		return None
	}

	return Changed
}

func moveHorizontal(te *Editor, rd Metrics, right, word, extend bool) {
	a, b, selected := te.Selection()

	var line *Run

	if rd != nil && !word && te.Mask == 0 {
		line = rd.TextLayout(te.Text, false)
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
		te.moveTo(Step(te.Text, te.Caret, right, word), extend)
	case right:
		te.moveTo(b, false)
	default:
		te.moveTo(a, false)
	}
}
