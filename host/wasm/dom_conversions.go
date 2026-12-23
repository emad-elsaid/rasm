// SPDX-License-Identifier: GPL-3.0-or-later

// DOM events as Rasm input and frame pixels as canvas RGBA, kept testable.

package wasm

import (
	"math"
	"strings"

	"github.com/emad-elsaid/rasm/host/internal/hostutil"
	"github.com/emad-elsaid/rasm/input"
)

// offscreen is the pointer-left position (the x11 host's leave motion).
const offscreen = -100000

// imageRowOffsets is the byte offset of each rect row in a stride-wide
// ImageData: a rect row does not follow the previous one contiguously.
func imageRowOffsets(x, y, h, stride int) []int {
	offs := make([]int, h)
	for row := range offs {
		offs[row] = ((y+row)*stride + x) * 4
	}

	return offs
}

// modsFor is a DOM modifier state as rasm bits; Command maps to Ctrl.
func modsFor(shift, ctrl, alt, meta bool) int {
	m := 0
	if shift {
		m |= input.Shift
	}

	if ctrl || meta {
		m |= input.Ctrl
	}

	if alt {
		m |= input.Alt
	}

	return m
}

func codeKeysym(code string) string {
	switch code {
	case "Tab", "Escape", "Delete", "Insert", "Home", "End", "Pause":
		return code
	case "Enter":
		return "Return"
	case "Backspace":
		return "BackSpace"
	case "ArrowLeft":
		return "Left"
	case "ArrowRight":
		return "Right"
	case "ArrowUp":
		return "Up"
	case "ArrowDown":
		return "Down"
	case "PageUp":
		return "Prior"
	case "PageDown":
		return "Next"
	case "Space":
		return "space"
	case "CapsLock":
		return "Caps_Lock"
	case "NumLock":
		return "Num_Lock"
	case "PrintScreen":
		return "Print"
	case "ScrollLock":
		return "Scroll_Lock"
	case "ContextMenu":
		return "Menu"
	}

	return modifierOrKeypad(code)
}

func modifierOrKeypad(code string) string {
	switch code {
	case "ShiftLeft":
		return "Shift_L"
	case "ShiftRight":
		return "Shift_R"
	case "ControlLeft":
		return "Control_L"
	case "ControlRight":
		return "Control_R"
	case "AltLeft":
		return "Alt_L"
	case "AltRight":
		return "Alt_R"
	case "MetaLeft":
		return "Super_L"
	case "MetaRight":
		return "Super_R"
	case "NumpadEnter":
		return "KP_Enter"
	case "NumpadAdd":
		return "KP_Add"
	case "NumpadSubtract":
		return "KP_Subtract"
	case "NumpadMultiply":
		return "KP_Multiply"
	case "NumpadDivide":
		return "KP_Divide"
	case "NumpadDecimal":
		return "KP_Decimal"
	case "NumpadComma":
		return "KP_Separator"
	}

	return ""
}

func asciiKeysym(r rune) string {
	switch r {
	case ' ':
		return "space"
	case '!':
		return "exclam"
	case '"':
		return "quotedbl"
	case '#':
		return "numbersign"
	case '$':
		return "dollar"
	case '%':
		return "percent"
	case '&':
		return "ampersand"
	case '\'':
		return "apostrophe"
	case '(':
		return "parenleft"
	case ')':
		return "parenright"
	case '*':
		return "asterisk"
	case '+':
		return "plus"
	case ',':
		return "comma"
	case '-':
		return "minus"
	case '.':
		return "period"
	case '/':
		return "slash"
	}

	return symbolKeysym(r)
}

func symbolKeysym(r rune) string {
	switch r {
	case ':':
		return "colon"
	case ';':
		return "semicolon"
	case '<':
		return "less"
	case '=':
		return "equal"
	case '>':
		return "greater"
	case '?':
		return "question"
	case '@':
		return "at"
	case '[':
		return "bracketleft"
	case '\\':
		return "backslash"
	case ']':
		return "bracketright"
	case '^':
		return "asciicircum"
	case '_':
		return "underscore"
	case '`':
		return "grave"
	case '{':
		return "braceleft"
	case '|':
		return "bar"
	case '}':
		return "braceright"
	case '~':
		return "asciitilde"
	}

	return ""
}

