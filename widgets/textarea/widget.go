// SPDX-License-Identifier: GPL-3.0-or-later

// Package textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
package textarea

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	static "github.com/emad-elsaid/rasm/widgets/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// TextSpan styles a byte range of text.
type TextSpan struct {
	Start, End                   int
	Color, BackgroundColor       color.NRGBA
	HasColor, HasBackgroundColor bool
}

type textareaData struct {
	Text string

	caret                      int
	anchor                     int // < 0: no selection
	upstream, anchorUpstream   bool
	wantX                      float32
	scroll                     int // first visible line
	lines                      []int
	contextual                 map[int]*text.Run
	directions                 []uint8 // Base direction for each wrapped line.
	nlines                     int
	newlines                   int
	indexedLen, prefix, suffix int
	plainParagraph             bool
	grow                       bool // wraps at the width, sized by its lines (field-sizing: content)
	nowrap                     bool // browser wrapping disabled
	wrappedPx                  int
	wrappedH                   int
	wrappedMode                text.Mode
	wrappedSize                float32
	wrappedFamily              string
	wrappedGen                 *text.Generation
	barDrag                    bool
	pad                        [4]float32 // CSS padding (top, right, bottom, left) of a growing field
	maxH                       float32    // CSS max-height of a growing field (0: none)
	measureW                   int        // a width to measure the natural height at (0: the node's own)
	spans                      []TextSpan
	ime                        text.Composition // the IME composition at the caret
}

// Textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
type Textarea struct {
	rasm.Base
	tooltip.Support
	rasm.ChangeHook
	textareaData

	OnChange     func(string)
	Rows         int
	HTML         bool
	OnSubmit     func(string)
	SubmitMods   int
	OnPasteImage func(rasm.ClipboardImage)
	OnDropFiles  func([]string)
}

var (
	_ rasm.IMEProvider        = (*Textarea)(nil)
	_ rasm.SelectionDeleter   = (*Textarea)(nil)
	_ rasm.SurroundingDeleter = (*Textarea)(nil)
	_ rasm.ViewProvider       = (*Textarea)(nil)
	_ rasm.ViewSetter         = (*Textarea)(nil)
)

// Init binds the editor at its final address.
func (w *Textarea) Init() {
	w.InitFor(w)
}

// InitFor binds the outer editor before initializing its editing state.
func (w *Textarea) InitFor(owner rasm.Widget) {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(owner)

	if w.Rows <= 0 {
		w.Rows = 8
	}

	w.anchor = -1

	w.newlines = strings.Count(w.Text, "\n")
	taReindex(rasm.RendererOf(w), w)
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.TextValue())
		}
	}})
}

// DropFiles consumes a native file drop when a callback is configured.
func (w *Textarea) DropFiles(paths []string) bool {
	if w.OnDropFiles == nil || len(paths) == 0 || !w.Enabled() {
		return false
	}

	w.OnDropFiles(paths)

	return true
}

// Destroy drops the buffer, styling and editing state.
func (w *Textarea) Destroy() {
	w.textareaData = textareaData{}
}

// TextValue returns the entire multiline buffer.
func (w *Textarea) TextValue() string {
	return taSync(rasm.RendererOf(w), w).Text
}

// SetTextValue silently replaces the buffer, rounding the retained byte offset down to a grapheme boundary.
func (w *Textarea) SetTextValue(s string) {
	if w.Widget() != w {
		w.Stale()
	}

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
func (w *Textarea) Ime() *text.Composition {
	return &w.ime
}

// TouchOverlay supplies touch controls while selecting unmasked text.
func (w *Textarea) TouchOverlay() rasm.Widget {
	if !w.SelectingText() || w.Ime() == nil {
		return nil
	}

	return rasm.Init(&selectionhandles.SelectionHandles{Owner: w})
}

// Metadata identifies a draggable multiline text input.
func (*Textarea) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "textarea",
		A11yRole: a11y.RoleMultilineTextInput,
		Flags:    rasm.FlagInteractive | rasm.FlagTouchPress | rasm.FlagMultilineInput,
		Cursor:   input.CursorText,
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
	if w.measureW == px {
		return
	}

	w.measureW = px
	w.Relayout()
}

// SetWrap controls soft wrapping in browser mode.
func (w *Textarea) SetWrap(wrap bool) {
	w.Stale()

	if w.nowrap == !wrap {
		return
	}

	w.nowrap = !wrap
	taReindex(rasm.RendererOf(w), w)
	w.Invalidate()
}

// SetGrow enables content sizing and wrapping at the widget width.
func (w *Textarea) SetGrow(grow bool) {
	w.Stale()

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

// Insert inserts text at a byte offset rounded down to a grapheme boundary.
func Insert(n *Textarea, off int, s string) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)

	off = t.editOffset(off)
	taInsertRaw(t, off, s)

	if t.caret >= off {
		t.caret += len(s)
	}

	taRefresh(rd, n)
}

// Delete removes text between byte offsets rounded down to grapheme boundaries.
func Delete(n *Textarea, a, b int) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)

	a = t.editOffset(a)
	b = max(a, t.editOffset(b))
	taDeleteRaw(t, a, b)

	if t.caret > a {
		t.caret = max(a, t.caret-(b-a))
	}

	taRefresh(rd, n)
}

// Caret returns the caret's byte offset.
func Caret(n *Textarea) int {
	return taSync(rasm.RendererOf(n), n).caret
}

// SetCaret moves the caret to a byte offset rounded down to a grapheme boundary.
func SetCaret(n *Textarea, off int) {
	t := taSync(rasm.RendererOf(n), n)

	taMove(t, off, -1, false)

	n.Invalidate()
}

// Selection returns the selected byte range and whether a selection exists.
func Selection(n *Textarea) (start, end int, ok bool) {
	return n.selection()
}

// SetSelection selects text between byte offsets rounded down to grapheme boundaries.
func SetSelection(n *Textarea, a, b int) {
	t := taSync(rasm.RendererOf(n), n)

	taMove(t, a, -1, false)
	taMove(t, b, -1, true)

	n.Invalidate()
}

