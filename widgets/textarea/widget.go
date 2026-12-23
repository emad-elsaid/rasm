// SPDX-License-Identifier: GPL-3.0-or-later

// Package textarea edits multiline UTF-8 text with styled spans and vertical scrolling.
package textarea

import (
	"image"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/textnav"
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
	w.Stale()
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

func taRefresh(rd *rasm.Renderer, n *Textarea) {
	taReindex(rd, n)

	if n.grow {
		n.Relayout()
	}

	n.Invalidate()
}

func taChanged(rd *rasm.Renderer, n *Textarea) {
	taRefresh(rd, n)

	if n.OnChange != nil {
		n.OnChange()
	}

	t := taSync(rd, n)
	rasm.Emit(n, rasm.EvChange, nil, float64(t.caret), 0)
}

// taInsertRaw keeps spans attached to their text.
func taInsertRaw(t *textareaData, off int, s string) {
	n := len(s)

	off = scalar.ClampI(off, 0, t.len)
	t.text = t.text[:off] + s + t.text[off:]

	t.len += n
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
	a = scalar.ClampI(a, 0, t.len)
	b = scalar.ClampI(b, a, t.len)
	t.text = t.text[:a] + t.text[b:]

	t.len -= b - a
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

// Insert inserts text at a byte offset.
func Insert(n *Textarea, off int, text string) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)

	off = scalar.ClampI(off, 0, t.len)
	taInsertRaw(t, off, text)

	if t.caret >= off {
		t.caret += len(text)
	}

	t.anchor = -1

	taRefresh(rd, n)
}

// Delete removes the text between two byte offsets.
func Delete(n *Textarea, a, b int) {
	rd := rasm.RendererOf(n)
	t := taSync(rd, n)

	a = scalar.ClampI(a, 0, t.len)
	b = scalar.ClampI(b, a, t.len) // a reversed range deletes nothing
	taDeleteRaw(t, a, b)

	if t.caret > a {
		t.caret = max(a, t.caret-(b-a))
	}

	t.anchor = -1

	taRefresh(rd, n)
}

// DeleteSurrounding deletes up to before and after bytes at rune boundaries, preserving undo and live updates.
func DeleteSurrounding(n *Textarea, before, after int) bool {
	return n.DeleteSurrounding(before, after)
}

// DeleteSurrounding deletes whole runes around the caret through the key path.
func (w *Textarea) DeleteSurrounding(before, after int) bool {
	t := taSync(rasm.RendererOf(w), w)
	ctx := w.Ctx()

	if ctx == nil {
		return false
	}

	a, b := taRuneWindow(t.text, t.caret, before, after)
	nb := utf8.RuneCountInString(t.text[a:t.caret])
	na := utf8.RuneCountInString(t.text[t.caret:b])

	t.anchor = -1 // surrounding deletion ignores the selection

	for range nb {
		ctx.Key("", "BackSpace", 0)
	}

	for range na {
		ctx.Key("", "Delete", 0)
	}

	return nb+na > 0
}

// taRuneWindow clamps a caret's before/after byte window to rune starts.
func taRuneWindow(s string, caret, before, after int) (a, b int) {
	caret = scalar.ClampI(caret, 0, len(s))

	a, b = max(0, caret-before), min(len(s), caret+after)
	for a < caret && a > 0 && !utf8.RuneStart(s[a]) {
		a++
	}

	for b > caret && b < len(s) && !utf8.RuneStart(s[b]) {
		b--
	}

	return a, b
}

// Caret returns the caret's byte offset.
func Caret(n *Textarea) int {
	return taSync(rasm.RendererOf(n), n).caret
}

// SetCaret moves the caret to a byte offset.
func SetCaret(n *Textarea, off int) {
	t := taSync(rasm.RendererOf(n), n)

	t.caret = scalar.ClampI(off, 0, t.len)
	t.anchor = -1

	n.Invalidate()
}

