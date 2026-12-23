// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ImeEvent carries committed and in-progress text from the platform input method.
type ImeEvent struct {
	Result    string // text the IME committed (UTF-8), "" = none
	Composite string // text still being composed, "" = none
	CursorPos int    // the IME's caret as a byte offset in Composite, -1 = none
	SelStart  int    // the clause being converted, bytes in Composite, -1 = none
	SelEnd    int
}
