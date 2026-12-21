// SPDX-License-Identifier: GPL-3.0-or-later

// Package richtext displays selectable, styled UTF-8 paragraphs with inline links.
package richtext

import (
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm"
)

// Run styles a contiguous piece of text; newlines are explicit paragraph breaks.
type Run struct {
	Text               string
	Bold, Italic, Code bool
	Link               string
	Scale              float32 // Font size multiplier; zero uses the surrounding size.
}

// Richtext wraps one read-only document and keeps a selection across its runs.
type Richtext struct {
	rasm.Base
	runs               []Run
	text               string
	onLink             func(string)
	pressed            int
	anchor, start, end int
	measured           int
	page               layout
}

// New copies runs into a selectable document.
func New(runs []Run, o Opt) *Richtext {
	w := &Richtext{onLink: o.OnLink, start: -1}
	rasm.InitBase(w)
	o.Apply(w)
	w.SetRuns(runs)

	return w
}

// WidgetInfo identifies an interactive label with pointer selection.
func (*Richtext) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name: "richtext", A11yRole: rasm.RoleLabel,
		Flags: rasm.ClsInteractive | rasm.ClsDrags, Cursor: rasm.CursorText,
	}
}

// SetRuns copies the document and clears the selection and pending link.
func (w *Richtext) SetRuns(runs []Run) {
	if w.start >= 0 {
		w.clearSelection(false)
	}

	var text strings.Builder

	for _, run := range runs {
		text.WriteString(run.Text)
	}

	w.runs = slices.Clone(runs)
	w.text = text.String()
	w.page = layout{}
	w.anchor, w.start, w.end, w.pressed = -1, -1, -1, -1
	w.Relayout()
	w.Invalidate()
}

// CancelInteraction clears a shared selection when a participating block is hidden or disabled.
func (w *Richtext) CancelInteraction() {
	if w.start >= 0 {
		w.clearSelection(false)
	}
}

// DisplayText returns the accessible plain text without soft line breaks.
func (w *Richtext) DisplayText() string {
	return w.text
}

// SelectedText joins selected adjacent rich text blocks with newlines.
func (w *Richtext) SelectedText() string {
	blocks, _ := w.blocks()

	var parts []string

	for _, b := range blocks {
		b.discardBlurred()

		if b.start >= 0 {
			parts = append(parts, b.text[b.start:b.end])
		}
	}

	return strings.Join(parts, "\n")
}

// Arrange clears stale selection before painting a visibility change.
func (w *Richtext) Arrange(*rasm.Renderer) {
	w.discardBlurred()
}

// Measure uses the last placed width or the window width before first placement.
func (w *Richtext) Measure(rd *rasm.Renderer) (int, int) {
	w.measured = w.W
	if ctx := w.Ctx(); w.measured <= 0 && ctx != nil {
		w.measured = ctx.WinW
	}

	p := w.wrap(rd, w.measured)

	return p.width, p.height
}

// Frame updates the parent's natural height when placement changes the wrap width.
func (w *Richtext) Frame() {
	if w.measured != w.W {
		w.measured = w.W
		w.Relayout()
	}
}

// HeightForWidth measures the document in pixels, without wrapping for nonpositive widths.
func (w *Richtext) HeightForWidth(rd *rasm.Renderer, width int) int {
	return w.wrap(rd, width).height
}