// SetSpans replaces the styling for byte ranges in the text.
func SetSpans(n *Textarea, spans []TextSpan) {
	t := taSync(rasm.RendererOf(n), n)

	t.clearSpans()

	t.spans = append(t.spans, spans...)

	n.Invalidate()
}

// See scrolls the given byte offset into view.
func See(n *Textarea, off int) {
	n.see(off)
}

// SetText replaces the entire buffer and clears its styling.
func SetText(n *Textarea, s string) bool {
	n.replaceText(s)

	return true
}

func taRefresh(rd *rasm.Renderer, n *Textarea) {
	n.caret = n.editOffset(n.caret)
	n.anchor = -1

	if taReflowEdit(rd, n) {
		taClampScroll(rd, n)
	} else {
		taReindex(rd, n)
	}

	if n.grow {
		n.Relayout()
	}

	n.Invalidate()
}

func taChanged(rd *rasm.Renderer, n *Textarea) {
	if n.BeforeChange != nil {
		n.BeforeChange()
	}

	t := taSync(rd, n)
	rasm.Emit(n, rasm.EvChange, nil, float64(t.caret), 0)
}

func (t *textareaData) editOffset(off int) int {
	if off <= 0 || off >= len(t.Text) {
		return scalar.Clamp(off, 0, len(t.Text))
	}

	// Step back from the next byte so an existing boundary stays put.
	start, _ := text.StrCursorStepPrevUTF8(t.Text, off+1)

	return start
}

// taInsertRaw keeps spans attached to their text.
func taInsertRaw(t *textareaData, off int, s string) {
	n := len(s)

	t.prefix = min(t.prefix, off)
	t.suffix = min(t.suffix, len(t.Text)-off)

	t.newlines += strings.Count(s, "\n")

	t.Text = t.Text[:off] + s + t.Text[off:]

	for i := range t.spans {
		if t.spans[i].Start >= off {
			t.spans[i].Start += n
		}

		if t.spans[i].End > off {
			t.spans[i].End += n
		}
	}
}

func taDeleteRaw(t *textareaData, a, b int) {
	t.prefix = min(t.prefix, a)
	t.suffix = min(t.suffix, len(t.Text)-b)

	t.newlines -= strings.Count(t.Text[a:b], "\n")

	t.Text = t.Text[:a] + t.Text[b:]

	for i := range t.spans {
		s := &t.spans[i]
		if s.Start >= b {
			s.Start -= b - a
		} else {
			s.Start = min(s.Start, a)
		}

		if s.End >= b {
			s.End -= b - a
		} else {
			s.End = min(s.End, a)
		}
	}
}

// DeleteSurrounding deletes whole graphemes around the caret through the key path.
func (w *Textarea) DeleteSurrounding(before, after int) bool {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base {
		return false
	}

	t := taSync(rasm.RendererOf(w), w)

	start, end := text.SurroundingRange(t.Text, t.caret, before, after)
	if start == end {
		return false
	}

	t.anchor, t.caret = start, end

	return ctx.Key("", "Delete", 0) != 0
}

// DeleteSelection reports whether it removed selected text.
func (w *Textarea) DeleteSelection() bool {
	rd := rasm.RendererOf(w)
	if taDeleteSelection(rd, w) {
		taRefresh(rd, w)

		return true
	}

	return false
}

// HasSelection reports whether the editor has a nonempty selection.
func (w *Textarea) HasSelection() bool {
	_, _, ok := w.selection()

	return ok
}

// CaretRect returns the unclipped caret in window pixels, including scroll and IME offsets.
func (w *Textarea) CaretRect() image.Rectangle {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)

	return taCaretRect(rd, w, t)
}

func taCaretRect(rd *rasm.Renderer, w *Textarea, t *textareaData) image.Rectangle {
	lh := taLineH(rd)
	y := w.Y + taIns(rd, w, 0) + (taLineOf(t, t.caret)-t.scroll)*lh
	x := float32(w.X+taIns(rd, w, 3)) + taCaretX(rd, t, t.caret)
	width := max(1, scalar.IRound(0.1*float32(rd.Unit())))

	return rasm.Pixels(int(scalar.FloorF(x)), y, width, lh)
}

// Draw paints visible lines, selection, caret and IME composition.
func (w *Textarea) Draw(rd *rasm.Renderer) {
	t := &w.textareaData
	ctx := w.Ctx()
	focused := ctx != nil && ctx.Focus == &w.Base
	r := rasm.NodeRect(w)
	st := taDrawState(w, focused)
	style := rd.WidgetState(&rd.Theme.Textfield, st)
	textfield.DrawBackground(rd, &style, r, st, w.Corners)

	top := w.Y + taIns(rd, w, 0)
	lh := taLineH(rd)
	rd.ClipPush(w.X+2, w.Y+2, w.W-4, w.H-4)

	a, b, sel := text.Selection(t.anchor, t.caret)

	x0 := float32(w.X + taIns(rd, w, 3))
	caretLine := taLineOf(t, t.caret)

	for line := t.scroll; line < t.nlines; line++ {
		y := top + (line-t.scroll)*lh
		if y > w.Y+w.H {
			break
		}

		la, lb := t.lines[line], taLineEnd(t, line)
		previous := rd.TextDirection

		rd.TextDirection = int(t.directions[line])

		if sel && a <= lb && b > la {
			layout := taLayout(rd, t, line, t.Text[la:lb])

			for x, end := range layout.Selection(max(a, la)-la, min(b, lb)-la) {
				rd.Fill(x0+x, float32(y), end-x, float32(lh), rd.Theme.Selection)
			}

			if b > lb && taLineHardEnd(t, line) {
				rd.Fill(x0+layout.Width(), float32(y), rd.FontSize()*0.4, float32(lh), rd.Theme.Selection)
			}
		}

		lr := rasm.Pixels(w.X, y, w.W, lh)
		if focused && len(t.ime.Text) > 0 && line == caretLine {
			taDrawCaretLine(rd, w, la, lb, x0, &lr, style.Text)
		} else {
			taDrawLineSpans(rd, t.contextual[line], t.Text[la:lb], t.spans, la, x0, lr, style.Text)
		}

		rd.TextDirection = previous

		if focused && line == caretLine {
			w.drawCaret(rd, y, lh)
		}
	}

	rd.ClipPop()
}

