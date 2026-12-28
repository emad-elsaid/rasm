// SPDX-License-Identifier: GPL-3.0-or-later

// Package input defines pointer, keyboard and touch events and shortcut matching.
package input

import "strings"

// Event describes input at a node in window and node-relative coordinates.
type Event struct {
	X, Y           int // window
	Lx, Ly         int // relative to the node
	Dx, Dy         int // since press
	Mods           int
	Button         int // pressed or released button; zero for other events
	Delta          int
	Inside         bool
	Dragged        bool
	Text           string
	Keysym         string
	WheelX, WheelY float32 // precise scroll deltas
	Phase          int     // how a scroll came
}

// Modifier / button state bits for input calls.
const (
	Shift     = 1
	Ctrl      = 2
	Alt       = 4
	Button1   = 8
	Button2   = 16
	Button3   = 32
	FromTouch = 64
)

// Scroll phases distinguish wheel input, direct manipulation, coasting and release.
const (
	ScrollWheel = 1 + iota // a wheel notch or a touchpad
	ScrollDrag             // a finger moves the content
	ScrollFling            // the content coasts on
	ScrollEnd              // the finger lifted
)

// Mouse cursors requested through Host.SetCursor.
const (
	CursorDefault = iota
	CursorEW
	CursorNS
	CursorText
	CursorCrosshair
	CursorHand
	CursorMove
	CursorNone
	CursorNESW
	CursorNWSE
	CursorNotAllowed
	CursorWait
	CursorProgress
)

// Touch phases.
const (
	TouchDown = iota
	TouchMove
	TouchUp
	TouchCancel
)

// Gesture kinds.
const (
	GestureMagnify = 1
	GestureRotate  = 2
)

// Shift reports whether Shift was held during the event.
func (e *Event) Shift() bool {
	return e.Mods&Shift != 0
}

// Ctrl reports whether Ctrl was held during the event.
func (e *Event) Ctrl() bool {
	return e.Mods&Ctrl != 0
}

// Alt reports whether Alt was held during the event.
func (e *Event) Alt() bool {
	return e.Mods&Alt != 0
}

// KeysymIs compares key names ignoring ASCII case and treats two empty names as equal.
func KeysymIs(keysym, name string) bool {
	if len(keysym) != len(name) {
		return false
	}

	for i := range len(keysym) {
		a, b := keysym[i], name[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}

		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}

		if a != b {
			return false
		}
	}

	return true
}

// ParseCombo splits a shortcut into modifiers and a key name, returning (0, "") for invalid shortcuts.
func ParseCombo(combo string) (mods int, keysym string) {
	for combo != "" {
		prefix, rest, found := strings.Cut(combo, "+")
		if !found || combo == "+" {
			return mods, combo
		}

		var mod int

		switch {
		case KeysymIs(prefix, "ctrl"):
			mod = Ctrl
		case KeysymIs(prefix, "shift"):
			mod = Shift
		case KeysymIs(prefix, "alt"):
			mod = Alt
		default:
			return 0, ""
		}

		if mods&mod != 0 {
			return 0, ""
		}

		mods |= mod

		combo = rest
	}

	return 0, ""
}

// Matches reports whether the key name and Shift, Ctrl and Alt states match combo.
func Matches(combo string, mods int, keysym string) bool {
	want, key := ParseCombo(combo)

	return key != "" && mods&(Shift|Ctrl|Alt) == want && KeysymIs(keysym, key)
}