// DeleteSelection removes the selection and reports whether text was deleted.
func DeleteSelection(n *Textarea) bool {
	return n.DeleteSelection()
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

// Selection returns the selected byte range and whether a selection exists.
func Selection(n *Textarea) (start, end int, ok bool) {
	return n.selection()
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
	lh := taLineH(w)
	y := w.Y + taIns(w, 0) + (taLineOf(t, t.caret)-t.scroll)*lh
	x := float32(w.X+taIns(w, 3)) + taCaretX(rd, t, t.caret) + rd.ImeCaretOffset(&t.ime, false)
	width := max(1, scalar.IRound(0.1*float32(rd.Unit())))

	return rasm.Pixels(int(scalar.FloorF(x)), y, width, lh)
}

// Draw paints visible lines, selection, caret and IME composition.
func (w *Textarea) Draw(rd *rasm.Renderer) {
	t := taSync(rd, w)
	ctx := w.Ctx()
	focused := ctx != nil && ctx.Focus == &w.Base
	r := rasm.NodeRect(w)
	st := taDrawState(w, focused)
	colors := rd.WidgetState(&rd.Theme.Textfield, st)
	rd.Control(&colors).Text(r, st, w.Corners)

	top := w.Y + taIns(w, 0)
	lh := taLineH(w)
	rd.ClipPush(w.X+2, w.Y+2, w.W-4, w.H-4)

	t.scroll = scalar.ClampI(t.scroll, 0, max(0, t.nlines-1))

	a, b, sel := w.selection()

	x0 := float32(w.X + taIns(w, 3))
	w.selectionGeometry(rd, focused && sel)

	caretLine := taLineOf(t, t.caret)

	for line := t.scroll; line < t.nlines; line++ {
		y := top + (line-t.scroll)*lh
		if y > w.Y+w.H {
			break
		}

		la, lb := t.lines[line], taLineEnd(t, line)
		if sel && a < lb+1 && b > la { // selection on this line
			s0 := max(a, la)
			s1 := min(b, lb)
			sx := x0 + rd.TextWidth(t.text[la:s0], false)
			sw := rd.TextWidth(t.text[s0:s1], false)

			if b > lb && taLineHardEnd(t, line) {
				sw += rd.FontSize() * 0.4 // the newline
			}

			rd.Fill(sx, float32(y), sw, float32(lh), rd.Theme.Selection)
		}

		lr := rasm.Pixels(w.X, y, w.W, lh)
		if focused && len(t.ime.Text) > 0 && line == caretLine {
			taDrawCaretLine(rd, w, la, lb, x0, &lr, colors.Text)
		} else {
			taDrawLineSpans(rd, t, la, lb, x0, &lr, colors.Text)
		}

		if focused && line == caretLine {
			c := w.CaretRect()
			rd.Fill(float32(c.Min.X), float32(y)+1, float32(c.Dx()),
				float32(lh)-2, rd.Theme.Cursor)
			t.ime.SetCandidate(w.X, y+lh+1) // the caret line's lower edge
			t.ime.SetCaret(c.Min.X, c.Min.Y, c.Dx(), c.Dy())
		}
	}

	rd.ClipPop()
}

// Press focuses the field and positions the caret or starts scrolling.
func (w *Textarea) Press(e *input.Event) int {
	rd := rasm.RendererOf(w)
	ctx := w.Ctx()

	if ctx != nil && ctx.Focus != &w.Base {
		ctx.ImeCommit() // the composition stays in the field being left

		if ctx.Focus != nil {
			if editor, ok := ctx.Focus.Widget.(rasm.Editor); ok {
				editor.FinishEdit(true)
			}
		}

		ctx.Focus = &w.Base
	}

	t := taSync(rd, w)

	t.barDrag = false

	if taBarShown(w) { // on the scroller: scroll to the mouse
		track, _ := taBarRects(w)
		if e.X >= track.Min.X-taBarPad(w) {
			t.barDrag = true

			taBarTo(w, e.Y)

			return 1
		}
	}

	taMove(t, taOffsetAt(rd, w, e.X, e.Y), e.Shift())

	t.wantX = taCaretX(rd, t, t.caret)

	w.Invalidate()

	return 1
}

// Dbl selects the word at the pointer.
func (w *Textarea) Dbl(e *input.Event) int {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	a, b := textnav.StrCursorStepBoundsUTF8(t.text, taOffsetAt(rd, w, e.X, e.Y))

	t.anchor = a
	t.caret = b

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
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (w *Textarea) CollapseSelection() {
	w.anchor = -1
}

// Drag moves the scrollbar or extends the selection to the pointer.
func (w *Textarea) Drag(e *input.Event) int {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)

	if t.barDrag {
		taBarTo(w, e.Y)

		return 1
	}

	if t.anchor < 0 {
		t.anchor = t.caret
	}

	t.caret = taOffsetAt(rd, w, e.X, e.Y)
	w.see(t.caret)

	return 1
}

// Wheel scrolls three lines per step and returns zero if the view stays put.
func (w *Textarea) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	t := taSync(rasm.RendererOf(w), w)
	ns := scalar.ClampI(t.scroll-3*e.Delta, 0, max(0, t.nlines-visibleLines(w)))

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
		ctx.Focus = nil
		t.anchor = -1

		w.Invalidate()

		return 1
	case ctrl && input.KeysymIs(ks, "a"):
		t.anchor = 0
		t.caret = t.len
	case ctrl && (input.KeysymIs(ks, "c") || input.KeysymIs(ks, "x")):
		if a, b, sel := w.selection(); sel {
			ctx.Clipboard.Set(t.text[a:b])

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

		t.anchor = -1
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
	taSync(rasm.RendererOf(w), w).anchor = -1
	w.Invalidate()
}

// View returns the first line, visible line count and total lines on axis zero.
func (w *Textarea) View(axis int) (first, visible, total int) {
	if axis == 0 {
		t := taSync(rasm.RendererOf(w), w)

		return t.scroll, visibleLines(w), t.nlines
	}

	return 0, 1, 1
}

// SetView sets the first visible line on axis zero without clamping.
func (w *Textarea) SetView(axis, first int) {
	if axis == 0 {
		taSync(rasm.RendererOf(w), w).scroll = first
	}
}

// Arrange invalidates content height when wrapping follows the allocated width.
func (w *Textarea) Arrange(rd *rasm.Renderer) {
	if w.grow && w.measureW <= 0 && taWrapPx(w, w.W) != w.wrappedPx {
		taReindex(rd, w)
		w.Reflow()
	}
}

// Measure sizes growing fields to wrapped content and fixed fields to their row count.
func (w *Textarea) Measure(rd *rasm.Renderer) (float32, float32) {
	if w.grow {
		width := w.measureW
		if width <= 0 {
			width = w.W
		}

		rows := taSplit(rd, &w.textareaData, taWrapPx(w, width), false)
		height := float32(rows*taLineH(w) + taIns(w, 0) + taIns(w, 2))

		if w.maxH > 0 {
			height = min(height, hpx(rd, w.maxH))
		}

		return 12 * rd.LayoutUnit(), height
	}

	pitch := max(1, 1.2*rd.FontSize())

	return 12 * rd.LayoutUnit(), float32(w.Rows)*pitch + max(0, rd.LayoutUnit()-pitch)
}

func (w *Textarea) selection() (start, end int, ok bool) {
	t := taSync(rasm.RendererOf(w), w)
	if t.anchor < 0 || t.anchor == t.caret {
		return 0, 0, false
	}

	start, end = t.anchor, t.caret
	if start > end {
		start, end = end, start
	}

	return start, end, true
}

// SetSelection selects text between two byte offsets.
func SetSelection(n *Textarea, a, b int) {
	t := taSync(rasm.RendererOf(n), n)

	t.anchor = scalar.ClampI(a, 0, t.len)
	t.caret = scalar.ClampI(b, 0, t.len)

	n.Invalidate()
}

// SetSpans replaces the styling for byte ranges in the text.
func SetSpans(n *Textarea, spans []TextSpan) {
	t := taSync(rasm.RendererOf(n), n)

	t.spans = append([]TextSpan(nil), spans...)

	n.Invalidate()
}

// See scrolls the given byte offset into view.
func See(n *Textarea, off int) {
	n.see(off)
}

func (w *Textarea) see(off int) {
	t := taSync(rasm.RendererOf(w), w)
	line := taLineOf(t, scalar.ClampI(off, 0, t.len))
	vis := visibleLines(w)

	if line < t.scroll {
		t.scroll = line
	} else if line >= t.scroll+vis {
		t.scroll = line - vis + 1
	}

	w.Invalidate()
}

// SetText replaces the entire buffer and clears its styling.
func SetText(n *Textarea, s string) bool {
	n.replaceText(s)

	return true
}

func (w *Textarea) replaceText(s string) {
	rd := rasm.RendererOf(w)
	t := taSync(rd, w)
	taDeleteRaw(t, 0, t.len)

	t.spans = nil
	taInsertRaw(t, 0, s)

	t.caret = min(t.caret, t.len)
	t.anchor = -1

	taRefresh(rd, w)
}

// Text returns the current buffer contents.
func Text(n *Textarea) string {
	return n.TextValue()
}

func taMove(t *textareaData, to int, extend bool) {
	if extend {
		if t.anchor < 0 {
			t.anchor = t.caret
		}
	} else {
		t.anchor = -1
	}

	t.caret = scalar.ClampI(to, 0, t.len)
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
	t.anchor = -1

	return true
}

func taTextF(rd *rasm.Renderer, x, baseline float32, s string, c [4]float32) {
	if s == "" || c[3] <= 0 {
		return
	}

	rd.R.SetFont(rd.FontFamily(), int(rd.TextMode()))

	px := scalar.FloorF(x + 0.5)
	py := scalar.FloorF(baseline + 0.5)
	shadow := 0

	if rd.TextShadow() {
		shadow = rd.Shadow
	}

	switch shadow {
	case 1:
		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	case 3:
		k := [3]float32{1, 2, 1}

		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				sc := [4]float32{0, 0, 0, 0.5 * c[3] * k[dx+1] * k[dy+1] / 16}
				rd.R.DrawText(px+float32(dx), py+1+float32(dy), s, rd.FontSize(), sc)
			}
		}
	}

	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