// Press focuses the field and positions the caret or starts scrolling.
func (w *Textarea) Press(e *input.Event) int {
	rd := rasm.RendererOf(w)
	ctx := w.Ctx()

	if ctx != nil && !ctx.TakeFocus(w) {
		return 0
	}

	t := taSync(rd, w)

	t.barDrag = false

	if taWraps(w) && w.nlines > visibleLines(rd, w) {
		track, _ := taBarRects(rd, w)
		if e.X >= track.Min.X-taBarPad(rd) {
			t.barDrag = true

			taBarTo(rd, w, e.Y)

			return 1
		}
	}

	offset, line := taOffsetAt(rd, w, e.X, e.Y)
	taMove(t, offset, line, e.Shift())

	t.wantX = taCaretX(rd, t, t.caret)

	w.Invalidate()

	return 1
}

// Dbl selects the word at the pointer.
func (w *Textarea) Dbl(e *input.Event) int {
	if ctx := w.Ctx(); ctx != nil && !ctx.TakeFocus(w) {
		return 0
	}

	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	offset, line := taOffsetAt(rd, w, e.X, e.Y)
	a, b := text.StrCursorStepBoundsUTF8(t.Text, offset)

	taMove(t, a, -1, false)
	taMove(t, b, line, true)

	w.Invalidate()

	return 1
}

// SelectingText excludes drags on the scrollbar.
func (w *Textarea) SelectingText() bool {
	return !w.barDrag
}

// ReverseSelection makes the fixed endpoint the moving caret.
func (w *Textarea) ReverseSelection() {
	if w.anchor >= 0 {
		w.anchor, w.caret = w.caret, w.anchor
		w.anchorUpstream, w.upstream = w.upstream, w.anchorUpstream
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (w *Textarea) CollapseSelection() {
	w.anchor = -1
}

// Drag moves the scrollbar or extends the selection to the pointer.
func (w *Textarea) Drag(e *input.Event) int {
	if ctx := w.Ctx(); ctx != nil && ctx.Focus != &w.Base {
		return 0
	}

	rd := rasm.RendererOf(w)
	t := taSync(rd, w)

	if t.barDrag {
		taBarTo(rd, w, e.Y)

		return 1
	}

	offset, line := taOffsetAt(rd, w, e.X, e.Y)
	taMove(t, offset, line, true)
	w.see(t.caret)

	return 1
}

// Wheel scrolls three lines per step and returns zero if the view stays put.
func (w *Textarea) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	ns := scalar.Clamp(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(rd, w)))

	if ns != t.scroll {
		t.scroll = ns

		w.Invalidate()

		return 1
	}

	return 0
}

// Key handles navigation, clipboard commands and edits while focused.
func (w *Textarea) Key(e *input.Event) int {
	ctx := w.Ctx()
	if ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}

	if w.actionKey(ctx, e) {
		return 1
	}

	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	ks, ctrl := e.Keysym, e.Ctrl()
	edited, keepX := false, false

	switch {
	case input.KeysymIs(ks, "Escape"):
		ctx.EndEdit(false)

		return 1
	case ctrl && input.KeysymIs(ks, "a"):
		SetSelection(w, 0, len(t.Text))
	case ctrl && (input.KeysymIs(ks, "c") || input.KeysymIs(ks, "x")):
		if a, b, sel := w.selection(); sel {
			ctx.Clipboard.Set(t.Text[a:b])

			if input.KeysymIs(ks, "x") {
				edited = taDeleteSelection(rd, w)
			}
		}
	case ctrl && input.KeysymIs(ks, "v"):
		w.paste(ctx)

		return 1
	case input.KeysymIs(ks, "BackSpace"), input.KeysymIs(ks, "Delete"):
		edited = taDeleteKey(rd, w, e)
	default:
		if moved, vertical := taNavigate(rd, w, e); moved {
			keepX = vertical

			break
		}

		ins := taKeyText(e)
		if ins == "" {
			return 0
		}

		taReplaceSelection(rd, w, ins)

		edited = true
	}

	taAfterKey(rd, w, keepX, edited)

	return 1
}

// CursorAt requests the text cursor throughout the field.
func (w *Textarea) CursorAt(x, y int) int {
	return input.CursorText
}

// FinishEdit clears the selection without reverting edits.
func (w *Textarea) FinishEdit(confirm bool) {
	t := taSync(rasm.RendererOf(w), w)

	t.anchor = -1
	t.ime.CaretValid, t.ime.CandValid = false, false
	t.ime.SetAnchor(image.Rectangle{})
	w.Invalidate()
}

// View returns the first line, visible line count and total lines on axis zero.
func (w *Textarea) View(axis int) (first, visible, total int) {
	if axis == 0 {
		rd := rasm.RendererOf(w)
		t := taSync(rd, w)

		return t.scroll, visibleLines(rd, w), t.nlines
	}

	return 0, 1, 1
}

// SetView sets the first visible line on axis zero within the scrollable range.
func (w *Textarea) SetView(axis, first int) {
	if axis == 0 {
		rd := rasm.RendererOf(w)

		taSync(rd, w).scroll = first
		taClampScroll(rd, w)
		w.Invalidate()
	}
}

// Layout sizes growing fields to wrapped content and fixed fields to their row count.
func (w *Textarea) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	available := limits.MaxWidth
	if available == rasm.Unbounded {
		available = 0
	}

	if w.grow {
		wrapWidth := w.measureW
		if wrapWidth <= 0 {
			wrapWidth = scalar.IRound(w.LayoutRect.Xmin+available) - w.X
		}

		wrap := taWrapPx(rd, w, wrapWidth)
		rows := w.nlines

		if !taCurrent(rd, w, wrap) || w.H > 0 && rows > visibleLines(rd, w) {
			rows = taSplit(rd, &w.textareaData, wrap, false)
		}

		contentHeight := float32(rows*taLineH(rd) + taIns(rd, w, 0) + taIns(rd, w, 2))

		if w.maxH > 0 {
			contentHeight = min(contentHeight, hpx(rd, w.maxH))
		}

		return 12 * rd.LayoutUnit(), contentHeight
	}

	pitch := max(1, 1.2*rd.FontSize())

	return 12 * rd.LayoutUnit(), float32(w.Rows)*pitch + max(0, rd.LayoutUnit()-pitch)
}

