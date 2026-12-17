// The text edit core: selection, insert/delete, cursor movement, keys,
// the edit's own undo stack and caret helpers. Faithful port of
// kit_core.c's bk_te_* (IME composition, drawing and masked width
// arrive with their users).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"strings"
	"sync"

	"github.com/emad-elsaid/bui-go/core"
)

// Text edit key results (TE_*).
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

// DeleteSelection is bk_te_delete_selection.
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

// TeKey is bk_te_key: Ctrl+Z/Y walk the edit's own undo stack, every
// other change is pushed.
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
	res := teKey(te, ctx, text, ks, mods)
	if res == TEChanged && before != te.Text {
		te.Undo.Push(te.Text, te.Caret)
	}
	return res
}

func teKey(te *TextEdit, ctx *Context, text, ks string, mods int) int {
	ctrl, shift := mods&Ctrl != 0, mods&Shift != 0
	if KeysymIs(ks, "ISO_Left_Tab") { // X11's Shift+Tab
		return TEPrev
	}
	if KeysymIs(ks, "Tab") {
		if shift {
			return TEPrev
		}
		return TENext // Blender: Tab edits the next field
	}
	if KeysymIs(ks, "Return") || KeysymIs(ks, "KP_Enter") {
		return TEConfirm
	}
	if KeysymIs(ks, "Escape") {
		return TECancel
	}
	a, b, hasSel := te.selection()
	if ctrl && (KeysymIs(ks, "a") || KeysymIs(ks, "c") || KeysymIs(ks, "x") || KeysymIs(ks, "v")) {
		switch {
		case KeysymIs(ks, "a"):
			te.Anchor, te.Caret = 0, te.Len
		case (KeysymIs(ks, "c") || KeysymIs(ks, "x")) && hasSel:
			if ctx != nil {
				ctx.clipboardSet(te.Text[a:b])
			}
			if KeysymIs(ks, "x") {
				te.DeleteSelection()
			}
		case KeysymIs(ks, "v"):
			if ctx != nil {
				// C inserts the (possibly empty) clipboard: an active
				// selection is still deleted
				te.insert(ctx.clipboardGet())
			}
		}
		return TEChanged
	}
	if KeysymIs(ks, "Left") {
		if hasSel && !shift {
			te.moveTo(a, false)
		} else {
			te.moveTo(teStep(te, te.Caret, false, ctrl), shift)
		}
		return TEChanged
	}
	if KeysymIs(ks, "Right") {
		if hasSel && !shift {
			te.moveTo(b, false)
		} else {
			te.moveTo(teStep(te, te.Caret, true, ctrl), shift)
		}
		return TEChanged
	}
	if KeysymIs(ks, "Home") || KeysymIs(ks, "Up") {
		te.moveTo(0, shift)
		return TEChanged
	}
	if KeysymIs(ks, "End") || KeysymIs(ks, "Down") {
		te.moveTo(te.Len, shift)
		return TEChanged
	}
	if KeysymIs(ks, "BackSpace") {
		if !te.DeleteSelection() && te.Caret > 0 {
			te.deleteRange(teStep(te, te.Caret, false, ctrl), te.Caret)
		}
		return TEChanged
	}
	if KeysymIs(ks, "Delete") {
		if !te.DeleteSelection() && te.Caret < te.Len {
			c := te.Caret
			te.deleteRange(c, teStep(te, c, true, ctrl))
		}
		return TEChanged
	}
	if text != "" && text[0] >= 0x20 && text[0] != 0x7f && !ctrl {
		te.insert(text)
		return TEChanged
	}
	return TENone
}

// TeIndexAt is bk_te_index_at: the byte index nearest the pixel.
func (rd *Renderer) TeIndexAt(te *TextEdit, px float32) int {
	px += te.Scroll
	prev := float32(0)

	i := 0
	for i < te.Len {
		nx := teStep(te, i, true, false)
		w := rd.maskedWidth(te.Text, nx, te.maskString(), false)
		if px < (prev+w)*0.5 {
			return i
		}
		prev = w
		i = nx
	}
	return te.Len
}

// TeClick is bk_te_click.
func (rd *Renderer) TeClick(te *TextEdit, px float32, extend bool) {
	te.moveTo(rd.TeIndexAt(te, px), extend)
}

// TeDrag is bk_te_drag.
func (rd *Renderer) TeDrag(te *TextEdit, px float32) {
	if te.Anchor < 0 {
		te.Anchor = te.Caret
	}
	te.Caret = rd.TeIndexAt(te, px)
}

