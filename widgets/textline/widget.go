// SPDX-License-Identifier: GPL-3.0-or-later

// Package textline provides a single caption without control padding.
package textline

import "github.com/emad-elsaid/rasm"

// TextLine is an unpadded line with an optional inset and ink.
type TextLine struct {
	rasm.Base
	rasm.TextLine
	Inset     float32
	Ink       *[4]uint8
	Direction int
}

// New creates a single line of text.
func New(s string) *TextLine {
	w := &TextLine{}
	rasm.InitBase(w, &w.Caption, &w.LeadingIcon)

	w.Text = s

	return w
}

// WidgetInfo identifies a static line of text.
func (*TextLine) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "textline", A11yRole: rasm.RoleLabel}
}

// Measure returns the unpadded dimensions of the line.
func (w *TextLine) Measure(rd *rasm.Renderer) (float32, float32) {
	return w.Width(rd, w.Text), rd.LineHeight()
}

// Draw paints a bare line at the left edge of its bounds.
func (w *TextLine) Draw(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	ink := rd.Theme.Text
	if w.Ink != nil {
		ink = *w.Ink
	}

	direction := rd.TextDirection

	rd.TextDirection = w.Direction
	w.Position(float32(w.X)+w.Inset, rd.TextBaseline(rasm.NodeRect(w)), w.Text, ink, false)
	w.TextLine.Draw(rd)

	rd.TextDirection = direction
}