// Placed wraps text and clamps scrolling to the final viewport.
func (w *Textarea) Placed(rd *rasm.Renderer) {
	wrap := taWrapPx(rd, w, w.W)
	reflow := w.grow && w.measureW <= 0 && wrap != w.wrappedPx

	if taCurrent(rd, w, wrap) {
		taClampScroll(rd, w)
	} else {
		taReindex(rd, w)
	}

	if reflow {
		w.Reflow()
	}

	if ctx := w.Ctx(); ctx != nil && ctx.Focus == &w.Base {
		w.PlaceIME(rd)
	}
}

// PlaceIME updates composition and selection geometry without painting.
func (w *Textarea) PlaceIME(rd *rasm.Renderer) {
	t := taSync(rd, w)
	c := taCaretRect(rd, w, t)

	t.ime.CaretValid, t.ime.CandValid = false, false

	if taLineOf(t, t.caret) >= t.scroll && c.Min.Y <= w.Y+w.H {
		t.ime.SetCandidate(w.X, c.Max.Y+1)
		t.ime.SetCaret(c.Min.X, c.Min.Y, c.Dx(), c.Dy())
	}

	t.ime.SetAnchor(image.Rectangle{})

	if _, _, selected := text.Selection(t.anchor, t.caret); selected {
		lh := taLineH(rd)
		y := w.Y + taIns(rd, w, 0) + (taLineOf(t, t.anchor)-t.scroll)*lh
		x := float32(w.X+taIns(rd, w, 3)) + taCaretX(rd, t, t.anchor)
		t.ime.SetAnchor(rasm.Pixels(scalar.IRound(x), y, 1, lh))
	}
}

// IndexAt maps window coordinates to a caret byte offset on a grapheme boundary.
func (w *Textarea) IndexAt(x, y int) int {
	offset, _ := taOffsetAt(rasm.RendererOf(w), w, x, y)

	return offset
}

func (w *Textarea) selection() (start, end int, ok bool) {
	t := taSync(rasm.RendererOf(w), w)

	return text.Selection(t.anchor, t.caret)
}

func (w *Textarea) see(off int) {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	line := taLineOf(t, scalar.Clamp(off, 0, len(t.Text)))
	vis := visibleLines(rd, w)

	if line < t.scroll {
		t.scroll = line
	} else if line >= t.scroll+vis {
		t.scroll = line - vis + 1
	}

	w.Invalidate()
}

func (w *Textarea) replaceText(s string) {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)

	t.clearSpans()
	taDeleteRaw(t, 0, len(t.Text))
	taInsertRaw(t, 0, s)

	taRefresh(rd, w)
}

func (t *textareaData) clearSpans() {
	if cap(t.spans) > 256 {
		t.spans = nil
	} else {
		t.spans = t.spans[:0]
	}
}

func taMove(t *textareaData, to, line int, extend bool) {
	if extend {
		if t.anchor < 0 {
			t.anchor = t.caret
			t.anchorUpstream = t.upstream
		}
	} else {
		t.anchor = -1
	}

	t.caret = t.editOffset(to)
	t.upstream = line >= 0 && line+1 < t.nlines && t.lines[line+1] == t.caret
}

func taDeleteSelection(rd *rasm.Renderer, n *Textarea) bool {
	a, b, ok := n.selection()
	if !ok {
		return false
	}

	rasm.RecordUndo(n, rasm.UndoText)

	t := taSync(rd, n)
	taDeleteRaw(t, a, b)

	t.caret = a

	return true
}

func taTextF(rd *rasm.Renderer, x, baseline float32, s string, c [4]float32, run *text.Run) {
	if s == "" || c[3] <= 0 {
		return
	}

	rd.R.SetFont(rd.FontFamily(), int(rd.TextMode())|rd.TextDirection)

	px := scalar.FloorF(x + 0.5)
	py := scalar.FloorF(baseline + 0.5)
	shadow := 0

	if rd.TextShadow() {
		shadow = rd.Shadow
	}

	draw := func(x, y float32, ink [4]float32) {
		if run != nil {
			rd.R.DrawTextRun(x, y, run, ink)
		} else {
			rd.R.DrawText(x, y, s, rd.FontSize(), ink)
		}
	}

	switch shadow {
	case 1:
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		draw(px, py+1, sc)
	case 3:
		k := [3]float32{1, 2, 1}

		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				sc := [4]float32{0, 0, 0, 0.5 * c[3] * k[dx+1] * k[dy+1] / 16}
				draw(px+float32(dx), py+1+float32(dy), sc)
			}
		}
	}

	draw(px, py, c)
}

func taDrawLineSpans(
	rd *rasm.Renderer,
	layout *text.Run,
	s string,
	spans []TextSpan,
	offset int,
	x float32,
	line image.Rectangle,
	def color.NRGBA,
) {
	base := rd.TextBaseline(line)
	if len(spans) == 0 {
		taPaintLine(rd, x, base, s, nil, def, layout)

		return
	}

	if layout == nil && utf8.RuneCountInString(s) != len(s) {
		layout = rd.TextLayout(s, false)
	}

	taBackgrounds(rd, s, spans, offset, x, line, layout)

	if layout != nil {
		taDrawClipped(rd, layout, s, spans, offset, x, base, def)

		return
	}

	var blank string

	for pos := offset; pos < offset+len(s); {
		next, ink := taForeground(spans, pos, offset+len(s))
		start := pos - offset
		part := s[start : next-offset]

		pos = next

		if part == blank {
			continue
		}

		if taBlank(rd, part) {
			blank = part

			continue
		}

		taPaintLine(rd, x+rd.TextWidth(s[:start], false), base, part, ink, def, nil)
	}
}

