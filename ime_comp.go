// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// ImeComp tracks an editable node's composition, caret and candidate window.
type ImeComp struct {
	Text       string // composite string (UTF-8), "" = none
	Cursor     int    // IME caret as a byte offset in Text, -1 = none
	SelStart   int    // the clause being converted, bytes in Text, -1 = none
	SelEnd     int
	Composing  bool // between composition start and end
	CandX      int  // where the last draw wants the candidate window
	CandY      int
	CandValid  bool
	CaretX     int // caret rectangle reported by the last draw
	CaretY     int
	CaretW     int
	CaretH     int
	CaretValid bool
	anchor     image.Rectangle
}

// SetAnchor records the fixed selection endpoint in window pixels, or an empty rect for a caret.
func (c *ImeComp) SetAnchor(r image.Rectangle) {
	c.anchor = r
}
