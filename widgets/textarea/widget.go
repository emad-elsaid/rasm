// SPDX-License-Identifier: GPL-3.0-or-later

// Package textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
package textarea

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// TextSpan styles a byte range of text.
type TextSpan struct {
	Start, End int
	Fg, Bg     [4]float32
	HasFg      bool
	HasBg      bool
}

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
	ime         rasm.ImeComp // the IME composition at the caret
}

// Textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
type Textarea struct {
	rasm.Base
	rasm.ChangeHook

	textareaData
	Rows         int
	HTML         bool
	onSubmit     func(string)
	submitMods   int
	onPasteImage func(rasm.ClipboardImage)
	onDropFiles  func([]string)
}

var (
	_ rasm.IMEProvider        = (*Textarea)(nil)
	_ rasm.SelectionDeleter   = (*Textarea)(nil)
	_ rasm.SurroundingDeleter = (*Textarea)(nil)
	_ rasm.ViewProvider       = (*Textarea)(nil)
	_ rasm.ViewSetter         = (*Textarea)(nil)
)

// New creates a multiline text field with eight rows by default.
func New(value string, o Opt) *Textarea {
	n := &Textarea{}
	rasm.InitBase(n)
	n.Init(value, o)

	return n
}

// Init initializes a zero-value embedded textarea after rasm.InitBase binds its owner.
func (n *Textarea) Init(value string, o Opt) {
	n.Rows = 8
	n.onSubmit, n.submitMods = o.OnSubmit, o.SubmitMods
	n.onPasteImage, n.onDropFiles = o.OnPasteImage, o.OnDropFiles
	n.anchor = -1
	taReindex(rasm.RendererOf(n), n)
	o.Apply(n)

	if o.Rows > 0 {
		n.SetRows(o.Rows)
	}

	n.SetTextValue(value)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) {
			cb(n.TextValue())
		}})
	}
}

// DropFiles consumes a native file drop when a callback is configured.
func (w *Textarea) DropFiles(paths []string) bool {
	if w.onDropFiles == nil || len(paths) == 0 || !w.Enabled() {
		return false
	}

	w.onDropFiles(paths)

	return true
}

// Destroy drops the buffer, styling and editing state.
func (w *Textarea) Destroy() {
	w.textareaData = textareaData{}
}

// TextValue returns the entire multiline buffer.
func (w *Textarea) TextValue() string {
	return taSync(rasm.RendererOf(w), w).text
}

// SetTextValue replaces the buffer without notifying listeners.
func (w *Textarea) SetTextValue(s string) {
	rasm.Stale(w)
	w.replaceText(s)
}

// SetValueString notifies listeners on change and records undo during input.
func (w *Textarea) SetValueString(s string) {
	if w.TextValue() == s {
		return
	}

	rasm.RecordUndo(w, rasm.UndoText)
	w.SetTextValue(s)
	rasm.Changed(w)
}

// Ime returns the live composition at the caret.
func (w *Textarea) Ime() *rasm.ImeComp {
	return &w.ime
}

// WidgetInfo identifies a draggable multiline text input.
func (*Textarea) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "textarea",
		A11yRole: rasm.RoleMultilineTextInput,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags,
		Caps:     rasm.CapMultilineInput,
		Cursor:   rasm.CursorText,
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
	taReindex(rasm.RendererOf(w), w)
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
	rasm.Stale(w)
}

// SetWrap controls soft wrapping in browser mode.
func (w *Textarea) SetWrap(wrap bool) {
	rasm.Stale(w)

	if w.nowrap == !wrap {
		return
	}

	w.nowrap = !wrap
	taReindex(rasm.RendererOf(w), w)
	w.Invalidate()
}

// SetGrow enables content sizing and wrapping at the widget width.
func (w *Textarea) SetGrow(grow bool) {
	rasm.Stale(w)

	if w.grow == grow {
		return
	}

	w.grow = grow
	taReindex(rasm.RendererOf(w), w)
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