func taDrawClipped(
	rd *rasm.Renderer,
	layout *text.Run,
	s string,
	spans []TextSpan,
	offset int,
	x, base float32,
	def color.NRGBA,
) {
	var pending *color.NRGBA

	left, right := 0, 0
	flush := func() {
		if left < right {
			rd.ClipPush(left, rd.Clip.Min.Y, right-left, rd.Clip.Dy())
			taPaintLine(rd, x, base, s, pending, def, layout)
			rd.ClipPop()
		}
	}

	for pos := offset; pos < offset+len(s); {
		next, ink := taForeground(spans, pos, offset+len(s))

		if pos == offset && next == offset+len(s) {
			taPaintLine(rd, x, base, s, ink, def, layout)

			return
		}

		for l, r := range layout.Selection(pos-offset, next-offset) {
			a, b := scalar.IRound(x+l), scalar.IRound(x+r)
			if b <= rd.Clip.Min.X || a >= rd.Clip.Max.X || a >= b {
				continue
			}

			// Join touching clips in either direction, preserving overlapping grapheme draws.
			if (a == right || b == left) && taSameInk(ink, pending) {
				left, right = min(a, left), max(b, right)

				continue
			}

			flush()

			left, right, pending = a, b, ink
		}

		pos = next
	}

	flush()
}

func taSameInk(a, b *color.NRGBA) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func taBlank(rd *rasm.Renderer, s string) bool {
	if strings.Trim(s, " \t") != "" || rd.UsesBackendMetrics() || rd.R.Alpha() && rd.TextMode()&text.TextLCD != 0 {
		return false
	}

	// A custom face may have visible space glyphs.
	run := rd.TextLayout(s, false)
	if _, _, _, _, _, ok := run.Mask(); ok || run == nil {
		return false
	}

	if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
		_, _, _, _, _, ok := run.Shadow().Mask()

		return !ok
	}

	return true
}

func taForeground(spans []TextSpan, pos, end int) (int, *color.NRGBA) {
	var ink *color.NRGBA

	for i := range spans {
		span := &spans[i]
		if !span.HasColor {
			continue
		}

		if span.Start > pos {
			end = min(end, span.Start)
		} else if span.End > pos {
			ink = &span.Color
			end = min(end, span.End)
		}
	}

	return end, ink
}

func taBackgrounds(
	rd *rasm.Renderer,
	s string,
	spans []TextSpan,
	offset int,
	x float32,
	line image.Rectangle,
	layout *text.Run,
) {
	y, h := float32(line.Min.Y), float32(line.Dy())

	for _, span := range spans {
		start, end := max(0, span.Start-offset), min(len(s), span.End-offset)
		if !span.HasBackgroundColor || start >= end {
			continue
		}

		if layout == nil {
			rd.Fill(x+rd.TextWidth(s[:start], false), y, rd.TextWidth(s[start:end], false), h, span.BackgroundColor)

			continue
		}

		for l, r := range layout.Selection(start, end) {
			rd.Fill(x+l, y, r-l, h, span.BackgroundColor)
		}
	}
}

func taPaintLine(rd *rasm.Renderer, x, base float32, s string, ink *color.NRGBA, def color.NRGBA, layout *text.Run) {
	switch {
	case layout.Contextual():
		c := colors.RGBA(def)
		if ink != nil {
			c = colors.RGBA(*ink)
		}

		taTextF(rd, x, base, s, c, layout)
	case ink == nil:
		rasm.DrawTextAt(rd, x, base, s, def, false)
	default:
		taTextF(rd, x, base, s, colors.RGBA(*ink), nil)
	}
}

func taDrawCaretLine(rd *rasm.Renderer, n *Textarea, a, b int, x float32, line *image.Rectangle, def color.NRGBA) {
	t := &n.textareaData
	c := &t.ime
	at := scalar.Clamp(t.caret, a, b)
	content, _ := c.Compose(t.Text[a:b], at-a)

	var spans []TextSpan

	for _, span := range t.spans {
		if span.End <= a || span.Start >= b {
			continue
		}

		if span.Start >= at {
			span.Start += len(c.Text)
		}

		if span.End > at {
			span.End += len(c.Text)
		}

		spans = append(spans, span)
	}

	taDrawLineSpans(rd, nil, content, spans, a, x, *line, def)
	static.Underline(c, rd, content, at-a, x, float32(line.Max.Y), def)
}

func taDrawState(n *Textarea, focused bool) int {
	st := 0
	if !n.Enabled() {
		st = rasm.STDisabled
	} else if n.Hovered() {
		st = rasm.STHover
	}

	if focused {
		st = rasm.STSelect
	}

	return st
}

func (w *Textarea) drawCaret(rd *rasm.Renderer, y, height int) {
	c := taCaretRect(rd, w, &w.textareaData)
	rd.Fill(float32(c.Min.X), float32(y)+1, float32(c.Dx()), float32(height)-2, rd.Theme.Cursor)
}

func taStep(t *textareaData, pos int, next, word bool) int {
	return text.Step(t.Text, pos, next, word)
}

func taHorizontal(rd *rasm.Renderer, n *Textarea, right, ctrl, shift bool) {
	t := &n.textareaData
	if a, b, sel := n.selection(); sel && !shift {
		if taLineOf(t, a) == taLineOf(t, b) && taCaretX(rd, t, a) > taCaretX(rd, t, b) {
			a, b = b, a
		}

		if right {
			a = b
		}

		taMove(t, a, taLineOf(t, a), false)

		return
	}

	if ctrl {
		taMove(t, taStep(t, t.caret, right, true), -1, shift)

		return
	}

	line := taLineOf(t, t.caret)
	start, end := t.lines[line], taLineEnd(t, line)

	layout := taLayout(rd, t, line, t.Text[start:end])
	if layout == nil {
		taMove(t, taStep(t, t.caret, right, false), -1, shift)

		return
	}

	next := t.editOffset(start + layout.Move(t.caret-start, right))
	forward := right != (layout.Direction() == gpu.FontRTL)

	switch {
	case next != t.caret:
		taMove(t, next, line, shift)
	case forward && line+1 < t.nlines:
		taEnterLine(rd, t, line+1, right, shift)
	case !forward && line > 0:
		taEnterLine(rd, t, line-1, right, shift)
	}
}

