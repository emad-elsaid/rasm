// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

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

// SetCaret records the caret rect for text-input-v3's cursor rectangle.
func (c *ImeComp) SetCaret(x, y, w, h int) {
	c.CaretX, c.CaretY, c.CaretW, c.CaretH = x, y, max(1, w), max(1, h)
	c.CaretValid = true
}

// SetCandidate records the candidate window position in window pixels.
func (c *ImeComp) SetCandidate(x, y int) {
	c.CandX, c.CandY = x, y
	c.CandValid = true
}

// CaretOffset returns the width in pixels of the composed text before the IME caret.
func (c *ImeComp) CaretOffset(rd *Renderer, bold bool) float32 {
	if len(c.Text) == 0 || c.Cursor < 0 {
		return 0
	}

	return rd.TextWidth(c.Text[:min(c.Cursor, len(c.Text))], bold)
}

// DrawUnderline underlines composed text with a thicker line under the clause being converted.
func (c *ImeComp) DrawUnderline(rd *Renderer, x, bottom, clipW float32, color [4]uint8, bold bool) {
	if len(c.Text) == 0 {
		return
	}

	y := bottom - 6
	w := min(rd.TextWidth(c.Text, bold), clipW-2)
	rd.Fill(scalar.FloorF(x), y-1, w, 1, color)

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		sx := x + rd.TextWidth(c.Text[:c.SelStart], bold)
		sw := rd.TextWidth(c.Text[c.SelStart:c.SelEnd], bold)
		rd.Fill(scalar.FloorF(sx), y-2, min(sw, clipW-2), 2, color)
	}
}
