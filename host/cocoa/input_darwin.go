//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"unicode"
	"unicode/utf8"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
)

func track(view objc.ID) {
	const enterExitActiveInVisibleRect = 1 | 0x20 | 0x200

	area := send(send(class("NSTrackingArea"), "alloc"), "initWithRect:options:owner:userInfo:",
		rect{}, enterExitActiveInVisibleRect, view, 0)
	send(view, "addTrackingArea:", area)
	send(area, "release")
}

func mouse(view objc.ID, _ objc.SEL, e objc.ID) {
	w := app.windows[view]
	if w == nil {
		return
	}

	p := get[point](e, "locationInWindow")
	x, y := pointer(p.X, p.Y, w.scale, w.height)
	flags := get[uint64](e, "modifierFlags")
	w.dispatchMouse(e, x, y, flags)
}

func (w *Window) dispatchMouse(e objc.ID, x, y int, flags uint64) {
	mods := modifiers(flags)
	ctx := w.ctx

	switch get[int](e, "type") {
	case 1:
		w.controlClick = flags&(1<<18) != 0
		if w.controlClick {
			ctx.ContextMenu(x, y, mods&^rasm.Ctrl)

			return
		}

		ctx.Press(x, y, mods|rasm.Button1)
	case 2:
		if w.controlClick {
			w.controlClick = false

			ctx.Button(x, y, 3, true, mods&^rasm.Ctrl)

			return
		}

		ctx.Release(x, y, mods)
	case 3:
		ctx.ContextMenu(x, y, mods)
	case 4:
		ctx.Button(x, y, 3, true, mods)
	case 5:
		ctx.Motion(x, y, mods)
	case 7:
		ctx.Motion(x, y, mods|rasm.Button3)
	case 6:
		if w.controlClick {
			ctx.Motion(x, y, mods&^rasm.Ctrl|rasm.Button3)

			return
		}

		ctx.Motion(x, y, mods|rasm.Button1)
	case 9:
		ctx.Motion(-100000, -100000, mods)
	case 22:
		dx, dy := get[float64](e, "scrollingDeltaX"), get[float64](e, "scrollingDeltaY")
		if get[bool](e, "hasPreciseScrollingDeltas") {
			dx, dy = dx/40, dy/40
		}

		ctx.Scroll(x, y, float32(-dx), float32(dy), mods)
	case 25, 26:
		ctx.Button(x, y, 2, get[int](e, "type") == 26, mods)
	case 27:
		ctx.Motion(x, y, mods|rasm.Button2)
	}
}

func key(view objc.ID, sel objc.SEL, e objc.ID) {
	w := app.windows[view]
	if w == nil {
		return
	}

	flags := get[uint64](e, "modifierFlags")
	mods := modifiers(flags)
	name := keyName(get[uint16](e, "keyCode"), text(send(e, "charactersIgnoringModifiers")))

	if sel == objc.RegisterName("keyUp:") {
		w.ctx.KeyRelease(name, mods)

		return
	}

	if flags&(1<<20) != 0 && (name == "w" || name == "q") {
		send(w.id, "performClose:", 0)

		return
	}

	if mods&rasm.Ctrl == 0 && w.ctx.ImeTextFocus() {
		w.command = false

		send(view, "interpretKeyEvents:", send(class("NSArray"), "arrayWithObject:", e))

		if !w.command || !w.IsOpen() {
			return
		}

		w.ctx.Key("", name, mods)

		return
	}

	s := text(send(e, "characters"))
	r, _ := utf8.DecodeRuneInString(s)

	if mods&rasm.Ctrl != 0 || unicode.IsControl(r) || (r >= 0xf700 && r <= 0xf8ff) {
		s = ""
	}

	w.ctx.Key(s, name, mods)
}

// ClipGet reads plain UTF-8 text from the general pasteboard.
func (w *Window) ClipGet() (string, bool) {
	defer pool()()

	return readPasteboard(send(class("NSPasteboard"), "generalPasteboard"))
}

func readPasteboard(p objc.ID) (string, bool) {
	s := send(p, "stringForType:", str("public.utf8-plain-text"))

	return text(s), s != 0
}

// ClipSet replaces the general pasteboard with plain text.
func (w *Window) ClipSet(s string) {
	defer pool()()

	writePasteboard(send(class("NSPasteboard"), "generalPasteboard"), s)
}

func writePasteboard(p objc.ID, s string) {
	send(p, "clearContents")
	send(p, "setString:forType:", str(s), str("public.utf8-plain-text"))
}

// SetCursor selects the closest standard AppKit cursor.
func (w *Window) SetCursor(cursor int) {
	name := "arrowCursor"

	switch cursor {
	case rasm.CursorEW:
		name = "resizeLeftRightCursor"
	case rasm.CursorNS:
		name = "resizeUpDownCursor"
	case rasm.CursorText:
		name = "IBeamCursor"
	case rasm.CursorHand:
		name = "pointingHandCursor"
	case rasm.CursorCrosshair:
		name = "crosshairCursor"
	case rasm.CursorMove:
		name = "openHandCursor"
	case rasm.CursorNotAllowed:
		name = "operationNotAllowedCursor"
	}

	send(send(class("NSCursor"), name), "set")
}

// Warp leaves the system pointer in place.
func (w *Window) Warp(int, int) {}