func taEnterLine(rd *rasm.Renderer, t *textareaData, line int, right, shift bool) {
	start, end := t.lines[line], taLineEnd(t, line)
	layout := taLayout(rd, t, line, t.Text[start:end])
	x := float32(0)

	if !right {
		x = layout.Width() + 1
	}

	taMove(t, start+layout.HitTest(x), line, shift)
}

func taNavigate(rd *rasm.Renderer, n *Textarea, e *input.Event) (handled, keepX bool) {
	t := &n.textareaData
	ks := e.Keysym
	ctrl, shift := e.Ctrl(), e.Shift()

	switch {
	case input.KeysymIs(ks, "Left"), input.KeysymIs(ks, "Right"):
		taHorizontal(rd, n, input.KeysymIs(ks, "Right"), ctrl, shift)
	case input.KeysymIs(ks, "Home"):
		start := 0
		if !ctrl {
			start = t.lines[taLineOf(t, t.caret)]
		}

		taMove(t, start, -1, shift)
	case input.KeysymIs(ks, "End"):
		line := taLineOf(t, t.caret)
		if ctrl {
			line = t.nlines - 1
		}

		taMove(t, taLineEnd(t, line), line, shift)
	default:
		var delta int

		switch {
		case input.KeysymIs(ks, "Up"):
			delta = -1
		case input.KeysymIs(ks, "Down"):
			delta = 1
		case input.KeysymIs(ks, "Prior"):
			delta = -visibleLines(rd, n)
		case input.KeysymIs(ks, "Next"):
			delta = visibleLines(rd, n)
		default:
			return false, false
		}

		target := scalar.Clamp(taLineOf(t, t.caret)+delta, 0, t.nlines-1)
		taMove(t, taColAt(rd, t, target, t.wantX), target, shift)

		return true, true
	}

	return true, false
}

func taDeleteKey(rd *rasm.Renderer, n *Textarea, e *input.Event) bool {
	t := &n.textareaData
	if taDeleteSelection(rd, n) {
		return true
	}

	forward := input.KeysymIs(e.Keysym, "Delete")
	if (forward && t.caret >= len(t.Text)) || (!forward && t.caret <= 0) {
		return false
	}

	rasm.RecordUndo(n, rasm.UndoText)

	next := taStep(t, t.caret, forward, e.Ctrl())
	start, end := min(t.caret, next), max(t.caret, next)
	taDeleteRaw(t, start, end)

	t.caret = start

	return true
}

func taKeyText(e *input.Event) string {
	switch {
	case input.KeysymIs(e.Keysym, "Paste"):
		return e.Text
	case input.KeysymIs(e.Keysym, "Tab"):
		return "    "
	case input.KeysymIs(e.Keysym, "Return"), input.KeysymIs(e.Keysym, "KP_Enter"):
		return "\n"
	case e.Text != "" && e.Text[0] >= 0x20 && !e.Ctrl():
		return e.Text
	}

	return ""
}

func taReplaceSelection(rd *rasm.Renderer, n *Textarea, s string) {
	t := &n.textareaData
	rasm.RecordUndo(n, rasm.UndoText)
	taDeleteSelection(rd, n)
	taInsertRaw(t, t.caret, s)

	t.caret += len(s)
}

func taAfterKey(rd *rasm.Renderer, n *Textarea, keepX, edited bool) {
	t := &n.textareaData
	if edited {
		taRefresh(rd, n)
	}

	if !keepX {
		t.wantX = taCaretX(rd, t, t.caret)
	}

	if edited {
		taChanged(rd, n)
	}

	n.see(t.caret)
}

func (w *Textarea) actionKey(ctx *rasm.Context, e *input.Event) bool {
	mods := e.Mods & (input.Shift | input.Ctrl | input.Alt)
	if w.OnSubmit != nil && mods == w.SubmitMods &&
		(input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter")) {
		if !ctx.IME.Composing() {
			w.OnSubmit(w.TextValue())
		}

		return true
	}

	return false
}

func (w *Textarea) paste(ctx *rasm.Context) {
	var (
		insertion string
		ok        bool
	)

	if w.OnPasteImage != nil && ctx.Clipboard.HasImageReader() {
		img, found := ctx.Clipboard.Image()
		if ctx.Focus != &w.Base {
			return
		}

		if found {
			w.OnPasteImage(img)

			return
		}

		insertion, ok = ctx.Host.ClipGet()
	} else {
		insertion, ok = ctx.Clipboard.PasteText()
	}

	if !ok || ctx.Focus != &w.Base {
		return
	}

	rd := rasm.RendererOf(w)
	taReplaceSelection(rd, w, insertion)
	taAfterKey(rd, w, false, true)
}

// Use a line pitch of 1.2 em for Inter.
func taLineH(rd *rasm.Renderer) int {
	return max(1, scalar.IRound(1.2*rd.FontSize()))
}

// taIns returns the text inset for the top, right, bottom or left side, numbered from zero.
func taIns(rd *rasm.Renderer, n *Textarea, side int) int {
	t := &n.textareaData

	var base int

	switch side {
	case 1, 3:
		base = rd.Pad()
	case 0:
		base = (max(0, rd.Unit()-taLineH(rd)) + 1) / 2
	default:
		base = max(0, rd.Unit()-taLineH(rd)) / 2
	}

	if t.grow {
		base += scalar.IRound(hpx(rd, t.pad[side]))
	}

	return base
}

// hpx converts CSS pixels to device pixels.
func hpx(rd *rasm.Renderer, css float32) float32 {
	return css * rd.Scale()
}

