// SPDX-License-Identifier: GPL-3.0-or-later

// Package textline provides unpadded captions with optional wrapping.
package textline

import (
	"strings"

	"github.com/emad-elsaid/rasm"
)

// TextLine is an unpadded line with an optional inset and ink.
type TextLine struct {
	rasm.Base
	Caption
	Bold           bool
	Inset          float32
	Ink            *[4]uint8
	Direction      int
	Wrap           bool
	ParagraphStyle func(rd *rasm.Renderer, index int) (ink [4]uint8, gap float32)
	measured       float32
}

// New creates a single line of text.
func New(s string) *TextLine {
	w := &TextLine{}
	rasm.InitBase(w, &w.Caption)

	w.Text = s

	return w
}

// WidgetInfo identifies a static line of text.
func (*TextLine) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "textline", A11yRole: rasm.RoleLabel}
}

// Measure returns the unpadded dimensions of the line.
func (w *TextLine) Measure(rd *rasm.Renderer) (float32, float32) {
	if !w.Wrap {
		return w.Inset + rd.TextWidth(w.Text, w.Bold), rd.LineHeight()
	}

	w.measured = w.LayoutRect.W()

	return w.layout(rd, false)
}

// Arrange requests a new natural height when the wrap width changes.
func (w *TextLine) Arrange(*rasm.Renderer) {
	if w.Wrap && w.W > 0 && w.measured != w.LayoutRect.W() {
		w.Reflow()
	}
}

// Draw paints the caption within its bounds.
func (w *TextLine) Draw(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	if w.Wrap {
		w.layout(rd, true)

		return
	}

	ink, _ := w.style(rd, 0)
	direction := rd.TextDirection

	rd.TextDirection = w.Direction
	rasm.DrawTextAt(rd, float32(w.X)+w.Inset, rd.TextBaseline(rasm.NodeRect(w)), w.Text, ink, w.Bold)

	rd.TextDirection = direction
}

func (w *TextLine) layout(rd *rasm.Renderer, paint bool) (float32, float32) {
	direction := rd.TextDirection
	defer func() { rd.TextDirection = direction }()

	width, height := float32(0), float32(0)
	h := rd.LineHeight()
	index := 0

	for p := range strings.SplitSeq(w.Text, "\n") {
		ink, gap := w.style(rd, index)

		height += gap
		index++

		rd.TextDirection = w.Direction

		if w.Direction == 0 {
			rd.TextDirection = direction
			if run := rd.TextLayout(p, w.Bold); run != nil {
				rd.TextDirection = run.Direction()
			}
		}

		if !paint {
			width = max(width, w.Inset+rd.TextWidth(p, w.Bold))
		}

		for {
			end := w.wrapLen(rd, p)
			if paint {
				w.drawLine(rd, p[:end], height, ink)
			}

			height += h

			p = strings.TrimLeft(p[end:], " ")

			if p == "" {
				break
			}
		}
	}

	return width, height
}

func (w *TextLine) style(rd *rasm.Renderer, index int) ([4]uint8, float32) {
	if w.ParagraphStyle != nil {
		return w.ParagraphStyle(rd, index)
	}

	if w.Ink != nil {
		return *w.Ink, 0
	}

	return rd.Theme.Text, 0
}

func (w *TextLine) wrapLen(rd *rasm.Renderer, s string) int {
	if w.W == 0 {
		return len(s)
	}

	width := max(0, w.LayoutRect.W()-w.Inset+0.5)
	if !w.Bold {
		return rd.WrapLen(s, width)
	}

	for end := range rd.TextLayout(s, true).Wrap(width) {
		return end
	}

	return len(s)
}

func (w *TextLine) drawLine(rd *rasm.Renderer, s string, offset float32, ink [4]uint8) {
	r := rasm.R(w.LayoutRect.Xmin, w.LayoutRect.Ymin+offset, w.LayoutRect.W(), rd.LineHeight()).Snap()
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	rasm.DrawTextAt(rd, w.LayoutRect.Xmin+w.Inset, rd.TextBaseline(r), s, ink, w.Bold)
	rd.ClipPop()
}

// DisplayText returns the visible caption.
func (v *Caption) DisplayText() string {
	return v.Text
}

// SetText replaces the displayed text and requests layout.
func (v *Caption) SetText(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Text = s

	n.Relayout()
	n.Invalidate()
}

// Caption stores displayed text on non-editable widgets.
type Caption struct {
	rasm.Binding
	Text string
}
