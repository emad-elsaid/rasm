//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// zwp_text_input_v3 IME: the double-buffered protocol events mapped onto
// Rasm's ImeEvent composition API.

package wayland

import (
	"math"

	"github.com/emad-elsaid/rasm"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	textinput "github.com/rajveermalviya/go-wayland/wayland/unstable/text-input-v3"
)

// imeApplier is the toolkit side of a done event, in protocol order.
type imeApplier interface {
	Start()
	Update(e rasm.ImeEvent)
	End()
	DeleteBefore(n int)
	DeleteAfter(n int)
}

// contextImeApplier applies a composition to one context.
type contextImeApplier struct{ ctx *rasm.Context }

func (k contextImeApplier) Start() {
	k.ctx.ImeEvent(rasm.ImeCompositionStart, nil)
}

func (k contextImeApplier) Update(e rasm.ImeEvent) {
	k.ctx.ImeEvent(rasm.ImeComposition, &e)
}

func (k contextImeApplier) End() {
	k.ctx.ImeEvent(rasm.ImeCompositionEnd, nil)
}

func (k contextImeApplier) DeleteBefore(n int) {
	k.ctx.ImeDeleteSurrounding(n, 0)
}

func (k contextImeApplier) DeleteAfter(n int) {
	k.ctx.ImeDeleteSurrounding(0, n)
}

// imeProtocol is the pending half of text-input-v3: events change a pending
// state that only applies on done, in the protocol's documented order.
type imeProtocol struct {
	preedit                string
	cursorBegin, cursorEnd int32
	commitText             string
	delBefore, delAfter    uint32
	composing              bool
}

// preeditString is the preedit_string event (double-buffered).
func (p *imeProtocol) preeditString(text string, begin, end int32) {
	p.preedit, p.cursorBegin, p.cursorEnd = text, begin, end
}

// commitString is the commit_string event (double-buffered).
func (p *imeProtocol) commitString(text string) {
	p.commitText = text
}

// deleteSurrounding is the delete_surrounding_text event (double-buffered).
func (p *imeProtocol) deleteSurrounding(before, after uint32) {
	p.delBefore, p.delAfter = before, after
}

// clearPending is the double buffer reset after done.
func (p *imeProtocol) clearPending() {
	p.preedit = ""
	p.cursorBegin, p.cursorEnd = 0, 0
	p.commitText = ""
	p.delBefore, p.delAfter = 0, 0
}

// preeditEvent is a preedit string as a Rasm composition event: the
// cursor_begin/end pair is the clause highlight, the caret is its end.
func (p *imeProtocol) preeditEvent(text string) rasm.ImeEvent {
	e := rasm.ImeEvent{Composite: text, CursorPos: -1, SelStart: -1, SelEnd: -1}
	if p.cursorBegin < 0 || int(p.cursorBegin) > len(text) {
		return e
	}

	e.CursorPos = int(p.cursorBegin)
	if p.cursorEnd >= 0 && p.cursorEnd != p.cursorBegin && int(p.cursorEnd) <= len(text) {
		e.SelStart, e.SelEnd = int(p.cursorBegin), int(p.cursorEnd)
		if e.SelStart > e.SelEnd {
			e.SelStart, e.SelEnd = e.SelEnd, e.SelStart
		}

		e.CursorPos = e.SelEnd
	}

	return e
}

// apply is the done event: replace the old preedit, delete surrounding
// text, insert the commit string, then start the new preedit.
func (p *imeProtocol) apply(a imeApplier) {
	text := p.preedit
	// an edit lands after the old preedit is gone
	editing := p.commitText != "" || p.delBefore > 0 || p.delAfter > 0
	if p.composing && (text == "" || editing) {
		a.End()

		p.composing = false
	}

	if p.delBefore > 0 {
		a.DeleteBefore(int(p.delBefore))
	}

	if p.delAfter > 0 {
		a.DeleteAfter(int(p.delAfter))
	}

	if p.commitText != "" {
		a.Update(rasm.ImeEvent{Result: p.commitText, CursorPos: -1, SelStart: -1, SelEnd: -1})
	}

	if text != "" {
		if !p.composing {
			a.Start()

			p.composing = true
		}

		a.Update(p.preeditEvent(text))
	}

	p.clearPending()
}