// taSplit counts visual lines and optionally records their starts and soft wraps.
func taSplit(rd *rasm.Renderer, t *textareaData, wrapPx int, store bool) int {
	lines, directions := t.lines[:0], t.directions[:0]
	if store {
		clear(t.contextual)
	}

	count := 0

	a := 0
	for {
		b := a
		for b < len(t.Text) && t.Text[b] != '\n' {
			b++
		}

		count++

		if store {
			lines = append(lines, a)
			directions = append(directions, 0)
		}

		if wrapPx > 0 && b > a {
			paragraph := rd.TextLayout(t.Text[a:b], false)
			first := len(lines) - 1

			for offset := range paragraph.Wrap(float32(wrapPx)) {
				count++

				if store {
					lines = append(lines, a+offset)

					dir := uint8(paragraph.Direction() & (gpu.FontLTR | gpu.FontRTL))

					directions[len(directions)-1] = dir
					directions = append(directions, dir)
				}
			}

			if store && first < len(lines)-1 && utf8.RuneCountInString(t.Text[a:b]) != b-a {
				taContext(t, paragraph, lines, first, b)
			}
		}

		if b >= len(t.Text) {
			break
		}

		a = b + 1
	}

	if store {
		t.lines = lines
		t.directions = directions
	}

	return count
}

func taContext(t *textareaData, paragraph *text.Run, lines []int, first, end int) {
	start := lines[first]
	for i := first; i < len(lines); i++ {
		stop := end
		if i+1 < len(lines) {
			stop = lines[i+1]
		}

		if run := paragraph.Line(lines[i]-start, stop-start); run.Contextual() {
			if t.contextual == nil {
				t.contextual = make(map[int]*text.Run)
			}

			t.contextual[i] = run
		}
	}
}

func taWraps(n *Textarea) bool {
	return n.grow || (n.HTML && !n.nowrap)
}

// taWrapPx returns the available text width or zero when wrapping is disabled.
func taWrapPx(rd *rasm.Renderer, n *Textarea, w int) int {
	if taWraps(n) && w > 0 {
		return max(1, w-taIns(rd, n, 1)-taIns(rd, n, 3))
	}

	return 0
}

func taBarW(rd *rasm.Renderer) int {
	return max(2, scalar.IRound(hpx(rd, 5)))
}

func taBarPad(rd *rasm.Renderer) int {
	return max(1, scalar.IRound(hpx(rd, 2)))
}

func taReflowEdit(rd *rasm.Renderer, n *Textarea) bool {
	t := &n.textareaData
	if t.plainParagraph && t.nlines > 32 && t.wrappedPx > 0 {
		return taReflowWords(rd, n)
	}

	start := strings.LastIndexByte(t.Text[:t.prefix], '\n') + 1
	end := len(t.Text) - t.suffix
	tail, _, found := strings.Cut(t.Text[end:], "\n")

	end += len(tail)

	if start == 0 && !found {
		return false
	}

	wrap := t.wrappedPx
	visible := visibleLines(rd, n)
	scroll := wrap > 0 && n.H > 0 && t.nlines > visible

	if scroll {
		if t.newlines < visible {
			return false
		}

		wrap = max(1, wrap-taBarW(rd)-taBarPad(rd))
	}

	part := textareaData{Text: t.Text[start:end]}
	taSplit(rd, &part, wrap, true)

	delta := len(t.Text) - t.indexedLen
	first, _ := slices.BinarySearch(t.lines, start)
	last, _ := slices.BinarySearch(t.lines, end-delta+1)
	count := t.nlines - (last - first) + len(part.lines)

	if !scroll && wrap > 0 && n.H > 0 && count > visible {
		return false
	}

	taSpliceLines(t, &part, first, last, start)

	return true
}

func taSpliceLines(t, part *textareaData, first, last, start int) {
	delta := len(t.Text) - t.indexedLen

	for i := range part.lines {
		part.lines[i] += start
	}

	for i := last; delta != 0 && i < t.nlines; i++ {
		t.lines[i] += delta
	}

	if len(t.contextual)+len(part.contextual) > 0 {
		taSpliceContext(t, part, first, last)
	}

	t.lines = slices.Replace(t.lines, first, last, part.lines...)
	t.directions = slices.Replace(t.directions, first, last, part.directions...)
	t.nlines = len(t.lines)
	taIndexed(t)
}

func plainWords(s string) bool {
	for i := range len(s) {
		c := s[i]
		letter := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'

		if c != ' ' && !letter {
			return false
		}
	}

	return true
}

func taReflowWords(rd *rasm.Renderer, n *Textarea) bool {
	t := &n.textareaData
	end := len(t.Text) - t.suffix

	if end < t.prefix || t.suffix == 0 || !plainWords(t.Text[t.prefix:end]) {
		return false
	}

	first := max(0, taLineOf(t, t.prefix)-2)
	start := t.lines[first]

	if start > 0 && t.Text[start-1] != ' ' {
		return false
	}

	wrap := t.wrappedPx
	visible := visibleLines(rd, n)

	if n.H > 0 && t.nlines > visible {
		sample := t.Text[:min(len(t.Text), 4096)]
		if taSplit(rd, &textareaData{Text: sample}, wrap, false) <= visible {
			return false
		}

		wrap = max(1, wrap-taBarW(rd)-taBarPad(rd))
	}

	delta := len(t.Text) - t.indexedLen
	stop := end + min(t.suffix, 2048)
	part := textareaData{Text: t.Text[start:stop]}
	taSplit(rd, &part, wrap, true)

	for i, off := range part.lines {
		next := off + start

		if next <= end || i == 0 {
			continue
		}

		last, ok := slices.BinarySearch(t.lines, next-delta)
		if !ok {
			continue
		}

		count := t.nlines + i - (last - first)
		if (count > visible) != (t.nlines > visible) {
			return false
		}

		part.lines, part.directions = part.lines[:i], part.directions[:i]
		taSpliceLines(t, &part, first, last, start)

		return true
	}

	return false
}

func taSpliceContext(t, part *textareaData, first, last int) {
	next := make(map[int]*text.Run)

	for i, run := range t.contextual {
		if i < first {
			next[i] = run
		} else if i >= last {
			next[i+first+len(part.lines)-last] = run
		}
	}

	for i, run := range part.contextual {
		next[first+i] = run
	}

	t.contextual = next
}

