// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

// IMEPlacer refreshes geometry for the focused editor and inline editors already open at mount.
type IMEPlacer interface {
	PlaceIME(rd *Renderer)
}

// IMEObserver positions controls after editors publish their geometry.
type IMEObserver interface {
	PlaceIMEControls(rd *Renderer)
}

// IME coordinates platform input with the focused editor.
type IME struct {
	ctx  *Context
	last imeCtxState
}

// imeCtxState caches the last state reported to the platform.
type imeCtxState struct {
	node  *Base
	state ImeState
}

// IME events mark the start, update and end of a composition.
const (
	ImeCompositionStart = iota
	ImeComposition
	ImeCompositionEnd
)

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
		if c, ok := f.widget.(SelectionDeleter); ok {
			c.DeleteSelection()
		}
	case ImeComposition:
		imeCompSet(c, e)

		if e != nil && e.Result != "" {
			m.deliverResult(e.Result, c.Composing)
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

// Commit inserts any unfinished composition without ending the edit.
func (m *IME) Commit() {
	if value := m.takePending(); value != "" {
		m.deliverResult(value, true)
	}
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

	c, ok := f.widget.(SurroundingDeleter)

	return ok && c.DeleteSurrounding(before, after)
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

func (m *IME) deliverResult(value string, composing bool) {
	ctx := m.ctx
	layer, hover := ctx.TouchLayer(), ctx.HoverLayer()

	ctx.inputEntry(func() int { return ctx.inKey(value, "", 0, composing) })
	ctx.dismissOriginalHover(hover)

	if layer != nil && ctx.TouchLayer() == layer {
		ctx.dismissTouchForInput()
	}
}

func (m *IME) takePending() string {
	c := imeComp(m.ctx.Focus)
	if c == nil || !c.Composing || len(c.Text) == 0 {
		return ""
	}

	value := c.Text

	c.Composing = false
	imeCompSet(c, nil)

	return value
}

// The caller dismisses the original hover after finishing any deferred edit.
func (m *IME) commitPending() *Base {
	value := m.takePending()
	if value == "" {
		return nil
	}

	ctx := m.ctx
	hover := ctx.HoverLayer()

	ctx.inputEntry(func() int { return ctx.inKey(value, "", 0, true) })

	return hover
}

func (m *IME) mount(n *Base) {
	if m.ctx == nil {
		return
	}

	_, observer := n.widget.(IMEObserver)
	if (observer || activeIMEPlacer(n) != nil) && n.Ctx() == m.ctx && !slices.Contains(m.ctx.imeListeners, n) {
		m.ctx.imeListeners = append(m.ctx.imeListeners, n)
	}
}

func (m *IME) unmount(n *Base) {
	if m.ctx == nil {
		return
	}

	for i, listener := range slices.Backward(m.ctx.imeListeners) {
		if listener.IsWithin(n) {
			m.ctx.imeListeners = slices.Concat(m.ctx.imeListeners[:i], m.ctx.imeListeners[i+1:])
		}
	}
}

func (m *IME) place(rd *Renderer) {
	ctx := m.ctx
	if ctx == nil || ctx.closed || rd == nil {
		return
	}

	focus := ctx.Focus
	if ctx.canInteract(focus) {
		if placer, ok := focus.widget.(IMEPlacer); ok {
			placeIME(focus, rd, placer.PlaceIME)
		}
	}

	listeners := ctx.imeListeners
	for _, listener := range listeners {
		if ctx.closed || ctx.Focus != focus {
			return
		}

		if listener == focus || !ctx.canInteract(listener) {
			continue
		}

		placer := activeIMEPlacer(listener)
		if placer != nil && ctx.Focus == focus && ctx.canInteract(listener) {
			placeIME(listener, rd, placer.PlaceIME)
		}
	}

	if ctx.closed || ctx.Focus != focus {
		return
	}

	ctx.activeTouch()

	for _, control := range listeners {
		if ctx.closed || ctx.Focus != focus {
			return
		}

		if observer, ok := control.widget.(IMEObserver); ok && ctx.canInteract(control) {
			placeIME(control, rd, observer.PlaceIMEControls)
		}
	}
}

func activeIMEPlacer(n *Base) IMEPlacer {
	editor, ok := n.widget.(interface {
		IMEPlacer
		ActiveEdit() *text.Editor
	})
	if !ok || editor.ActiveEdit() == nil {
		return nil
	}

	return editor
}

func placeIME(n *Base, rd *Renderer, place func(*Renderer)) {
	view, font := rd.ViewScale, rd.TextScale

	rd.ViewScale, rd.TextScale = n.layoutScale, n.layoutFont

	defer func() { rd.ViewScale, rd.TextScale = view, font }()

	place(rd)
}

// imeCompSet stores the composition text, cursor and target clause.
func imeCompSet(c *text.Composition, e *ImeEvent) {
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
func imeComp(n *Base) *text.Composition {
	if n == nil || !n.Enabled() {
		return nil
	}

	if c, ok := n.widget.(IMEProvider); ok {
		return c.Ime()
	}

	return nil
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
	// Before placement, use the field bounds.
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