// TeSelectWord is bk_te_select_word.
func TeSelectWord(te *TextEdit, index int) {
	a, b := core.StrCursorStepBoundsUTF8(te.Text, ClampI(index, 0, te.Len))
	if a == b {
		te.Anchor, te.Caret = 0, te.Len
	} else {
		te.Anchor, te.Caret = a, b
	}
}

// caretBlinkS is CARET_BLINK_S.
const caretBlinkS = 0.53

// TeCaretVisible is bk_te_caret_visible.
func (te *TextEdit) TeCaretVisible() bool {
	now := NowSeconds()
	if te.blinkT0 <= 0 || te.Caret != te.blinkCaret || te.Len != te.blinkLen {
		te.blinkT0 = now
		te.blinkCaret = te.Caret
		te.blinkLen = te.Len
	}
	return int((now-te.blinkT0)/caretBlinkS)&1 == 0
}

// TeNextToggle is bk_te_next_toggle.
func (te *TextEdit) TeNextToggle() float64 {
	now := NowSeconds()
	base := te.blinkT0 // 0 before the first blink, as the C
	return base + (float64(int((now-base)/caretBlinkS))+1)*caretBlinkS
}

func (te *TextEdit) maskString() string {
	if te.Mask == 0 {
		return ""
	}
	return string(te.Mask)
}

// MaskText is bk_mask_text: one mask string per rune.
func MaskText(s string, n int, mask string) string {
	if n < 0 || n > len(s) {
		n = len(s)
	}
	var b strings.Builder

	for i := 0; i < n; i++ {
		if s[i]&0xC0 != 0x80 {
			b.WriteString(mask)
		}
	}
	return b.String()
}

func (rd *Renderer) maskedWidth(s string, n int, mask string, bold bool) float32 {
	if mask == "" {
		return rd.TextWidth(s[:n], bold)
	}
	return rd.TextWidth(MaskText(s, n, mask), bold)
}

// TeDraw is bk_te_draw: selection, masked text, the IME composition at
// the caret, scroll and the caret.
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
	textPx := rd.maskedWidth(te.Text, te.Caret, mask, false)
	caretPx := textPx + rd.ImeCaretOffset(ime, false)
	if caretPx-te.Scroll > inner {
		te.Scroll = caretPx - inner
	} else if caretPx-te.Scroll < 0 {
		te.Scroll = caretPx
	}
	tx := float32(rect.Xmin+p) - te.Scroll
	h := float32(rect.H())
	rd.ClipPush(rect.Xmin+1, rect.Ymin, rect.W()-2, rect.H())
	if a, b, ok := te.selection(); ok {
		sx := tx + rd.maskedWidth(te.Text, a, mask, false)
		sw := rd.maskedWidth(te.Text, b, mask, false) - rd.maskedWidth(te.Text, a, mask, false)
		m := 0.15 * h
		rd.Fill(sx, float32(rect.Ymin)+m, sw, h-2*m, rd.Theme.Selection)
	}
	caret := ClampI(te.Caret, 0, len(te.Text))
	if len(ime.Text) > 0 { // text before the caret, the composite, the text after it
		cx := tx + textPx
		rd.TextOut(tx, rd.TextBaseline(*rect), te.Text[:caret], color, false)
		rd.TextOut(cx, rd.TextBaseline(*rect), ime.Text, color, false)
		rd.TextOut(cx+compW, rd.TextBaseline(*rect), te.Text[caret:], color, false)
		rd.ImeDrawUnderline(ime, cx, float32(rect.Ymax), float32(rect.W()), color, false)
	} else if mask != "" {
		rd.TextOut(tx, rd.TextBaseline(*rect), MaskText(te.Text, te.Len, mask), color, false)
	} else {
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

func (ctx *Context) clipboardGet() string {
	if ctx != nil {
		if s, ok := ctx.Host.ClipGet(); ok {
			return s
		}
	}
	globalClipboardMu.Lock()
	defer globalClipboardMu.Unlock()
	return globalClipboard
}

func (ctx *Context) clipboardSet(s string) {
	globalClipboardMu.Lock()
	globalClipboard = s
	globalClipboardMu.Unlock()
	if ctx != nil {
		ctx.Host.ClipSet(s)
	}
}

// ClipboardGet is BK_clipboard_get.
func (ctx *Context) ClipboardGet() string {
	return ctx.clipboardGet()
}

// ClipboardSet is BK_clipboard_set.
func (ctx *Context) ClipboardSet(s string) {
	ctx.clipboardSet(s)
}