// Draw backgrounds before text, splitting at span boundaries so later spans win.
func taDrawLineSpans(rd *rasm.Renderer, t *textareaData, a, b int, x float32, line *image.Rectangle, def [4]uint8) {
	a = scalar.ClampI(a, 0, t.len)

	b = scalar.ClampI(b, 0, t.len)
	for i := range t.spans { // backgrounds first
		s := &t.spans[i]
		s0 := scalar.ClampI(max(s.Start, a), 0, t.len)
		s1 := scalar.ClampI(min(s.End, b), 0, t.len)

		if s.HasBg && s1 > s0 {
			sx := x + rd.TextWidth(t.text[a:s0], false)
			rd.FillF(sx, float32(line.Min.Y), rd.TextWidth(t.text[s0:s1], false), float32(line.Dy()), s.Bg)
		}
	}

	base := rd.TextBaseline(*line)

	pos := a
	for pos < b {
		next := b

		var col *[4]float32

		for i := range t.spans {
			s := &t.spans[i]
			if s.Start <= pos && s.End > pos {
				if s.HasFg {
					col = &s.Fg
				}

				next = min(next, s.End)
			} else if s.Start > pos {
				next = min(next, s.Start)
			}
		}

		if next <= pos { // a malformed span would stall the walk
			next = b
		}

		sx := x + rd.TextWidth(t.text[a:pos], false)
		if col != nil {
			taTextF(rd, sx, base, t.text[pos:min(next, b)], *col)
		} else {
			rd.TextOut(sx, base, t.text[pos:min(next, b)], def, false)
		}

		pos = next
	}
}

