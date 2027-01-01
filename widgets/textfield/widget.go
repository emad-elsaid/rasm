// SPDX-License-Identifier: GPL-3.0-or-later

// Package textfield provides single-line editing with masking and live updates.
package textfield

import (
	"image"
	"image/color"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	static "github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// TextField edits a single line with optional masking and live updates.
type TextField struct {
	rasm.Base
	tooltip.Support
	rasm.ChangeHook

	OnChange    func(string)
	caption     static.Text
	Label, Text string
	Edit        *text.Editor
	Icon        icons.Icon
	Placeholder string
	Mask        rune
	Live        bool
	NoUndo      bool // Leave committed changes to the owning control's history.
	changing    bool
	dispatched  string
}

// Init binds the editor at its final address.
func (w *TextField) Init() {
	w.InitFor(w)
}

// ChildCount reports the number of inline controls.
func (*TextField) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *TextField) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// InitFor binds the outer editor before initializing its editing state.
func (w *TextField) InitFor(owner rasm.Widget) {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(owner)
	w.caption.Meta.SetDecorative()
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Text)
		}
	}})
}

// LabelValue returns the control's label.
func (w *TextField) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *TextField) SetLabel(s string) {
	w.Label = s
	w.Relayout()
	w.Invalidate()
}

// TextValue returns the stored text.
func (w *TextField) TextValue() string {
	return w.Text
}

// SetTextValue replaces the stored text and active buffer without notifying listeners.
func (w *TextField) SetTextValue(s string) {
	w.Stale()

	w.Text = s
	if w.Edit != nil {
		w.Edit.Reset(s)
	}

	w.Invalidate()
}

// SetValueString synchronizes the active buffer and notifies listeners on change.
func (w *TextField) SetValueString(s string) {
	if w.Text == s || !w.prepareChange(rasm.UndoTextReplace) {
		return
	}

	w.Text = s
	if w.Edit != nil {
		w.Edit.Reset(s)
	}

	w.Stale()
	rasm.Changed(w)
}

// WithChangeDispatch remembers the notified text through BeforeChange and event delivery.
func (w *TextField) WithChangeDispatch(send func(*rasm.Base)) {
	previous, active := w.dispatched, w.changing

	w.dispatched, w.changing = w.Text, true

	defer func() { w.dispatched, w.changing = previous, active }()

	send(&w.Base)
}

// Changing reports whether the current text is being dispatched.
func (w *TextField) Changing() bool {
	return w.changing && w.dispatched == w.Text
}

// ToText returns the unmasked value.
func (w *TextField) ToText() (string, bool) {
	return w.Text, true
}

// FromText commits text without replacing the editor's undo history.
func (w *TextField) FromText(s string) bool {
	return w.commit(s, rasm.UndoTextReplace)
}

// Reset clears the committed value.
func (w *TextField) Reset() {
	w.FromText("")
}

// Activate opens the editor with the whole value selected.
func (w *TextField) Activate() {
	if edit := BeginEdit(w, w.Text, true); edit != nil {
		w.caption.String = ""
		w.Edit = edit
	}
}

// BeginEdit opens an editor for a single-line field or a row rename.
func BeginEdit(w rasm.Widget, value string, selectAll bool) *text.Editor {
	n := rasm.BaseOf(w)
	if ctx := n.Ctx(); ctx != nil {
		if !ctx.TakeFocus(n) {
			return nil
		}

		ctx.Cursor = -1
	}

	edit := text.NewEditor(value, selectAll)
	if style, ok := n.Widget().(interface{ InputStyle() (string, rune) }); ok {
		_, edit.Mask = style.InputStyle()
	}

	n.Invalidate()

	return edit
}

// ActiveEdit returns the current editor.
func (w *TextField) ActiveEdit() *text.Editor {
	return w.Edit
}

// ClearEdit drops the active edit.
func (w *TextField) ClearEdit() {
	w.Edit = nil
}

// SelectingText reports whether an edit is active.
func (w *TextField) SelectingText() bool {
	return w.Edit != nil
}

