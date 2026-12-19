// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strings"
	"sync"
	"time"

	"github.com/emad-elsaid/bui-go/core"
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

// DeleteSelection removes the selected text and reports whether there was a selection.
func (te *TextEdit) DeleteSelection() bool {
	a, b, ok := te.selection()
	if !ok {
		return false
	}
	te.deleteRange(a, b)

	return true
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
	te.Caret = ClampI(to, 0, te.Len)
}

func teStep(te *TextEdit, pos int, next, word bool) int {
	dir := core.CursorDirPrev
	if next {
		dir = core.CursorDirNext
	}
	jump := core.CursorJumpNone
	if word {
		jump = core.CursorJumpDelim
	}

	return core.StrCursorStepUTF8(te.Text, pos, dir, jump, true)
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
			te.Caret = ClampI(pos, 0, te.Len)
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

func (te *TextEdit) selectionShortcut(ctx *Context, ks string) bool {
	switch {
	case KeysymIs(ks, "a"):
		te.Anchor, te.Caret = 0, te.Len
	case KeysymIs(ks, "c"), KeysymIs(ks, "x"):
		a, b, selected := te.selection()
		if !selected {
			return true
		}
		if ctx != nil {
			ctx.ClipboardSet(te.Text[a:b])
		}
		if KeysymIs(ks, "x") {
			te.DeleteSelection()
		}
	case KeysymIs(ks, "v"):
		if ctx != nil {
			te.insert(ctx.ClipboardGet()) // Even an empty paste replaces the selection.
		}
	default:
		return false
	}

	return true
}

// TeIndexAt returns the byte index nearest the given pixel position.
func (rd *Renderer) TeIndexAt(te *TextEdit, px float32) int {
	px += te.Scroll
	prev := float32(0)

	i := 0
	for i < te.Len {
		nx := teStep(te, i, true, false)
		w := rd.maskedWidth(te.Text, nx, te.maskString())
		if px < (prev+w)*0.5 {
			return i
		}
		prev = w
		i = nx
	}

	return te.Len
}

// TeClick positions the caret at px, optionally extending the selection.
func (rd *Renderer) TeClick(te *TextEdit, px float32, extend bool) {
	te.moveTo(rd.TeIndexAt(te, px), extend)
}

// TeDrag extends the selection to the given pixel position.
func (rd *Renderer) TeDrag(te *TextEdit, px float32) {
	if te.Anchor < 0 {
		te.Anchor = te.Caret
	}
	te.Caret = rd.TeIndexAt(te, px)
}

// TeSelectWord selects the word at the given byte index.
func TeSelectWord(te *TextEdit, index int) {
	a, b := core.StrCursorStepBoundsUTF8(te.Text, ClampI(index, 0, te.Len))
	if a == b {
		te.Anchor, te.Caret = 0, te.Len
	} else {
		te.Anchor, te.Caret = a, b
	}
}

const caretBlink = 530 * time.Millisecond

// TeCaretVisible reports the blink state, restarting the cycle after movement or a length change.
func (te *TextEdit) TeCaretVisible() bool {
	now := Now()
	if te.blinkT0 <= 0 || te.Caret != te.blinkCaret || te.Len != te.blinkLen {
		te.blinkT0 = now
		te.blinkCaret = te.Caret
		te.blinkLen = te.Len
	}

	return int((now-te.blinkT0)/caretBlink)&1 == 0
}

// TeNextToggle returns the deadline of the next caret blink.
func (te *TextEdit) TeNextToggle() time.Duration {
	now := Now()
	base := te.blinkT0 // Zero before the first blink.

	return base + ((now-base)/caretBlink+1)*caretBlink
}

func (te *TextEdit) maskString() string {
	if te.Mask == 0 {
		return ""
	}

	return string(te.Mask)
}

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

func (rd *Renderer) maskedWidth(s string, n int, mask string) float32 {
	if mask == "" {
		return rd.TextWidth(s[:n], false)
	}

	return rd.TextWidth(MaskText(s, n, mask), false)
}

// TeDraw draws the field's visible text, selection, IME composition and caret.
func (rd *Renderer) TeDraw(te *TextEdit, rect *Rect, color [4]uint8) {
	p := rd.Pad()
	inner := max(1, float32(rect.W()-2*p))
	mask := te.maskString()
	ime := &te.Ime
	// an IME composition sits at the caret and the caret moves into it
	compW := float32(0)
	if len(ime.Text) > 0 {
		compW = rd.TextWidth(ime.Text, false)
	}
	textPx := rd.maskedWidth(te.Text, te.Caret, mask)
	caretPx := textPx + rd.ImeCaretOffset(ime, false)
	if caretPx-te.Scroll > inner {
		te.Scroll = caretPx - inner
	} else if caretPx-te.Scroll < 0 {
		te.Scroll = caretPx
	}
	tx := float32(rect.Xmin+p) - te.Scroll
	h := float32(rect.H())
	rd.ClipPush(rect.Xmin+1, rect.Ymin, rect.W()-2, rect.H())
	ime.SetAnchor(Rect{})
	if _, _, ok := te.selection(); ok {
		ax := rd.maskedWidth(te.Text, te.Anchor, mask)
		ime.SetAnchor(R(IRound(tx+ax), rect.Ymin, 1, rect.H()))
		m := 0.15 * h
		rd.Fill(tx+min(ax, textPx), float32(rect.Ymin)+m, max(ax, textPx)-min(ax, textPx), h-2*m, rd.Theme.Selection)
	}
	caret := ClampI(te.Caret, 0, len(te.Text))

	switch {
	case len(ime.Text) > 0: // text before the caret, the composite, the text after it
		cx := tx + textPx
		rd.TextOut(tx, rd.TextBaseline(*rect), te.Text[:caret], color, false)
		rd.TextOut(cx, rd.TextBaseline(*rect), ime.Text, color, false)
		rd.TextOut(cx+compW, rd.TextBaseline(*rect), te.Text[caret:], color, false)
		rd.ImeDrawUnderline(ime, cx, float32(rect.Ymax), float32(rect.W()), color, false)
	case mask != "":
		rd.TextOut(tx, rd.TextBaseline(*rect), MaskText(te.Text, te.Len, mask), color, false)
	default:
		rd.TextOut(tx, rd.TextBaseline(*rect), te.Text[:ClampI(te.Len, 0, len(te.Text))], color, false)
	}
	m := 0.2 * h
	rd.Fill(FloorF(tx+caretPx), float32(rect.Ymin)+m, max(1, FloorF(0.1*float32(rd.Unit())+0.5)),
		h-2*m, rd.Theme.Cursor)
	rd.ClipPop()
	ImeSetCandidate(ime, int(FloorF(tx+caretPx))+5, rect.Ymax+1)
	ImeSetCaret(ime, int(FloorF(tx+caretPx)), rect.Ymin,
		int(FloorF(0.1*float32(rd.Unit())+0.5)), rect.H())
}

// -- clipboard ---------------------------------------------------------

var (
	globalClipboardMu sync.Mutex
	globalClipboard   string
)

// ClipboardGet reads the host clipboard, falling back to the last local copy.
func (ctx *Context) ClipboardGet() string {
	if ctx != nil {
		if s, ok := ctx.Host.ClipGet(); ok {
			return s
		}
	}
	globalClipboardMu.Lock()
	defer globalClipboardMu.Unlock()

	return globalClipboard
}

// ClipboardSet saves a local copy and updates the host clipboard when available.
func (ctx *Context) ClipboardSet(s string) {
	globalClipboardMu.Lock()
	globalClipboard = s
	globalClipboardMu.Unlock()
	if ctx != nil {
		ctx.Host.ClipSet(s)
	}
}
