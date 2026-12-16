// Input methods (IME), the platform independent half. Blender's text
// button IME handling and widget_draw_text_ime_underline. Faithful port
// of upstream kit/intern/kit_ime.c.
//
// Nothing here runs unless a host calls ImeEvent / ImeState, so hosts
// without an IME are unaffected.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "unicode/utf8"

// ImeEvent is BKImeEvent: what the platform's composition reports.
type ImeEvent struct {
	Result    string // text the IME committed (UTF-8), "" = none
	Composite string // text still being composed, "" = none
	CursorPos int    // the IME's caret as a byte offset in Composite, -1 = none
	SelStart  int    // the clause being converted, bytes in Composite, -1 = none
	SelEnd    int
}

// IME composition event types (BK_IME_COMPOSITION_*).
const (
	ImeCompositionStart = iota
	ImeComposition
	ImeCompositionEnd
)

// ImeState is BKImeState: what the host tells the platform.
type ImeState struct {
	Enabled int // a field takes text: the IME should be on
	Restart int // another field began being edited: end, then begin
	X, Y    int // candidate window position in window pixels
	// the focused caret in window pixels, for text-input cursor rectangles
	CaretX, CaretY, CaretW, CaretH int
}

// ImeComp is BKImeComp: the composition state shared by every editable node.
type ImeComp struct {
	Text       string // composite string (UTF-8), "" = none
	Cursor     int    // IME caret as a byte offset in Text, -1 = none
	SelStart   int    // the clause being converted, bytes in Text, -1 = none
	SelEnd     int
	Composing  bool // between START and END
	CandX      int  // where the last draw wants the candidate window
	CandY      int
	CandValid  bool
	CaretX     int // the caret rect the last draw reported (W3 host)
	CaretY     int
	CaretW     int
	CaretH     int
	CaretValid bool
}

var imeNone = ImeEvent{CursorPos: -1, SelStart: -1, SelEnd: -1}

// imeCompSet is bk_ime_comp_set: stores a composition event's text,
// cursor and target clause.
func imeCompSet(c *ImeComp, e *ImeEvent) {
	s := ""
	if e != nil {
		s = e.Composite
	}
	c.Text = s
	n := len(s)
	c.Cursor, c.SelStart, c.SelEnd = -1, -1, -1
	if n != 0 && e != nil {
		c.Cursor = e.CursorPos
		c.SelStart = e.SelStart
		c.SelEnd = e.SelEnd
	}
}

// ImeCaretOffset is bk_ime_caret_offset: the composite's width up to the
// IME caret, in pixels.
func (rd *Renderer) ImeCaretOffset(c *ImeComp, bold bool) float32 {
	if len(c.Text) == 0 || c.Cursor < 0 {
		return 0
	}
	return rd.TextWidth(c.Text[:min(c.Cursor, len(c.Text))], bold)
}

// ImeDrawUnderline is bk_ime_draw_underline: Blender's
// widget_draw_text_ime_underline.
func (rd *Renderer) ImeDrawUnderline(c *ImeComp, x, bottom, clipW float32, color [4]uint8, bold bool) {
	if len(c.Text) == 0 {
		return
	}
	y := bottom - 6 // rect->ymin + 6 * U.pixelsize, measured from the top here
	w := min(rd.TextWidth(c.Text, bold), clipW-2)
	rd.Fill(FloorF(x), y-1, w, 1, color)
	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		// the thick line: the clause being converted
		sx := x + rd.TextWidth(c.Text[:c.SelStart], bold)
		sw := rd.TextWidth(c.Text[c.SelStart:c.SelEnd], bold)
		rd.Fill(FloorF(sx), y-2, min(sw, clipW-2), 2, color)
	}
}

// ImeSetCandidate is bk_ime_set_candidate.
func ImeSetCandidate(c *ImeComp, x, y int) {
	c.CandX, c.CandY = x, y
	c.CandValid = true
}

// ImeSetCaret records the caret rect for text-input-v3's cursor rectangle.
func ImeSetCaret(c *ImeComp, x, y, w, h int) {
	c.CaretX, c.CaretY, c.CaretW, c.CaretH = x, y, max(1, w), max(1, h)
	c.CaretValid = true
}

// imeComp is bk_ime_comp: the composition of the node being edited.
func imeComp(n *Node) *ImeComp {
	if n == nil || !n.Enabled() {
		return nil
	}
	if n.Edit != nil {
		// number fields, passwords and hotkey fields take no IME
		if n.Edit.Mask != 0 || n.Has(CapNoIme) {
			return nil
		}
		return &n.Edit.Ime
	}
	if n.Has(CapMultilineInput) {
		if c, ok := n.Widget.(IMEProvider); ok {
			return c.Ime()
		}
	}
	return nil
}