// ReverseSelection swaps the moving and fixed endpoints.
func (w *TextField) ReverseSelection() {
	if e := w.Edit; e != nil && e.Anchor >= 0 {
		e.Anchor, e.Caret = e.Caret, e.Anchor
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (w *TextField) CollapseSelection() {
	if w.Edit != nil {
		w.Edit.Anchor = -1
	}
}

// Ime exposes composition during an unmasked edit.
func (w *TextField) Ime() *text.Composition {
	if w.Edit == nil || w.Edit.Mask != 0 {
		return nil
	}

	return &w.Edit.Ime
}

// HasSelection reports whether the active buffer has a selection.
func (w *TextField) HasSelection() bool {
	if w.Edit == nil {
		return false
	}

	_, _, ok := w.Edit.Selection()

	return ok
}

// EditDepth returns the active edit's undo and redo counts.
func (w *TextField) EditDepth() (undo, redo int) {
	if w.Edit == nil {
		return 0, 0
	}

	return w.Edit.Undo.Depth()
}

// DeleteSelection removes the selected text before composition.
func (w *TextField) DeleteSelection() bool {
	return w.Edit != nil && w.Edit.DeleteSelection()
}

// DeleteSurrounding routes a host deletion through the focused field's key handler.
func DeleteSurrounding(n *rasm.Base, edit *text.Editor, before, after int) bool {
	ctx := n.Ctx()
	if edit == nil || ctx == nil || ctx.Focus != n {
		return false
	}

	start, end := text.SurroundingRange(edit.Text, edit.Caret, before, after)
	if start == end {
		return false
	}

	edit.Anchor, edit.Caret = start, end

	return ctx.Key("", "Delete", 0) != 0
}

// DeleteSurrounding removes text around the caret.
func (w *TextField) DeleteSurrounding(before, after int) bool {
	return DeleteSurrounding(&w.Base, w.Edit, before, after)
}

// EditKey handles completion and navigation in a single-line edit.
func EditKey(n *rasm.Base, edit *text.Editor, e *input.Event) int {
	if edit == nil {
		return 0
	}

	finishKey(n, handleKey(n.Ctx(), edit, e))

	return 1
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *TextField) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// Press starts editing if needed and places or extends the selection.
func (w *TextField) Press(e *input.Event) int {
	active := w.Edit != nil
	if !active {
		edit := BeginEdit(w, w.Text, false)
		if edit == nil {
			return 0
		}

		w.caption.String = ""
		w.Edit = edit
	}

	rd := rasm.RendererOf(w)
	if active {
		w.PlaceIME(rd)
	}

	w.Edit.PlaceCaret(rd, w.textX(rd, e), e.Shift())
	w.Invalidate()

	return 1
}

// Dbl selects a word while editing or starts an edit otherwise.
func (w *TextField) Dbl(e *input.Event) int {
	if w.Edit == nil {
		return w.Press(e)
	}

	rd := rasm.RendererOf(w)
	w.PlaceIME(rd)
	w.Edit.SelectWord(w.Edit.IndexAt(rd, w.textX(rd, e)))
	w.Invalidate()

	return 1
}

// Drag extends the selection during an active edit.
func (w *TextField) Drag(e *input.Event) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
		w.PlaceIME(rd)
		w.Edit.PlaceCaret(rd, w.textX(rd, e), true)
		w.Invalidate()
	}

	return 1
}

// Key handles editing shortcuts and text input.
func (w *TextField) Key(e *input.Event) int {
	if w.Edit == nil {
		if rasm.ValueKey(w, e) {
			return 1
		}

		return 0
	}

	te := w.Edit
	before := te.Text
	res := handleKey(w.Ctx(), te, e)

	if w.Edit != te {
		return 1
	}

	if w.Live && res == text.Changed && before != te.Text {
		kind := rasm.UndoText
		if e.Ctrl() && input.KeysymIs(e.Keysym, "v") || input.KeysymIs(e.Keysym, "Paste") {
			kind = rasm.UndoTextReplace
		}

		if !w.commit(te.Text, kind) {
			return 1
		}
	}

	if res == text.Confirm && w.EventsEnabled() {
		rasm.Emit(w, rasm.EvSubmit, nil, 0, 0)
	}

	if w.Edit == te {
		finishKey(&w.Base, res)
	}

	return 1
}

// CursorAt returns the text insertion cursor.
func (w *TextField) CursorAt(x, y int) int {
	return input.CursorText
}

// Layout reserves seven widget units by one.
func (w *TextField) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	width, height = 7*rd.LayoutUnit(), max(rd.LayoutUnit(), rd.LineHeight())

	cw, ch := c.Clamp(width, height)
	left := float32(w.inset(rd))

	rasm.Layout(&w.caption, rd, rasm.Tight(max(0, cw-left), ch))
	rd.Position(&w.caption, left, 0)

	return width, height
}

// Placed updates edit geometry and reserves damage for the leading icon.
func (w *TextField) Placed(rd *rasm.Renderer) {
	w.Meta.Overhang = 0
	if !w.Icon.IsZero() {
		w.Meta.Overhang = picture.IconOverhang(rd, w.W, w.H)
	}

	w.PlaceIME(rd)
}

