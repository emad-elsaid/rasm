//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"unicode"
	"unicode/utf8"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/input"
)

func track(view objc.ID) {
	const enterExitActiveInVisibleRect = 1 | 0x20 | 0x200

	area := send(send(class("NSTrackingArea"), "alloc"), "initWithRect:options:owner:userInfo:",
		rect{}, enterExitActiveInVisibleRect, view, 0)
	send(view, "addTrackingArea:", area)
	send(area, "release")
}

func mouse(view objc.ID, _ objc.SEL, e objc.ID) {
	w := windowFor(view)
	if w == nil {
		return
	}

	p := get[point](e, "locationInWindow")
	x, y := pointer(p.X, p.Y, w.scale, w.height)
	flags := get[uint64](e, "modifierFlags")
	w.dispatchMouse(e, x, y, flags)
}

func key(view objc.ID, sel objc.SEL, e objc.ID) {
	w := windowFor(view)
	if w == nil {
		return
	}

	flags := get[uint64](e, "modifierFlags")
	mods := modifiers(flags)
	name := keyName(get[uint16](e, "keyCode"), goString(send(e, "charactersIgnoringModifiers")))

	if sel == objc.RegisterName("keyUp:") {
		w.ctx.KeyRelease(name, mods)

		return
	}

	if flags&(1<<20) != 0 && (name == "w" || name == "q") {
		send(w.id, "performClose:", 0)

		return
	}

	if mods&input.Ctrl == 0 && w.ctx.IME.TextFocus() {
		w.command = false

		send(view, "interpretKeyEvents:", send(class("NSArray"), "arrayWithObject:", e))

		if !w.command || !w.IsOpen() {
			return
		}

		w.ctx.Key("", name, mods)

		return
	}

	s := goString(send(e, "characters"))
	r, _ := utf8.DecodeRuneInString(s)

	if mods&input.Ctrl != 0 || unicode.IsControl(r) || (r >= 0xf700 && r <= 0xf8ff) {
		s = ""
	}

	w.ctx.Key(s, name, mods)
}

func readPasteboard(p objc.ID) (string, bool) {
	s := send(p, "stringForType:", str("public.utf8-plain-text"))

	return goString(s), s != 0
}

func writePasteboard(p objc.ID, s string) {
	send(p, "clearContents")
	send(p, "setString:forType:", str(s), str("public.utf8-plain-text"))
}