// ImeEvent is BK_ime_event: forward the platform's composition event.
func (ctx *Context) ImeEvent(typ int, e *ImeEvent) int {
	f := ctx.Focus
	c := imeComp(f)
	if c == nil {
		return 0
	}
	switch typ {
	case ImeCompositionStart:
		c.Composing = true
		imeCompSet(c, &imeNone)
		// the composition replaces the selection
		if f.Edit != nil {
			f.Edit.DeleteSelection()
		} else if c, ok := f.Widget.(SelectionDeleter); ok {
			c.DeleteSelection()
		}
	case ImeComposition:
		imeCompSet(c, e)
		if e != nil && e.Result != "" {
			// committed text goes in as typed text: the node's own key
			// path inserts it, undoes it and reports a live change
			was := c.Composing
			c.Composing = false
			ctx.Key(e.Result, "", 0)
			c.Composing = was
		}
	case ImeCompositionEnd:
		c.Composing = false
		imeCompSet(c, &imeNone)
	default:
		return 0
	}
	Invalidate(f)
	return 1
}

// ImeCommit is bk_ime_commit: an edit that ends while composing keeps the
// composite (Blender inserts it on a click outside).
func (ctx *Context) ImeCommit() {
	f := ctx.Focus
	c := imeComp(f)
	if c == nil || !c.Composing || len(c.Text) == 0 {
		return
	}
	text := c.Text
	c.Composing = false
	imeCompSet(c, &imeNone)
	ctx.Key(text, "", 0)
}

// imeSwallowKey is bk_ime_swallow_key: while composing, typed text and
// Escape belong to the IME.
func (ctx *Context) imeSwallowKey(text, keysym string) bool {
	c := imeComp(ctx.Focus)
	return c != nil && c.Composing && (text != "" || KeysymIs(keysym, "Escape"))
}

// ImeComposing is BK_ime_composing.
func (ctx *Context) ImeComposing() bool {
	c := imeComp(ctx.Focus)
	return c != nil && c.Composing
}

// ImeTextFocus is whether the focused node takes IME text.
func (ctx *Context) ImeTextFocus() bool { return imeComp(ctx.Focus) != nil }

// ImeDeleteSurrounding is text-input delete_surrounding_text: remove up to
// before bytes before the caret and after bytes after it. Edit fields delete
// through the key path, so undo and live changes still apply; widgets keep
// their own hook.
func (ctx *Context) ImeDeleteSurrounding(before, after int) bool {
	f := ctx.Focus
	if imeComp(f) == nil || (before <= 0 && after <= 0) {
		return false
	}
	if f.Edit == nil {
		c, ok := f.Widget.(SurroundingDeleter)
		return ok && c.DeleteSurrounding(before, after)
	}
	te := f.Edit
	a, b := imeRuneRange(te.Text, te.Caret, before, after)
	nb := utf8.RuneCountInString(te.Text[a:te.Caret])
	na := utf8.RuneCountInString(te.Text[te.Caret:b])
	te.Anchor = -1 // surrounding deletion ignores the selection
	for i := 0; i < nb; i++ {
		ctx.Key("", "BackSpace", 0)
	}
	for i := 0; i < na; i++ {
		ctx.Key("", "Delete", 0)
	}
	return nb+na > 0
}

// imeRuneRange clamps a caret's before/after byte window to rune starts.
func imeRuneRange(s string, caret, before, after int) (a, b int) {
	caret = min(max(caret, 0), len(s))
	a, b = max(0, caret-before), min(len(s), caret+after)
	for a < caret && a > 0 && !utf8.RuneStart(s[a]) {
		a++
	}
	for b > caret && b < len(s) && !utf8.RuneStart(s[b]) {
		b--
	}
	return a, b
}

// ImeState is BK_ime_state: fills state, returns non-zero when what the
// host tells the platform changed.
func (ctx *Context) ImeState(state *ImeState) int {
	f := ctx.Focus
	c := imeComp(f)
	s := ImeState{}
	if c != nil {
		s.Enabled = 1
		s.Restart = Btoi(f != ctx.ime.node)
		// before the first draw of a field: just below it
		if c.CandValid {
			s.X, s.Y = c.CandX, c.CandY
		} else {
			s.X, s.Y = f.X, f.Y+f.H+1
		}
		if c.CaretValid {
			s.CaretX, s.CaretY, s.CaretW, s.CaretH = c.CaretX, c.CaretY, c.CaretW, c.CaretH
		} else {
			h := f.H
			if ctx.RD != nil {
				h = min(h, int(ctx.RD.LineHeight()))
			}
			s.CaretX, s.CaretY, s.CaretW, s.CaretH = f.X, f.Y, 1, max(1, h)
		}
	}
	changed := s.Enabled != ctx.ime.enabled || s.Restart != 0 || s.X != ctx.ime.x || s.Y != ctx.ime.y ||
		s.CaretX != ctx.ime.caretX || s.CaretY != ctx.ime.caretY ||
		s.CaretW != ctx.ime.caretW || s.CaretH != ctx.ime.caretH
	if c != nil {
		ctx.ime.node = f
	} else {
		ctx.ime.node = nil
	}
	ctx.ime.enabled = s.Enabled
	ctx.ime.x, ctx.ime.y = s.X, s.Y
	ctx.ime.caretX, ctx.ime.caretY = s.CaretX, s.CaretY
	ctx.ime.caretW, ctx.ime.caretH = s.CaretW, s.CaretH
	*state = s
	return Btoi(changed)
}

// imeCtxState is the C Context's ime struct: what ImeState last reported.
type imeCtxState struct {
	node           *Node
	enabled        int
	x, y           int
	caretX, caretY int
	caretW, caretH int
}
