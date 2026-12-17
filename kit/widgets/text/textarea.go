// Multi-line text areas: a UTF-8 buffer with caret, selection, colored
// spans (tags), wrapping, vertical scrolling and editing keys.
// Faithful port of upstream kit/intern/kit_textarea.c's TAData, line
// breaking, input, drawing and the BK_textarea_* helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// TextSpan is BKTextSpan: a styled byte range (Tk text tags).
type TextSpan struct {
	Start, End int
	Fg, Bg     [4]float32
	HasFg      bool
	HasBg      bool
}

// textareaData is TAData.
type textareaData struct {
	text        string
	len         int
	caret       int
	anchor      int // < 0: no selection
	wantX       float32
	scroll      int // first visible line
	lines       []int
	soft        []bool // soft[i]: line i continues line i-1 (wrapped)
	nlines      int
	grow        bool // wraps at the width, sized by its lines (field-sizing: content)
	nowrap      bool // browser wrapping disabled
	wrappedPx   int
	wrappedH    int
	wrappedMode gpu.TextMode
	barDrag     bool
	pad         [4]float32 // CSS padding (top, right, bottom, left) of a growing field
	maxH        float32    // CSS max-height of a growing field (0: none)
	measureW    int        // a width to measure the natural height at (0: the node's own)
	spans       []TextSpan
	ime         kit.ImeComp // the IME composition at the caret
}

// Destroy drops the buffer, styling and editing state.
func (w *Textarea) Destroy() {
	w.textareaData = textareaData{}
}

// TextValue returns the entire multiline buffer.
func (w *Textarea) TextValue() string {
	return taSync(kit.RendererOf(w), w).text
}

// SetTextValue replaces the buffer without notifying listeners.
func (w *Textarea) SetTextValue(s string) {
	kit.Stale(w)
	w.replaceText(s)
}

// SetValueString notifies listeners on change and records undo during input.
func (w *Textarea) SetValueString(s string) {
	if w.TextValue() == s {
		return
	}

	kit.RecordUndo(w, kit.UndoText)
	w.SetTextValue(s)
	kit.Changed(w)
}

// Ime returns the live composition at the caret.
func (w *Textarea) Ime() *kit.ImeComp {
	return &w.ime
}

// Textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
type Textarea struct {
	kit.Base
	kit.ChangeHook

	textareaData
	Rows int
	HTML bool
}

var (
	_ kit.IMEHandler = (*Textarea)(nil)
	_ kit.Scrollable = (*Textarea)(nil)
)

// WidgetInfo identifies a draggable multiline text input.
func (*Textarea) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "textarea",
		A11yRole: kit.RoleMultilineTextInput,
		Flags:    kit.ClsInteractive | kit.ClsDrags,
		Caps:     kit.CapMultilineInput,
		Cursor:   kit.CursorText,
	}
}

// SetRows sets the natural height in lines.
func (w *Textarea) SetRows(rows int) {
	w.Rows = rows
	w.Relayout()
}

// SetCSSPadding sets the growing field's padding in CSS pixels.
func (w *Textarea) SetCSSPadding(top, right, bottom, left float32) {
	w.pad = [4]float32{top, right, bottom, left}
	taReindex(kit.RendererOf(w), w)
	w.Relayout()
	w.Invalidate()
}

// SetMaxHeight limits a growing field's height in CSS pixels; zero removes the limit.
func (w *Textarea) SetMaxHeight(px float32) {
	w.maxH = px
	w.Relayout()
}

// SetMeasureWidth sets the measurement width in pixels; zero uses the widget width.
func (w *Textarea) SetMeasureWidth(px int) {
	w.measureW = px
	kit.Stale(w)
}

// SetWrap controls soft wrapping in browser mode.
func (w *Textarea) SetWrap(wrap bool) {
	kit.Stale(w)
	if w.nowrap == !wrap {
		return
	}

	w.nowrap = !wrap
	taReindex(kit.RendererOf(w), w)
	w.Invalidate()
}

// SetGrow enables content sizing and wrapping at the widget width.
func (w *Textarea) SetGrow(grow bool) {
	kit.Stale(w)
	if w.grow == grow {
		return
	}

	w.grow = grow
	taReindex(kit.RendererOf(w), w)
	w.Relayout()
}

// SetHTML switches the text area to HTML-style rendering.
func (w *Textarea) SetHTML(on bool) {
	w.Stale()
	if w.HTML == on {
		return
	}
	w.HTML = on
	w.Relayout()
	w.Invalidate()
}

// HTMLMode reports whether the field uses browser-style text wrapping.
func (w *Textarea) HTMLMode() bool {
	return w.HTML
}
