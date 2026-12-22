// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"
	"strconv"
	"strings"
	"time"
	_ "unsafe"
)

const (
	doubleClickInterval = 350 * time.Millisecond
	doubleClickPx       = 4
	tooltipDelay        = 500 * time.Millisecond
	timerFrame          = -1 // widget frames
)

// InputEvent describes input at a node in window and node-relative coordinates.
type InputEvent struct {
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

// EvShift reports whether Shift was held during the event.
func EvShift(e *InputEvent) bool {
	return e.Mods&Shift != 0
}

// EvCtrl reports whether Ctrl was held during the event.
func EvCtrl(e *InputEvent) bool {
	return e.Mods&Ctrl != 0
}

// EvAlt reports whether Alt was held during the event.
func EvAlt(e *InputEvent) bool {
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

// KeyBinding associates a key and its modifiers with a callback reference.
type KeyBinding struct {
	Mods   int
	Keysym string
	Ref    any
}

// ComboParse splits a shortcut into modifiers and a key name; "ctrl++" binds the plus key.
func ComboParse(combo string) (mods int, keysym string) {
	s := combo
	for {
		plus := strings.IndexByte(s, '+')
		if plus < 0 || plus+1 >= len(s) { // "ctrl++": the key is '+'
			break
		}

		switch s[:plus] {
		case "ctrl":
			mods |= Ctrl
		case "shift":
			mods |= Shift
		case "alt":
			mods |= Alt
		}

		s = s[plus+1:]
	}

	return mods, s
}

func keyModsMatch(mods int, k *KeyBinding) bool {
	return mods&(Shift|Ctrl|Alt) == k.Mods
}

// deepest finds the deepest visible node, including noninteractive nodes.
func deepest(n *Base, x, y int) *Base {
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := deepest(v, x, y); f != nil {
			return f
		}
	}

	return n
}

type pointerLocker interface {
	LockPointer(x, y int) func() bool
}

// rawEvent forwards formatted event details to a node with raw events enabled.
func rawEvent(n *Base, kind, mods int, e *InputEvent, button int) {
	if !n.EventsEnabled() {
		return
	}

	if kind == EvKey && e != nil {
		Emit(n, kind, e.Text+"\t"+e.Keysym, float64(mods), 0)

		return
	}

	if kind == EvWheel && e != nil {
		// mods, button, phase, then the position relative to the node
		Emit(
			n,
			kind,
			strconv.Itoa(
				mods,
			)+" "+strconv.Itoa(
				button,
			)+" "+strconv.Itoa(
				e.Phase,
			)+" "+strconv.Itoa(
				e.Lx,
			)+" "+strconv.Itoa(
				e.Ly,
			),
			float64(e.Delta),
			float64(e.WheelY),
		)

		return
	}

	a, b := 0, 0
	if e != nil {
		a, b = e.X-n.X, e.Y-n.Y
	}

	Emit(n, kind, strconv.Itoa(mods)+" "+strconv.Itoa(button), float64(a), float64(b))
}

func nodeEvent(n *Base, kind, mods int, e *InputEvent) {
	rawEvent(n, kind, mods, e, 1)
}

func signf(v float32) int {
	if v > 0 {
		return 1
	}

	if v < 0 {
		return -1
	}

	return 0
}

// ComboMatches reports whether the key name and Shift, Ctrl and Alt states match combo.
func ComboMatches(combo string, mods int, keysym string) bool {
	want, key := ComboParse(combo)

	return key != "" && mods&(Shift|Ctrl|Alt) == want && KeysymIs(keysym, key)
}

// AbsInt returns the absolute value of v.
func AbsInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

func wheelStart(target *Base, x, y int) *Base {
	// An ancestor listening for raw events can mask padding inside a scrollable child.
	if target != nil && target.EventsEnabled() && target.Meta.Flags&ClsInteractive == 0 {
		for n := range deepest(target, x, y).Lineage() {
			if n == target {
				break
			}

			if _, ok := n.Widget.(WheelHandler); ok && n.Enabled() {
				return n
			}
		}
	}

	return target
}

func offerPrecise(n, target *Base, e InputEvent, dx, dy float32, pixels bool) bool {
	e.WheelX, e.WheelY = dx, dy

	if pixels {
		notch := 2 * float32(n.Ctx().Unit())

		e.WheelX, e.WheelY = dx/notch, dy/notch
	}

	return offerWheel(n, target, e)
}

func offerStep(n, target *Base, e InputEvent, distance float32, pixels bool) bool {
	if pixels {
		e.WheelY = distance
	}

	return offerWheel(n, target, e)
}

func offerWheel(n, target *Base, e InputEvent) bool {
	if target != nil {
		raw := e

		raw.Lx, raw.Ly = e.X-target.X, e.Y-target.Y
		nodeEvent(target, EvWheel, raw.Mods, &raw)
	}

	if handler, ok := n.Widget.(WheelHandler); ok {
		return handler.Wheel(&e) != 0
	}

	return n.Meta.Flags&ClsValue != 0 && ValueWheel(n, &e) != 0
}

// Scroll phases distinguish wheel input, direct manipulation, coasting and release.
const (
	ScrollWheel = 1 + iota // a wheel notch or a touchpad
	ScrollDrag             // a finger moves the content
	ScrollFling            // the content coasts on
	ScrollEnd              // the finger lifted
)

// The runtime maintains one monotonic origin across hosts and media (Go issue 67401).
//
//go:linkname nanotime runtime.nanotime
func nanotime() int64

// Now returns a shared monotonic timestamp with an unspecified origin. Zero means unset.
func Now() time.Duration {
	return time.Second + time.Duration(nanotime())
}