// PlaceIME updates the active editor's scroll and window-relative IME geometry.
func (w *TextField) PlaceIME(rd *rasm.Renderer) {
	if w.Edit == nil {
		return
	}

	rect := rasm.NodeRect(w)

	rect.Min.X += w.inset(rd)
	PlaceEdit(w.Edit, rd, &rect)
}

// PlaceEdit scrolls the caret into view and records the editor's endpoints in window pixels.
func PlaceEdit(te *text.Editor, rd *rasm.Renderer, rect *image.Rectangle) {
	p := rd.Pad()
	inner := max(1, float32(rect.Dx()-2*p))
	mask := te.MaskString()
	ime := &te.Ime
	caretPx := te.MaskedWidth(rd, te.Caret, mask)

	if ime.Text != "" {
		content, _, cursor := editContent(te, mask)
		if line := rd.TextLayout(content, false); line != nil {
			caretPx = line.Caret(cursor)
		}
	}

	if caretPx-te.Scroll > inner {
		te.Scroll = caretPx - inner
	} else if caretPx-te.Scroll < 0 {
		te.Scroll = caretPx
	}

	tx := float32(rect.Min.X+p) - te.Scroll

	ime.SetAnchor(image.Rectangle{})

	if _, _, selected := te.Selection(); selected {
		ax := te.MaskedWidth(rd, te.Anchor, mask)
		ime.SetAnchor(rasm.Pixels(scalar.IRound(tx+ax), rect.Min.Y, 1, rect.Dy()))
	}

	x := int(scalar.FloorF(tx + caretPx))

	te.CaretOffset = x - rect.Min.X
	ime.SetCandidate(x+5, rect.Max.Y+1)
	ime.SetCaret(x, rect.Min.Y, scalar.IRound(0.1*float32(rd.Unit())), rect.Dy())
}

// DrawEdit paints the text, selection, composition and caret positioned by PlaceEdit.
func DrawEdit(te *text.Editor, rd *rasm.Renderer, rect *image.Rectangle, ink color.NRGBA) {
	mask := te.MaskString()
	content, caret, _ := editContent(te, mask)
	tx := float32(rect.Min.X+rd.Pad()) - te.Scroll
	h := float32(rect.Dy())
	rd.ClipPush(rect.Min.X+1, rect.Min.Y, rect.Dx()-2, rect.Dy())

	drawSelection(te, rd, rect, tx, mask)
	rasm.DrawTextAt(rd, tx, rd.TextBaseline(*rect), content, ink, false)

	if te.Ime.Text != "" {
		static.Underline(&te.Ime, rd, content, caret, tx, float32(rect.Max.Y), ink)
	}

	m := 0.2 * h
	rd.Fill(float32(rect.Min.X+te.CaretOffset), float32(rect.Min.Y)+m, float32(te.Ime.CaretW), h-2*m, rd.Theme.Cursor)
	rd.ClipPop()
}

// DrawBackground paints the shared editor surface.
func DrawBackground(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, state, corners int) {
	if state&rasm.STSelect != 0 {
		w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
	}

	p := rd.Shape(rect, corners, rd.WidgetRadius(w), w)
	if state&rasm.STAlignDown != 0 {
		p.Emboss = [4]float32{}
	}

	rd.R.WidgetBase(&p)
}

func editContent(te *text.Editor, mask string) (content string, caret, cursor int) {
	content = te.Text
	caret = scalar.Clamp(te.Caret, 0, len(content))

	if mask != "" {
		caret = len(text.Mask(content, caret, mask))
		content = text.Mask(content, len(content), mask)
	}

	if te.Ime.Text != "" {
		content, cursor = te.Ime.Compose(content, caret)
	}

	return content, caret, cursor
}

// nodeMaskString returns an empty string when masking is disabled.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}

	return string(m)
}

// DrawTree paints the field and its optionally masked text.
func (w *TextField) DrawTree(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	editing := w.Edit != nil
	st := rasm.StateOf(w)

	if editing {
		st = rasm.STSelect | rasm.STTextInput
	}

	style := rd.WidgetState(&rd.Theme.Textfield, st)
	DrawBackground(rd, &style, r, st, w.Corners)

	if !w.Icon.IsZero() {
		ic := style.Text

		colors.ScaleAlpha(0.7, &ic)
		rd.Icon(w.Icon, float32(r.Min.X)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ic, 1.0, 0)
	}

	if editing {
		r.Min.X += w.inset(rd)

		DrawEdit(w.Edit, rd, &r, style.Text)

		return
	}

	shown := w.Text
	tc := style.Text

	if shown == "" {
		shown = w.Placeholder

		colors.ScaleAlpha(0.65, &tc)
	}

	if w.Mask != 0 && w.Text != "" {
		shown = text.Mask(w.Text, len(w.Text), nodeMaskString(w.Mask))
	}

	if w.Label != "" {
		shown = w.Label + ": " + shown
	}

	w.caption.Paint(rd, rasm.NodeRect(&w.caption), shown, tc, w.caption.Align, rd.Pad())
}

