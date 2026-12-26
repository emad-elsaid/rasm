// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Composition tracks an editable node's composition, caret and candidate window.
type Composition struct {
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
	Anchor     image.Rectangle
}

// SetAnchor records the fixed selection endpoint in window pixels, or an empty rect for a caret.
func (c *Composition) SetAnchor(r image.Rectangle) {
	c.Anchor = r
}

// SetCaret records the caret rect for text-input-v3's cursor rectangle.
func (c *Composition) SetCaret(x, y, w, h int) {
	c.CaretX, c.CaretY, c.CaretW, c.CaretH = x, y, max(1, w), max(1, h)
	c.CaretValid = true
}

// SetCandidate records the candidate window position in window pixels.
func (c *Composition) SetCandidate(x, y int) {
	c.CandX, c.CandY = x, y
	c.CandValid = true
}

// Compose inserts preedit text into a line and returns the logical caret offset.
func (c *Composition) Compose(line string, at int) (string, int) {
	at = scalar.Clamp(at, 0, len(line))

	return line[:at] + c.Text + line[at:], at + scalar.Clamp(c.Cursor, 0, len(c.Text))
}
