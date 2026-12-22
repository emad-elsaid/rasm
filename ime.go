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

// imeCtxState caches the last state reported to the platform.
type imeCtxState struct {
	node  *Base
	state ImeState
}