// taDrawCaretLine underlines the active IME composition.
func taDrawCaretLine(rd *rasm.Renderer, n *Textarea, a, b int, x float32, line *image.Rectangle, def [4]uint8) {
	t := &n.textareaData
	c := &t.ime
	caret := scalar.ClampI(t.caret, a, t.len)
	cx := x + rd.TextWidth(t.text[a:caret], false)
	taDrawLineSpans(rd, t, a, caret, x, line, def)
	rd.TextOut(cx, rd.TextBaseline(*line), c.Text, def, false)
	taDrawLineSpans(rd, t, caret, b, cx+rd.TextWidth(c.Text, false), line, def)
	rd.ImeDrawUnderline(c, cx, float32(line.Max.Y), float32(line.Dx()), def, false)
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

func (w *Textarea) selectionGeometry(rd *rasm.Renderer, selected bool) {
	t := &w.textareaData

	t.ime.CaretValid = false
	t.ime.SetAnchor(image.Rectangle{})

	if selected {
		lh := taLineH(w)
		y := w.Y + taIns(w, 0) + (taLineOf(t, t.anchor)-t.scroll)*lh
		x := float32(w.X+taIns(w, 3)) + taCaretX(rd, t, t.anchor)
		t.ime.SetAnchor(rasm.Pixels(scalar.IRound(x), y, 1, lh))
	}
}

func taStep(t *textareaData, pos int, next, word bool) int {
	dir := textnav.CursorDirPrev
	if next {
		dir = textnav.CursorDirNext
	}

	jump := textnav.CursorJumpNone
	if word {
		jump = textnav.CursorJumpDelim
	}

	return textnav.StrCursorStepUTF8(t.text, pos, dir, jump, true)
}

func taNavigate(rd *rasm.Renderer, n *Textarea, e *input.Event) (handled, keepX bool) {
	t := &n.textareaData
	ks := e.Keysym
	ctrl, shift := e.Ctrl(), e.Shift()

	switch {
	case input.KeysymIs(ks, "Left"), input.KeysymIs(ks, "Right"):
		right := input.KeysymIs(ks, "Right")
		if a, b, sel := n.selection(); sel && !shift {
			if right {
				a = b
			}

			taMove(t, a, false)
		} else {
			taMove(t, taStep(t, t.caret, right, ctrl), shift)
		}
	case input.KeysymIs(ks, "Home"):
		start := 0
		if !ctrl {
			start = t.lines[taLineOf(t, t.caret)]
		}

		taMove(t, start, shift)
	case input.KeysymIs(ks, "End"):
		end := t.len
		if !ctrl {
			line := taLineOf(t, t.caret)

			end = taLineEnd(t, line)
			// Keep the caret before a soft wrap.
			if line+1 < t.nlines && t.soft[line+1] && end > t.lines[line] {
				end--
			}
		}

		taMove(t, end, shift)
	default:
		var delta int

		switch {
		case input.KeysymIs(ks, "Up"):
			delta = -1
		case input.KeysymIs(ks, "Down"):
			delta = 1
		case input.KeysymIs(ks, "Prior"):
			delta = -visibleLines(n)
		case input.KeysymIs(ks, "Next"):
			delta = visibleLines(n)
		default:
			return false, false
		}

		target := scalar.ClampI(taLineOf(t, t.caret)+delta, 0, t.nlines-1)
		taMove(t, taColAt(rd, t, target, t.wantX), shift)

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
	if (forward && t.caret >= t.len) || (!forward && t.caret <= 0) {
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

func taReplaceSelection(rd *rasm.Renderer, n *Textarea, text string) {
	t := &n.textareaData
	rasm.RecordUndo(n, rasm.UndoText)
	taDeleteSelection(rd, n)
	taInsertRaw(t, t.caret, text)

	t.caret += len(text)
}

func taAfterKey(rd *rasm.Renderer, n *Textarea, keepX, edited bool) {
	t := &n.textareaData
	if !keepX {
		taReindex(rd, n)

		t.wantX = taCaretX(rd, t, t.caret)
	}

	if edited {
		taChanged(rd, n)
	}

	n.see(t.caret)
}

func (w *Textarea) actionKey(ctx *rasm.Context, e *input.Event) bool {
	mods := e.Mods & (input.Shift | input.Ctrl | input.Alt)
	if w.onSubmit != nil && mods == w.submitMods &&
		(input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter")) {
		if !ctx.ImeComposing() {
			w.onSubmit(w.TextValue())
		}

		return true
	}

	return false
}

func (w *Textarea) paste(ctx *rasm.Context) {
	var text string

	if w.onPasteImage != nil && ctx.Clipboard.HasImageReader() {
		if img, ok := ctx.Clipboard.Image(); ok {
			w.onPasteImage(img)

			return
		}

		var ok bool

		text, ok = ctx.Host.ClipGet()

		if !ok {
			return
		}
	} else {
		text = ctx.Clipboard.Get()
	}

	rd := rasm.RendererOf(w)
	taReplaceSelection(rd, w, text)
	taAfterKey(rd, w, false, true)
}

// Use a line pitch of 1.2 em for Inter.
func taLineH(n *Textarea) int {
	return max(1, scalar.IRound(1.2*rasm.RendererOf(n).FontSize()))
}

func taPadX(n *Textarea) int {
	return rasm.RendererOf(n).Pad()
}

// Center the first line in one widget unit.
func taPadY(n *Textarea) int {
	return max(0, rasm.RendererOf(n).Unit()-taLineH(n))
}

// taIns returns the text inset for the top, right, bottom or left side, numbered from zero.
func taIns(n *Textarea, side int) int {
	t := &n.textareaData

	var base int

	switch side {
	case 1, 3:
		base = taPadX(n)
	case 0:
		base = (taPadY(n) + 1) / 2
	default:
		base = taPadY(n) / 2
	}

	if t.grow {
		base += scalar.IRound(hpx(rasm.RendererOf(n), t.pad[side]))
	}

	return base
}

// hpx converts CSS pixels to device pixels.
func hpx(rd *rasm.Renderer, css float32) float32 {
	return css * rd.Scale()
}

func taWrapEnd(rd *rasm.Renderer, t *textareaData, start, b, wrapPx int) int {
	if wrapPx <= 0 || b <= start || !(rd.TextWidth(t.text[start:b], false) > float32(wrapPx)) {
		return b
	}

	i := start
	afterSpace := -1

	for i < b {
		nx := textnav.StrCursorStepUTF8(t.text, i, textnav.CursorDirNext, textnav.CursorJumpNone, true)
		if i > start && rd.TextWidth(t.text[start:min(nx, t.len)], false) > float32(wrapPx) {
			break
		}

		if i < t.len && t.text[i] == ' ' {
			afterSpace = nx
		}

		i = nx
	}

	if i < b && afterSpace > start {
		return afterSpace
	}

	return i
}

// taSplit counts visual lines and optionally records their starts and soft wraps.
func taSplit(rd *rasm.Renderer, t *textareaData, wrapPx int, store bool) int {
	var (
		lines []int
		soft  []bool
	)

	count := 0

	a := 0
	for {
		b := a
		for b < t.len && t.text[b] != '\n' {
			b++
		}

		start := a

		for {
			end := taWrapEnd(rd, t, start, b, wrapPx)
			if store {
				lines = append(lines, start)
				soft = append(soft, start != a)
			}

			count++

			if end >= b {
				break
			}

			start = end
		}

		if b >= t.len {
			break
		}

		a = b + 1
	}

	if store {
		t.lines = lines
		t.soft = soft
	}

	return count
}

func taWraps(n *Textarea) bool {
	return n.grow || (n.HTML && !n.nowrap)
}

// taWrapPx returns the available text width or zero when wrapping is disabled.
func taWrapPx(n *Textarea, w int) int {
	if taWraps(n) && w > 0 {
		return max(1, w-taIns(n, 1)-taIns(n, 3))
	}

	return 0
}

func taBarW(n *Textarea) int {
	return max(2, scalar.IRound(hpx(rasm.RendererOf(n), 5)))
}

func taBarPad(n *Textarea) int {
	return max(1, scalar.IRound(hpx(rasm.RendererOf(n), 2)))
}

func taReindex(rd *rasm.Renderer, n *Textarea) {
	t := &n.textareaData
	wrap := taWrapPx(n, n.W)

	t.wrappedPx = wrap
	t.wrappedH = n.H
	t.wrappedMode = rd.TextMode()
	t.nlines = taSplit(rd, t, wrap, true)

	if wrap > 0 && n.H > 0 && t.nlines > visibleLines(n) {
		// the scroller takes its width from the text
		t.nlines = taSplit(rd, t, max(1, wrap-taBarW(n)-taBarPad(n)), true)
	}
}

// taSync wraps the buffer for the current width.
func taSync(rd *rasm.Renderer, n *Textarea) *textareaData {
	t := &n.textareaData
	wrap := taWrapPx(n, n.W)

	if wrap != t.wrappedPx || (wrap > 0 && (t.wrappedH != n.H || t.wrappedMode != rd.TextMode())) {
		taReindex(rd, n)
	}

	return t
}

func taLineEnd(t *textareaData, line int) int {
	if line+1 < t.nlines {
		if t.soft[line+1] {
			return t.lines[line+1]
		}

		return t.lines[line+1] - 1
	}

	return t.len
}

// taLineHardEnd reports whether a newline rather than wrapping ends the line.
func taLineHardEnd(t *textareaData, line int) bool {
	return line+1 < t.nlines && !t.soft[line+1]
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

	return lo
}

func visibleLines(n *Textarea) int {
	return max(1, (n.H-taIns(n, 0)-taIns(n, 2))/taLineH(n))
}

// taColAt returns the byte offset closest to a pixel on the line.
func taColAt(rd *rasm.Renderer, t *textareaData, line int, px float32) int {
	a := t.lines[line]
	b := taLineEnd(t, line)
	prev := float32(0)

	i := a
	for i < b {
		nx := textnav.StrCursorStepUTF8(t.text, i, textnav.CursorDirNext, textnav.CursorJumpNone, true)
		w := rd.TextWidth(t.text[a:min(nx, t.len)], false)

		if px < (prev+w)*0.5 {
			return i
		}

		prev = w
		i = nx
	}

	return b
}

func taOffsetAt(rd *rasm.Renderer, n *Textarea, x, y int) int {
	t := taSync(rd, n)
	line := scalar.ClampI((y-n.Y-taIns(n, 0))/taLineH(n)+t.scroll, 0, t.nlines-1)

	return taColAt(rd, t, line, float32(x-n.X-taIns(n, 3)))
}

// IndexAt maps window coordinates to a byte offset.
func IndexAt(n *Textarea, x, y int) int {
	return taOffsetAt(rasm.RendererOf(n), n, x, y)
}

func taCaretX(rd *rasm.Renderer, t *textareaData, off int) float32 {
	line := taLineOf(t, off)

	return rd.TextWidth(t.text[t.lines[line]:scalar.ClampI(off, t.lines[line], t.len)], false)
}

func taBarShown(n *Textarea) bool {
	return taWraps(n) && n.nlines > visibleLines(n)
}

func taBarRects(n *Textarea) (track, thumb image.Rectangle) {
	pad, bw := taBarPad(n), taBarW(n)
	top := n.Y + pad
	h := max(1, n.H-2*pad)
	vis := visibleLines(n)

	track = rasm.Pixels(n.X+n.W-pad-bw, top, bw, h)

	f := float32(h) / float32(max(1, n.nlines))
	th := scalar.ClampI(int(scalar.Ceil(f*float32(vis))), min(h, scalar.IRound(hpx(rasm.RendererOf(n), 10))), h)
	ty := scalar.ClampI(top+int(scalar.Ceil(f*float32(n.scroll))), top, top+h-th)

	thumb = rasm.Pixels(track.Min.X, ty, bw, th)

	return track, thumb
}

// taBarTo moves the thumb to follow the pointer at y.
func taBarTo(n *Textarea, y int) {
	pad := taBarPad(n)
	h := max(1, n.H-2*pad)
	rng := max(0, n.nlines-visibleLines(n))
	k := scalar.ClampF(float32(y-n.Y-pad)/float32(h), 0, 1)

	n.scroll = scalar.ClampI(int(k*float32(rng)+0.5), 0, rng)
	n.Invalidate()
}
