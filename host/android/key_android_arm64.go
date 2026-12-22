// SPDX-License-Identifier: GPL-3.0-or-later

package android

import "github.com/emad-elsaid/rasm"

func (w *Window) key(action, meta uint64) {
	mods := 0
	if meta&1 != 0 {
		mods |= rasm.Shift
	}

	if meta&2 != 0 {
		mods |= rasm.Alt
	}

	if meta&4096 != 0 {
		mods |= rasm.Ctrl
	}

	code := uint32(action & 0xffffffff)
	key := map[uint32]string{
		19: "Up", 20: "Down", 21: "Left", 22: "Right", 61: "Tab", 62: "space", 66: "Return",
		67: "BackSpace", 111: "Escape", 112: "Delete", 122: "Home", 123: "End",
	}[code]
	text := ""

	switch {
	case code >= 29 && code <= 54:
		ch := 'a' + rune(code-29)
		if (mods&rasm.Shift != 0) != (meta&0x100000 != 0) {
			ch -= 'a' - 'A'
		}

		text, key = string(ch), string(ch)
	case code >= 7 && code <= 16:
		text = string("0123456789"[code-7])
		key = text
	case code == 62:
		text = " "
	case key == "":
		return
	}

	switch action >> 32 {
	case 0:
		w.ctx.Key(text, key, mods)
	case 1:
		w.ctx.KeyRelease(key, mods)
	}

	w.Request()
}
