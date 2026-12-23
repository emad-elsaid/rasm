// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "unicode/utf8"

// IME events mark the start, update and end of a composition.
const (
	ImeCompositionStart = iota
	ImeComposition
	ImeCompositionEnd
)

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
