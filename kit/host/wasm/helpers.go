// SPDX-License-Identifier: GPL-3.0-or-later
// DOM events as kit input and frame pixels as canvas RGBA, kept testable.

package wasm

import (
	"math"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
)

// offscreen is the pointer-left position (the x11 host's leave motion).
const offscreen = -100000

// imageRowOffsets is the byte offset of each rect row in a stride-wide
// ImageData: a rect row does not follow the previous one contiguously.
func imageRowOffsets(x, y, w, h, stride int) []int {
	offs := make([]int, h)
	for row := range offs {
		offs[row] = ((y+row)*stride + x) * 4
	}
	return offs
}

// modsFor is a DOM modifier state as kit bits; Command maps to Ctrl.
func modsFor(shift, ctrl, alt, meta bool) int {
	m := 0
	if shift {
		m |= kit.Shift
	}
	if ctrl || meta {
		m |= kit.Ctrl
	}
	if alt {
		m |= kit.Alt
	}
	return m
}

// codeKeysyms are the KeyboardEvent.code names X11 would name the same key.
var codeKeysyms = map[string]string{
	"Enter":          "Return",
	"NumpadEnter":    "KP_Enter",
	"Backspace":      "BackSpace",
	"Tab":            "Tab",
	"Escape":         "Escape",
	"Delete":         "Delete",
	"Insert":         "Insert",
	"ArrowLeft":      "Left",
	"ArrowRight":     "Right",
	"ArrowUp":        "Up",
	"ArrowDown":      "Down",
	"Home":           "Home",
	"End":            "End",
	"PageUp":         "Prior",
	"PageDown":       "Next",
	"Space":          "space",
	"CapsLock":       "Caps_Lock",
	"NumLock":        "Num_Lock",
	"PrintScreen":    "Print",
	"ScrollLock":     "Scroll_Lock",
	"Pause":          "Pause",
	"ContextMenu":    "Menu",
	"ShiftLeft":      "Shift_L",
	"ShiftRight":     "Shift_R",
	"ControlLeft":    "Control_L",
	"ControlRight":   "Control_R",
	"AltLeft":        "Alt_L",
	"AltRight":       "Alt_R",
	"MetaLeft":       "Super_L",
	"MetaRight":      "Super_R",
	"NumpadAdd":      "KP_Add",
	"NumpadSubtract": "KP_Subtract",
	"NumpadMultiply": "KP_Multiply",
	"NumpadDivide":   "KP_Divide",
	"NumpadDecimal":  "KP_Decimal",
	"NumpadComma":    "KP_Separator",
}

// asciiKeysyms is X11's name for a printable ASCII character.
var asciiKeysyms = map[rune]string{
	' ': "space", '!': "exclam", '"': "quotedbl", '#': "numbersign",
	'$': "dollar", '%': "percent", '&': "ampersand", '\'': "apostrophe",
	'(': "parenleft", ')': "parenright", '*': "asterisk", '+': "plus",
	',': "comma", '-': "minus", '.': "period", '/': "slash",
	':': "colon", ';': "semicolon", '<': "less", '=': "equal",
	'>': "greater", '?': "question", '@': "at", '[': "bracketleft",
	'\\': "backslash", ']': "bracketright", '^': "asciicircum",
	'_': "underscore", '`': "grave", '{': "braceleft", '|': "bar",
	'}': "braceright", '~': "asciitilde",
}

// keysymName is XKeysymToString for a browser key: the layout's character
// when there is one, the physical code for the named keys.
func keysymName(code, key string, shift bool) string {
	if code == "Tab" && shift {
		return "ISO_Left_Tab"
	}
	if name, ok := codeKeysyms[code]; ok {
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
	if name, ok := asciiKeysyms[r]; ok {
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
	if mods&kit.Ctrl != 0 && mods&kit.Alt == 0 {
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
	return mods&kit.Ctrl != 0 && !shift && (key == "v" || key == "V")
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
	for row := 0; row < h; row++ {
		src := pix[(y+row)*stride+x:]
		d := dst[row*w*4:]
		for i := 0; i < w; i++ {
			v := src[i]
			if !alpha {
				d[4*i+0] = byte(v >> 16)
				d[4*i+1] = byte(v >> 8)
				d[4*i+2] = byte(v)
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

// canvasCursor is the CSS cursor for a kit cursor shape.
func canvasCursor(k int) string { return hostutil.CursorFor(k).CSS }

// clipIn applies the shared clipboard policy to received text.
func clipIn(s string) string {
	if len(s) > hostutil.ClipMaxBytes {
		s = s[:hostutil.ClipMaxBytes]
	}
	return hostutil.ClipSanitize(s)
}
