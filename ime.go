// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "unicode/utf8"

// ImeEvent carries committed and in-progress text from the platform input method.
type ImeEvent struct {
	Result    string // text the IME committed (UTF-8), "" = none
	Composite string // text still being composed, "" = none
	CursorPos int    // the IME's caret as a byte offset in Composite, -1 = none
	SelStart  int    // the clause being converted, bytes in Composite, -1 = none
	SelEnd    int
}

// IME events mark the start, update and end of a composition.
const (
	ImeCompositionStart = iota
	ImeComposition
	ImeCompositionEnd
)

// ImeState tells the platform when to enable the IME and where to position its candidate window.
type ImeState struct {
	Enabled int // a field takes text: the IME should be on
	Restart int // another field began being edited: end, then begin
	X, Y    int // candidate window position in window pixels
	// the focused caret in window pixels, for text-input cursor rectangles
	CaretX, CaretY, CaretW, CaretH int
}

// ImeComp tracks an editable node's composition, caret and candidate window.
type ImeComp struct {
	Text       string // composite string (UTF-8), "" = none
	Cursor     int    // IME caret as a byte offset in Text, -1 = none
	SelStart   int    // the clause being converted, bytes in Text, -1 = none
	SelEnd     int
	Composing  bool // between composition start and end
	CandX      int  // where the last draw wants the candidate window
	CandY      int
	CandValid  bool
	CaretX     int // caret rectangle reported by the last draw
	CaretY     int
	CaretW     int
	CaretH     int
	CaretValid bool
	anchor     Rect
}

// SetAnchor records the fixed selection endpoint in window pixels, or an empty rect for a caret.
func (c *ImeComp) SetAnchor(r Rect) {
	c.anchor = r
}

// shared: all composition resets use -1 for absent cursor and selection offsets.
var imeNone = ImeEvent{CursorPos: -1, SelStart: -1, SelEnd: -1}

// imeCompSet stores the composition text, cursor and target clause.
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

// ImeCaretOffset returns the width in pixels of the composed text before the IME caret.
func (rd *Renderer) ImeCaretOffset(c *ImeComp, bold bool) float32 {
	if len(c.Text) == 0 || c.Cursor < 0 {
		return 0
	}

	return rd.TextWidth(c.Text[:min(c.Cursor, len(c.Text))], bold)
}

// ImeDrawUnderline underlines composed text with a thicker line under the clause being converted.
func (rd *Renderer) ImeDrawUnderline(c *ImeComp, x, bottom, clipW float32, color [4]uint8, bold bool) {
	if len(c.Text) == 0 {
		return
	}

	y := bottom - 6
	w := min(rd.TextWidth(c.Text, bold), clipW-2)
	rd.Fill(FloorF(x), y-1, w, 1, color)

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		sx := x + rd.TextWidth(c.Text[:c.SelStart], bold)
		sw := rd.TextWidth(c.Text[c.SelStart:c.SelEnd], bold)
		rd.Fill(FloorF(sx), y-2, min(sw, clipW-2), 2, color)
	}
}

// ImeSetCandidate records the candidate window position in window pixels.
func ImeSetCandidate(c *ImeComp, x, y int) {
	c.CandX, c.CandY = x, y
	c.CandValid = true
}

// ImeSetCaret records the caret rect for text-input-v3's cursor rectangle.
func ImeSetCaret(c *ImeComp, x, y, w, h int) {
	c.CaretX, c.CaretY, c.CaretW, c.CaretH = x, y, max(1, w), max(1, h)
	c.CaretValid = true
}

// imeComp returns the active composition state or nil for nodes that reject IME input.
func imeComp(n *Base) *ImeComp {
	if n == nil || !n.Enabled() {
		return nil
	}

	if activeEdit(n) != nil {
		// number fields, passwords and hotkey fields take no IME
		if activeEdit(n).Mask != 0 || n.Has(CapNoIme) {
			return nil
		}

		return &activeEdit(n).Ime
	}

	if n.Has(CapMultilineInput) {
		if c, ok := n.Widget.(IMEProvider); ok {
			return c.Ime()
		}
	}

	return nil
}

// ImeEvent forwards a platform composition event to the focused editor.
func (ctx *Context) ImeEvent(typ int, e *ImeEvent) int {
	return ctx.text.compose(ctx, typ, e)
}

func (t *textInteraction) compose(ctx *Context, typ int, e *ImeEvent) int {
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
		if activeEdit(f) != nil {
			activeEdit(f).DeleteSelection()
		} else if c, ok := f.Widget.(SelectionDeleter); ok {
			c.DeleteSelection()
		}
	case ImeComposition:
		imeCompSet(c, e)

		if e != nil && e.Result != "" {
			// Use the key path so committed text supports undo and live change notifications.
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

// ImeCommit inserts any unfinished composition when editing ends.
func (ctx *Context) ImeCommit() {
	ctx.text.commit(ctx)
}

func (t *textInteraction) commit(ctx *Context) {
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

// ImeComposing reports whether the focused editor has an active composition.
func (ctx *Context) ImeComposing() bool {
	c := imeComp(ctx.Focus)

	return c != nil && c.Composing
}

// ImeTextFocus is whether the focused node takes IME text.
func (ctx *Context) ImeTextFocus() bool {
	return imeComp(ctx.Focus) != nil
}

// ImeDeleteSurrounding deletes a byte range around the caret without splitting runes.
func (ctx *Context) ImeDeleteSurrounding(before, after int) bool {
	return ctx.text.deleteSurrounding(ctx, before, after)
}

func (t *textInteraction) deleteSurrounding(ctx *Context, before, after int) bool {
	f := ctx.Focus
	if imeComp(f) == nil || (before <= 0 && after <= 0) {
		return false
	}

	// Widgets handle deletion directly; edit fields use the key path for undo and live changes.
	if activeEdit(f) == nil {
		c, ok := f.Widget.(SurroundingDeleter)

		return ok && c.DeleteSurrounding(before, after)
	}

	te := activeEdit(f)
	a, b := imeRuneRange(te.Text, te.Caret, before, after)
	nb := utf8.RuneCountInString(te.Text[a:te.Caret])
	na := utf8.RuneCountInString(te.Text[te.Caret:b])

	te.Anchor = -1 // surrounding deletion ignores the selection

	for range nb {
		ctx.Key("", "BackSpace", 0)
	}

	for range na {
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

func focusedImeState(ctx *Context) imeCtxState {
	f := ctx.Focus
	c := imeComp(f)

	var next imeCtxState

	if c == nil {
		return next
	}

	next.node = f

	s := &next.state

	s.Enabled = 1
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

	return next
}

// ImeState returns the platform state and whether it changed since the last call.
func (ctx *Context) ImeState() (ImeState, bool) {
	return ctx.text.syncIME(focusedImeState(ctx))
}

func (t *textInteraction) syncIME(next imeCtxState) (ImeState, bool) {
	changed := next != t.ime
	restart := next.node != nil && next.node != t.ime.node

	t.ime = next

	// Restart is a one-shot signal, not part of the cached state.
	next.state.Restart = Btoi(restart)

	return next.state, changed
}

// imeCtxState caches the last state reported to the platform.
type imeCtxState struct {
	node  *Base
	state ImeState
}
