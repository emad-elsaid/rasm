// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// IME events mark the start, update and end of a composition.
const (
	ImeCompositionStart = iota
	ImeComposition
	ImeCompositionEnd
)

// IME coordinates platform input with the focused editor.
type IME struct {
	ctx  *Context
	last imeCtxState
}

// Event forwards a platform composition event to the focused editor.
func (m *IME) Event(typ int, e *ImeEvent) int {
	ctx := m.ctx
	f := ctx.Focus
	c := imeComp(f)

	if c == nil {
		return 0
	}

	switch typ {
	case ImeCompositionStart:
		c.Composing = true
		imeCompSet(c, nil)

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
		imeCompSet(c, nil)
	default:
		return 0
	}

	f.Invalidate()

	return 1
}

// Commit inserts any unfinished composition when editing ends.
func (m *IME) Commit() {
	ctx := m.ctx
	f := ctx.Focus
	c := imeComp(f)

	if c == nil || !c.Composing || len(c.Text) == 0 {
		return
	}

	text := c.Text

	c.Composing = false
	imeCompSet(c, nil)
	ctx.Key(text, "", 0)
}

// Composing reports whether the focused editor has an active composition.
func (m *IME) Composing() bool {
	c := imeComp(m.ctx.Focus)

	return c != nil && c.Composing
}

// TextFocus is whether the focused node takes IME text.
func (m *IME) TextFocus() bool {
	return imeComp(m.ctx.Focus) != nil
}

// DeleteSurrounding deletes a byte range around the caret without splitting runes.
func (m *IME) DeleteSurrounding(before, after int) bool {
	ctx := m.ctx
	f := ctx.Focus

	if imeComp(f) == nil || (before <= 0 && after <= 0) {
		return false
	}

	// Widgets handle deletion directly; edit fields use the key path for undo and live changes.
	te := activeEdit(f)
	if te == nil {
		c, ok := f.Widget.(SurroundingDeleter)

		return ok && c.DeleteSurrounding(before, after)
	}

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

// State returns the platform state and whether it changed since the last call.
func (m *IME) State() (ImeState, bool) {
	next := focusedImeState(m.ctx)
	changed := next != m.last
	restart := next.node != nil && next.node != m.last.node

	m.last = next

	// Restart is a one-shot signal, not part of the cached state.
	next.state.Restart = scalar.Btoi(restart)

	return next.state, changed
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