// cancel ends a composition the compositor will send no done for.
func (p *imeProtocol) cancel(a imeApplier) {
	if p.composing {
		a.End()
	}

	p.composing = false
	p.clearPending()
}

// imeRequests is the text-input-v3 request half *textinput.TextInput sends.
type imeRequests interface {
	Enable() error
	Disable() error
	Commit() error
	SetContentType(hint, purpose uint32) error
	SetCursorRectangle(x, y, width, height int32) error
}

// textInputDriver owns the seat's text input object and the enabled state.
type textInputDriver struct {
	ti    imeRequests
	win   *Window
	proto imeProtocol

	active   bool // text-input enter received
	enabled  bool // enable committed
	haveRect bool
	lastRect [4]int32
}

// setupTextInput creates the seat's text input object after both globals
// are known. A missing manager leaves the host without an IME.
func (h *hostState) setupTextInput() {
	if h.textInputManager == nil || h.seat == nil || h.textInput != nil {
		return
	}

	ti := &textInputProxy{h: h}
	h.display.Context().Register(ti)

	// get_text_input(new_id, seat) is opcode 1 (0 is destroy)
	if err := writeIDs(h.textInputManager, 1, ti.ID(), h.seat.ID()); err != nil {
		debugLog("text input: %v", err)
		h.display.Context().Unregister(ti)

		return
	}

	h.textInput = &textInputDriver{ti: ti}
}

// textInputProxy is zwp_text_input_v3 dispatched by hand: the generated
// client type-asserts the enter/leave surface, which panics for a surface
// already destroyed when a stale focus event arrives.
type textInputProxy struct {
	wl.BaseProxy
	h *hostState
}

func (t *textInputProxy) Dispatch(opcode uint32, fd int, data []byte) {
	d := t.h.textInput
	if d == nil {
		return
	}

	switch opcode {
	case 0: // enter(surface)
		s := t.h.surfaceByID(wl.Uint32(data[0:]))
		win := t.h.findWindow(s)

		if win == nil {
			return // a focus event for a surface already gone
		}

		t.h.post(func() { d.enter(win) })

	case 1: // leave(surface)
		s := t.h.surfaceByID(wl.Uint32(data[0:]))
		if s == nil {
			return // a stale leave for a surface already gone
		}

		t.h.post(func() { d.leave(t.h.findWindow(s)) })

	case 2: // preedit_string(text, cursor_begin, cursor_end)
		textLen := wl.PaddedLen(int(wl.Uint32(data[0:])))
		text := wl.String(data[4 : 4+textLen])
		begin := int32(wl.Uint32(data[4+textLen:]))
		end := int32(wl.Uint32(data[8+textLen:]))

		t.h.post(func() { d.proto.preeditString(text, begin, end) })

	case 3: // commit_string(text)
		textLen := wl.PaddedLen(int(wl.Uint32(data[0:])))
		text := wl.String(data[4 : 4+textLen])

		t.h.post(func() { d.proto.commitString(text) })

	case 4: // delete_surrounding_text(before_length, after_length)
		before, after := wl.Uint32(data[0:]), wl.Uint32(data[4:])

		t.h.post(func() { d.proto.deleteSurrounding(before, after) })

	case 5: // done(serial)
		t.h.post(func() { d.done() })
	}
}

// Enable is zwp_text_input_v3.enable.
func (t *textInputProxy) Enable() error {
	return writeIDs(t, 1)
}

// Disable is zwp_text_input_v3.disable.
func (t *textInputProxy) Disable() error {
	return writeIDs(t, 2)
}

// SetContentType is zwp_text_input_v3.set_content_type.
func (t *textInputProxy) SetContentType(hint, purpose uint32) error {
	return writeIDs(t, 5, hint, purpose)
}

// SetCursorRectangle is zwp_text_input_v3.set_cursor_rectangle.
func (t *textInputProxy) SetCursorRectangle(x, y, width, height int32) error {
	return writeIDs(t, 6, uint32(x), uint32(y), uint32(width), uint32(height))
}

// Commit is zwp_text_input_v3.commit.
func (t *textInputProxy) Commit() error {
	return writeIDs(t, 7)
}

// enter follows the compositor's text-input focus.
func (d *textInputDriver) enter(win *Window) {
	d.active = true
	d.win = win
	d.sync(win)
}