// keysymName is XKeysymToString for a browser key: the layout's character
// when there is one, the physical code for the named keys.
func keysymName(code, key string, shift bool) string {
	if code == "Tab" && shift {
		return "ISO_Left_Tab"
	}

	if name := codeKeysym(code); name != "" {
		return name
	}

	if len(code) == 7 && strings.HasPrefix(code, "Numpad") {
		if c := code[6]; c >= '0' && c <= '9' {
			return "KP_" + string(c)
		}
	}

	if isFunctionKey(code) {
		return code
	}

	r, ok := soleRune(key)
	if !ok {
		return ""
	}

	if name := asciiKeysym(r); name != "" {
		return name
	}

	if r >= 0x20 && r != 0x7f {
		return key
	}

	return ""
}

// isFunctionKey reports whether code is F1..F24.
func isFunctionKey(code string) bool {
	if len(code) < 2 || code[0] != 'F' {
		return false
	}

	n := 0

	for i := 1; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}

		n = n*10 + int(code[i]-'0')
	}

	return n >= 1 && n <= 24
}

// keyText is XLookupString's text: the typed character, none under Ctrl.
func keyText(key string, mods int) string {
	if mods&input.Ctrl != 0 && mods&input.Alt == 0 {
		return "" // AltGr arrives as Ctrl+Alt: it types
	}

	if r, ok := soleRune(key); ok && r >= 0x20 && r != 0x7f {
		return key
	}

	return ""
}

// soleRune reports whether s is exactly one rune.
func soleRune(s string) (rune, bool) {
	rs := []rune(s)
	if len(rs) != 1 {
		return 0, false
	}

	return rs[0], true
}

// wheelPixels is a DOM wheel delta in CSS pixels: 16 px per line.
func wheelPixels(delta float64, deltaMode, page int) float32 {
	switch deltaMode {
	case 1:
		return float32(delta) * 16
	case 2:
		return float32(delta) * float32(page)
	}

	return float32(delta)
}

// wheelDevicePixels is wheelPixels in canvas device pixels; page deltas already are.
func wheelDevicePixels(delta float64, deltaMode, page int, scale float32) float32 {
	px := wheelPixels(delta, deltaMode, page)
	if deltaMode == 2 {
		return px
	}

	return px * scale
}

// isPasteChord is Ctrl/Command-V, which the DOM paste event serves.
func isPasteChord(key string, mods int, shift bool) bool {
	return mods&input.Ctrl != 0 && !shift && (key == "v" || key == "V")
}

// canvasXY is a client coordinate in canvas device pixels.
func canvasXY(clientX, clientY, left, top, rectW, rectH float64, bw, bh int) (int, int) {
	sx, sy := 1.0, 1.0
	if rectW > 0 {
		sx = float64(bw) / rectW
	}

	if rectH > 0 {
		sy = float64(bh) / rectH
	}

	return int(math.Round((clientX - left) * sx)), int(math.Round((clientY - top) * sy))
}

// rgbaRect writes one frame rect as canvas ImageData bytes.
func rgbaRect(pix []uint32, stride, x, y, w, h int, dst []byte, alpha bool) {
	if w <= 0 || h <= 0 || len(dst) < w*h*4 {
		return
	}

	for row := range h {
		src := pix[(y+row)*stride+x:]

		d := dst[row*w*4:]
		for i := range w {
			v := src[i]
			if !alpha {
				d[4*i+0] = byte(v >> 16 & 0xff)
				d[4*i+1] = byte(v >> 8 & 0xff)
				d[4*i+2] = byte(v & 0xff)
				d[4*i+3] = 0xff

				continue
			}

			a := int(v >> 24)

			d[4*i+3] = byte(a)

			if a == 0 {
				d[4*i+0], d[4*i+1], d[4*i+2] = 0, 0, 0

				continue
			}

			r, g, b := int(v>>16)&0xff, int(v>>8)&0xff, int(v)&0xff
			if a != 0xff {
				r = min((r*255+a/2)/a, 255)
				g = min((g*255+a/2)/a, 255)
				b = min((b*255+a/2)/a, 255)
			}

			d[4*i+0], d[4*i+1], d[4*i+2] = byte(r), byte(g), byte(b)
		}
	}
}

// canvasCursor is the CSS cursor for a Rasm cursor shape.
func canvasCursor(k int) string {
	return hostutil.CursorFor(k).CSS
}

// clipIn applies the shared clipboard policy to received text.
func clipIn(s string) string {
	return hostutil.ClipSanitize(s)
}
