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

// Compose inserts preedit text into a line and returns the logical caret offset.
func (c *ImeComp) Compose(line string, at int) (string, int) {
	at = scalar.ClampI(at, 0, len(line))

	return line[:at] + c.Text + line[at:], at + scalar.ClampI(c.Cursor, 0, len(c.Text))
}

// Underline marks the visual intervals of a preedit range in its full line.
func (c *ImeComp) Underline(rd *Renderer, line string, at int, x, bottom float32, color [4]uint8) {
	layout := rd.TextLayout(line, false)
	if layout == nil {
		return
	}

	for left, right := range layout.Selection(at, at+len(c.Text)) {
		rd.Fill(scalar.FloorF(x+left), bottom-7, right-left, 1, color)
	}

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		for left, right := range layout.Selection(at+c.SelStart, at+c.SelEnd) {
			rd.Fill(scalar.FloorF(x+left), bottom-8, right-left, 2, color)
		}
	}
}
