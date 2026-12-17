// Multi-line text areas: a UTF-8 buffer with caret, selection, colored
// spans (tags), wrapping, vertical scrolling and editing keys.
// Faithful port of upstream kit/intern/kit_textarea.c's TAData, line
// breaking, input, drawing and the BK_textarea_* helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"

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
	nowrap      bool // "wrap" 0: the browser look's wrap="off"
	wrappedPx   int
	wrappedH    int
	wrappedMode gpu.TextMode
	barDrag     bool
	pad         [4]float32 // CSS padding (top, right, bottom, left) of a growing field
	maxH        float32    // CSS max-height of a growing field (0: none)
	measureW    int        // a width to measure the natural height at (0: the node's own)
	spans       []TextSpan
	rowsSet     bool        // "rows" was given (the browser look defaults to 2)
	ime         kit.ImeComp // the IME composition at the caret
}

// taData is TAR(n).
func taData(n *kit.Node) *textareaData {
	return &n.Widget.(*Textarea).textareaData
}

// Destroy drops the buffer, styling and editing state.
func (w *Textarea) Destroy() {
	w.textareaData = textareaData{}
}

// GetStr reads the full buffer through the value property.
func (w *Textarea) GetStr(key string) (string, bool) {
	n := w.BaseWidget()
	if key != "value" {
		return "", false
	}

	return TextareaText(n), true
}

// SetStr replaces the buffer through the value property.
func (w *Textarea) SetStr(key, v string) bool {
	n := w.BaseWidget()
	if key != "value" {
		return false
	}

	return TextareaSetText(n, v)
}

// Ime returns the live composition at the caret.
func (w *Textarea) Ime() *kit.ImeComp {
	return &w.ime
}

// Textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
type Textarea struct {
	kit.Base
	textareaData
}

var (
	_ kit.IMEHandler = (*Textarea)(nil)
	_ kit.Scrollable = (*Textarea)(nil)
)

// View returns the first line, visible line count and total lines on axis zero.
func (w *Textarea) View(a int) (int, int, int) {
	return textareaView(w.BaseWidget(), a)
}

// DeleteSelection reports whether it removed selected text.
func (w *Textarea) DeleteSelection() bool {
	return TextareaDeleteSelection(w.BaseWidget())
}

// DeleteSurrounding removes byte ranges before and after the caret for the IME.
func (w *Textarea) DeleteSurrounding(b, a int) bool {
	n := w.BaseWidget()

	return TextareaDeleteSurrounding(n, b, a)
}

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

// SetNum sets rows, wrapping, growth, measurement width or CSS pixel padding and height limit.
func (w *Textarea) SetNum(key string, v float64) bool {
	n := w.BaseWidget()
	rd := kit.RendererOf(n)
	t := taSync(rd, n)

	switch {
	case key == "rows":
		n.Rows = int(v)
		t.rowsSet = true
		n.Relayout()

		return true
	case strings.HasPrefix(key, "pad_") && len(key) == 5 && strings.IndexByte("trbl", key[4]) >= 0:
		// CSS padding, in CSS px
		t.pad[strings.IndexByte("trbl", key[4])] = float32(v)
		n.NatGen = 0
		taReindex(rd, n)
		n.Relayout()
		kit.Invalidate(n)

		return true
	case key == "max_h": // CSS px
		t.maxH = float32(v)
		n.NatGen = 0
		n.Relayout()

		return true
	case key == "measure_w": // the width a following natural size is asked for
		t.measureW = int(v)
		n.Stale()

		return true
	case key == "wrap": // 0: the browser look's wrap="off"
		nowrap := v == 0
		if t.nowrap != nowrap {
			t.nowrap = nowrap
			taReindex(rd, n)
			kit.Invalidate(n)
		}

		return true
	case key == "grow": // field-sizing: content
		grow := v != 0
		if t.grow != grow {
			t.grow = grow
			taReindex(rd, n)
			n.Relayout()
		}

		return true
	}

	return false
}