// TouchOverlay supplies touch controls while selecting unmasked text.
func (w *TextField) TouchOverlay() rasm.Widget {
	if !w.SelectingText() || w.Ime() == nil {
		return nil
	}

	return rasm.Init(&selectionhandles.SelectionHandles{Owner: w})
}

// Metadata identifies a single-line input with drag selection.
func (*TextField) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "textfield",
		A11yRole: a11y.RoleTextInput,
		Flags:    rasm.FlagInteractive | rasm.FlagTouchPress | rasm.FlagBoundedTree | rasm.FlagTextInput | rasm.FlagTabStop,
		Cursor:   input.CursorText,
	}
}

// SetIcon selects the leading icon.
func (w *TextField) SetIcon(icon icons.Icon) {
	w.Icon = icon

	w.Relayout()
	w.Invalidate()
}

// InputStyle returns the placeholder and password mask.
func (w *TextField) InputStyle() (placeholder string, mask rune) {
	return w.Placeholder, w.Mask
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (w *TextField) SetPlaceholder(s string) {
	w.Stale()

	w.Placeholder = s
	w.Invalidate()
}

// SetMask displays the first rune of s in place of each character; an empty string restores plain text.
func (w *TextField) SetMask(s string) {
	w.Stale()

	w.Mask = 0
	if s != "" {
		w.Mask, _ = utf8.DecodeRuneInString(s)
	}

	if w.Edit != nil {
		w.Edit.Mask = w.Mask
	}

	if ctx := w.Ctx(); w.Mask != 0 && ctx != nil && ctx.Focus == &w.Base {
		ctx.HideTouchOverlay()
	}

	w.Invalidate()
}

// SetLive controls whether text edits emit changes before confirmation.
func (w *TextField) SetLive(on bool) {
	w.UpdateStyle(&w.Live, on, false)
}

func (w *TextField) commit(s string, kind int) bool {
	if w.Text != s {
		if !w.prepareChange(kind) {
			return false
		}

		w.Text = s
		rasm.Changed(w)
	}

	return true
}

func (w *TextField) prepareChange(kind int) bool {
	if w.NoUndo {
		return true
	}

	ctx := w.Ctx()
	rasm.RecordUndo(w, kind)

	return w.Ctx() == ctx
}

func handleKey(ctx *rasm.Context, edit *text.Editor, e *input.Event) int {
	if ctx == nil {
		return edit.Key(nil, nil, e.Text, e.Keysym, e.Mods)
	}

	var metrics text.Metrics

	if ctx.RD != nil {
		metrics = ctx.RD
	}

	return edit.Key(&ctx.Clipboard, metrics, e.Text, e.Keysym, e.Mods)
}

func finishKey(n *rasm.Base, result int) {
	n.Invalidate()

	ctx := n.Ctx()
	if ctx == nil || ctx.Focus != n {
		return
	}

	switch result {
	case text.Confirm, text.Cancel:
		ctx.EndEdit(result == text.Confirm)
	case text.Next, text.Prev:
		ctx.EndEdit(true)

		if ctx.Focus != nil || n.Ctx() != ctx {
			return
		}

		dir := 1
		if result == text.Prev {
			dir = -1
		}

		rasm.EditNext(n, dir)
	}
}

func (w *TextField) inset(rd *rasm.Renderer) int {
	if w.Icon.IsZero() {
		return 0
	}

	return rd.IconSize() + int(0.3*float32(rd.Unit()))
}

func (w *TextField) textX(rd *rasm.Renderer, e *input.Event) float32 {
	return float32(e.Lx - rd.Pad() - w.inset(rd))
}

func drawSelection(te *text.Editor, rd *rasm.Renderer, rect *image.Rectangle, tx float32, mask string) {
	a, b, ok := te.Selection()
	if !ok {
		return
	}

	h := float32(rect.Dy())
	m := 0.15 * h

	if mask == "" {
		if line := rd.TextLayout(te.Text, false); line != nil {
			for x, y := range line.Selection(a, b) {
				rd.Fill(tx+x, float32(rect.Min.Y)+m, y-x, h-2*m, rd.Theme.Selection)
			}

			return
		}
	}

	ax, textPx := te.MaskedWidth(rd, te.Anchor, mask), te.MaskedWidth(rd, te.Caret, mask)
	rd.Fill(tx+min(ax, textPx), float32(rect.Min.Y)+m, max(ax, textPx)-min(ax, textPx), h-2*m, rd.Theme.Selection)
}
