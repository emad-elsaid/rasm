// SPDX-License-Identifier: GPL-3.0-or-later

// Package cocoa hosts Rasm windows on the macOS AppKit main thread.
package cocoa

import (
	"math"
	"strings"
	"unicode/utf16"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
)

type textRange struct{ Location, Length int }

func pointer(x, y, scale float64, height int) (px, py int) {
	return int(math.Floor(x * scale)), height - 1 - int(math.Floor(y*scale))
}

func units(s string) int {
	n := 0

	for _, r := range s {
		n += utf16.RuneLen(r)
	}

	return n
}

func editSelection(edit *text.Editor) textRange {
	if edit == nil {
		return textRange{}
	}

	a, b, selected := edit.Selection()
	if !selected {
		a, b = edit.Caret, edit.Caret
	}

	return textRange{units(edit.Text[:a]), units(edit.Text[a:b])}
}

func selectReplacement(edit *text.Editor, r textRange) {
	if edit == nil || r.Location < 0 || r.Location == math.MaxInt || r.Length < 0 {
		return
	}

	if r.Location > len(edit.Text) || r.Length > len(edit.Text)-r.Location {
		return
	}

	edit.Anchor = byteOffset(edit.Text, r.Location)
	edit.Caret = byteOffset(edit.Text, r.Location+r.Length)

	if edit.Anchor == edit.Caret {
		edit.Anchor = -1
	}
}

func byteOffset(s string, units int) int {
	for i, r := range s {
		units -= utf16.RuneLen(r)
		if units < 0 {
			return i
		}
	}

	return len(s)
}

func modifiers(flags uint64) int {
	var mods int

	if flags&(1<<17) != 0 {
		mods |= input.Shift
	}

	if flags&(1<<18|1<<20) != 0 {
		mods |= input.Ctrl
	}

	if flags&(1<<19) != 0 {
		mods |= input.Alt
	}

	return mods
}

func keyName(code uint16, chars string) string {
	names := [...]string{
		36: "Return", 48: "Tab", 49: "space", 51: "BackSpace", 53: "Escape", 76: "KP_Enter",
		96: "F5", 97: "F6", 98: "F7", 99: "F3", 100: "F8", 101: "F9", 103: "F11",
		109: "F10", 111: "F12", 115: "Home", 116: "Prior", 117: "Delete", 118: "F4",
		119: "End", 120: "F2", 121: "Next", 122: "F1", 123: "Left", 124: "Right",
		125: "Down", 126: "Up",
	}
	if int(code) < len(names) && names[code] != "" {
		return names[code]
	}

	return strings.ToLower(chars)
}
