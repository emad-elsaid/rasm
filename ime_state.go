// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ImeState tells the platform when to enable the IME and where to position its candidate window.
type ImeState struct {
	Enabled int // a field takes text: the IME should be on
	Restart int // another field began being edited: end, then begin
	X, Y    int // candidate window position in window pixels
	// the focused caret in window pixels, for text-input cursor rectangles
	CaretX, CaretY, CaretW, CaretH int
}