// leave follows the compositor's text-input focus loss.
func (d *textInputDriver) leave(win *Window) {
	if win != nil && d.win != nil && d.win != win {
		return
	}

	if d.win != nil {
		d.proto.cancel(contextImeApplier{ctx: d.win.ctx})
	}

	d.active, d.enabled, d.haveRect, d.win = false, false, false, nil
}

// keyboardFocus is the keyboard enter/leave half: a field only takes text
// while the seat's keyboard is on its surface.
func (d *textInputDriver) keyboardFocus(win *Window, active bool) {
	if !active {
		if d.enabled {
			_ = d.ti.Disable()
			d.commit()

			d.enabled = false
		}

		if d.win != nil {
			d.proto.cancel(contextImeApplier{ctx: d.win.ctx})
		}

		d.haveRect = false

		return
	}

	if d.active && d.win == win {
		d.sync(win)
	}
}

// close drops a composition whose window is closing; no requests after the
// surface is gone.
func (d *textInputDriver) close(win *Window) {
	if win != nil && d.win != nil && d.win != win {
		return
	}

	if d.win != nil {
		d.proto.cancel(contextImeApplier{ctx: d.win.ctx})
	}

	d.active, d.enabled, d.haveRect, d.win = false, false, false, nil
}

// done applies the double buffer and refreshes the compositor state.
func (d *textInputDriver) done() {
	if !d.active || d.win == nil {
		d.proto.clearPending()

		return
	}

	d.proto.apply(contextImeApplier{ctx: d.win.ctx})
	d.sync(d.win)
}

// sync tells the compositor whether the focused node takes text and where
// its caret is. It runs after draws and focus changes.
func (d *textInputDriver) sync(win *Window) {
	if d.ti == nil || !d.active || d.win != win {
		return
	}

	if win == nil || !win.IsOpen() {
		return
	}

	st, _ := win.ctx.ImeState()
	if st.Enabled == 0 {
		if d.enabled {
			_ = d.ti.Disable()
			d.commit()

			d.enabled, d.haveRect = false, false
		}

		return
	}

	rect := d.cursorRect(win, st)
	if !d.enabled {
		_ = d.ti.Enable()
		d.contentType(win)

		_ = d.ti.SetCursorRectangle(rect[0], rect[1], rect[2], rect[3])
		d.commit()

		d.enabled, d.haveRect, d.lastRect = true, true, rect

		return
	}

	if st.Restart != 0 || !d.haveRect || rect != d.lastRect {
		d.contentType(win)

		_ = d.ti.SetCursorRectangle(rect[0], rect[1], rect[2], rect[3])
		d.commit()

		d.haveRect, d.lastRect = true, rect
	}
}

// contentType marks a multiline field, so the IME does not commit Return.
func (d *textInputDriver) contentType(win *Window) {
	hint := textinput.TextInputContentHintNone
	if f := win.ctx.Focus; f != nil && f.Meta.Has(rasm.CapMultilineInput) {
		hint |= textinput.TextInputContentHintMultiline
	}

	_ = d.ti.SetContentType(uint32(hint), uint32(textinput.TextInputContentPurposeNormal))
}

// commit applies the buffered enable/disable and state requests.
func (d *textInputDriver) commit() {
	_ = d.ti.Commit()
}

// cursorRect is the focused caret in surface-local pixels: the widgets'
// caret rect is in raster pixels, over the buffer scale.
func (d *textInputDriver) cursorRect(win *Window, st rasm.ImeState) [4]int32 {
	win.mu.Lock()

	scale := float64(win.rscale)
	win.mu.Unlock()

	if scale <= 0 {
		scale = 1
	}

	x := int32(math.Round(float64(st.CaretX) / scale))
	y := int32(math.Round(float64(st.CaretY) / scale))
	w := max(1, int32(math.Round(float64(st.CaretW)/scale)))
	h := max(1, int32(math.Round(float64(st.CaretH)/scale)))

	return [4]int32{x, y, w, h}
}

// imeSync is the host's after-render nudge for the entered surface.
func (h *hostState) imeSync(win *Window) {
	if h.textInput != nil {
		h.textInput.sync(win)
	}
}

// imeKeyboardFocus forwards keyboard focus changes.
func (h *hostState) imeKeyboardFocus(win *Window, active bool) {
	if h.textInput != nil {
		h.textInput.keyboardFocus(win, active)
	}
}

var _ wl.Dispatcher = (*textInputProxy)(nil)