func taIndexed(t *textareaData) {
	t.indexedLen, t.prefix, t.suffix = len(t.Text), len(t.Text), len(t.Text)
	t.upstream = t.upstream && taSoftBoundary(t, t.caret)
	t.anchorUpstream = t.anchorUpstream && taSoftBoundary(t, t.anchor)
}

func taSoftBoundary(t *textareaData, off int) bool {
	line, ok := slices.BinarySearch(t.lines, off)

	return ok && line > 0 && !taLineHardEnd(t, line-1)
}

func taReindex(rd *rasm.Renderer, n *Textarea) {
	t := &n.textareaData

	t.plainParagraph = t.newlines == 0 && plainWords(t.Text)

	wrap := taWrapPx(rd, n, n.W)

	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.wrappedMode = rd.TextMode()
	t.wrappedSize = rd.FontSize()
	t.wrappedFamily = rd.FontFamily()
	t.wrappedGen = rd.TextResources().TextGeneration()
	t.nlines = taSplit(rd, t, wrap, true)

	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(rd, n) {
		// the scroller takes its width from the text
		t.nlines = taSplit(rd, t, max(1, wrap-taBarW(rd)-taBarPad(rd)), true)
	}

	taIndexed(t)
	taClampScroll(rd, n)
}

func taClampScroll(rd *rasm.Renderer, n *Textarea) {
	n.scroll = scalar.Clamp(n.scroll, 0, max(0, n.nlines-visibleLines(rd, n)))
}

func taCurrent(rd *rasm.Renderer, n *Textarea, wrap int) bool {
	return wrap == n.wrappedPx && (wrap == 0 || n.wrappedH == n.H && n.wrappedMode == rd.TextMode() &&
		n.wrappedSize == rd.FontSize() && n.wrappedFamily == rd.FontFamily() && n.wrappedGen == rd.TextResources().TextGeneration())
}

// taSync wraps the buffer for the current width.
func taSync(rd *rasm.Renderer, n *Textarea) *textareaData {
	t := &n.textareaData
	wrap := taWrapPx(rd, n, n.W)

	if !taCurrent(rd, n, wrap) {
		taReindex(rd, n)
	}

	return t
}

func taLineEnd(t *textareaData, line int) int {
	if line+1 < t.nlines {
		if !taLineHardEnd(t, line) {
			return t.lines[line+1]
		}

		return t.lines[line+1] - 1
	}

	return len(t.Text)
}

// taLineHardEnd reports whether a newline rather than wrapping ends the line.
func taLineHardEnd(t *textareaData, line int) bool {
	return line+1 < t.nlines && t.Text[t.lines[line+1]-1] == '\n'
}

func taLineOf(t *textareaData, off int) int {
	lo, hi := 0, t.nlines-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if t.lines[mid] <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}

	upstream := off == t.caret && t.upstream || off != t.caret && off == t.anchor && t.anchorUpstream
	if lo > 0 && off == t.lines[lo] && upstream {
		return lo - 1
	}

	return lo
}

func visibleLines(rd *rasm.Renderer, n *Textarea) int {
	return max(1, (n.H-taIns(rd, n, 0)-taIns(rd, n, 2))/taLineH(rd))
}

func taLayout(rd *rasm.Renderer, t *textareaData, line int, content string) *text.Run {
	if run := t.contextual[line]; run != nil && content == t.Text[t.lines[line]:taLineEnd(t, line)] {
		return run
	}

	flags := int(rd.TextMode()) | int(t.directions[line])

	return rd.TextResources().Layout(rd.FontFamily(), flags, rd.FontSize(), content)
}

// taColAt returns the byte offset closest to a pixel on the line.
func taColAt(rd *rasm.Renderer, t *textareaData, line int, px float32) int {
	a := t.lines[line]
	b := taLineEnd(t, line)

	if layout := taLayout(rd, t, line, t.Text[a:b]); layout != nil {
		return a + layout.HitTest(px)
	}

	return b
}

func taOffsetAt(rd *rasm.Renderer, n *Textarea, x, y int) (offset, row int) {
	t := taSync(rd, n)
	line := scalar.Clamp((y-n.Y-taIns(rd, n, 0))/taLineH(rd)+t.scroll, 0, t.nlines-1)

	offset = taColAt(rd, t, line, float32(x-n.X-taIns(rd, n, 3)))

	return t.editOffset(offset), line
}

func taCaretX(rd *rasm.Renderer, t *textareaData, off int) float32 {
	line := taLineOf(t, off)

	start := t.lines[line]
	content := t.Text[start:taLineEnd(t, line)]
	cursor := off - start

	if off == t.caret && t.ime.Text != "" {
		content, cursor = t.ime.Compose(content, cursor)
	}

	if layout := taLayout(rd, t, line, content); layout != nil {
		return layout.Caret(cursor)
	}

	return 0
}

func taBarRects(rd *rasm.Renderer, n *Textarea) (track, thumb image.Rectangle) {
	pad, bw := taBarPad(rd), taBarW(rd)
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(rd, n)

	track = rasm.Pixels(n.X+n.W-pad-bw, top, bw, h)

	f := float32(h) / float32(max(1, n.nlines))
	th := scalar.Clamp(int(scalar.Ceil(f*float32(vis))), min(h, scalar.IRound(hpx(rasm.RendererOf(n), 10))), h)
	ty := scalar.Clamp(top+int(scalar.Ceil(f*float32(n.scroll))), top, top+h-th)

	thumb = rasm.Pixels(track.Min.X, ty, bw, th)

	return track, thumb
}

// taBarTo moves the thumb to follow the pointer at y.
func taBarTo(rd *rasm.Renderer, n *Textarea, y int) {
	pad := taBarPad(rd)
	h := max(1, n.H-2*pad)
	rng := max(0, n.nlines-visibleLines(rd, n))
	k := scalar.Clamp(float32(y-n.Y-pad)/float32(h), 0, 1)

	n.scroll = scalar.Clamp(int(k*float32(rng)+0.5), 0, rng)
	n.Invalidate()
}
