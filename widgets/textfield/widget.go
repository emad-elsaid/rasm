// SPDX-License-Identifier: GPL-3.0-or-later

// Package textfield provides single-line editing with masking and live updates.
package textfield

import (
	"image"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/textinput"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/selectionhandles"
	static "github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// TextField edits a single line with optional masking and live updates.
type TextField struct {
	rasm.Base
	tooltip.Support
	textinput.Field
	textinput.Editing
	Icon        icons.Icon
	Placeholder string
	Mask        rune
	Live        bool
}

// New creates a single-line text field.
func New(label, value string, o Opt) *TextField {
	w := &TextField{}
	rasm.InitBase(w, &w.Field)
	w.SetTooltip(o.Tooltip)
	w.Configure(label, value, o.Opt, o.OnChange)

	if o.Placeholder != "" {
		w.SetPlaceholder(o.Placeholder)
	}

	if !o.Icon.IsZero() {
		w.SetIcon(o.Icon)
	}

	if o.Live {
		w.SetLive(true)
	}

	return w
}

// Activate opens the editor with the whole value selected.
func (w *TextField) Activate() {
	w.BeginEdit(w, w.Text, true)
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *TextField) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// Press starts editing if needed and places or extends the selection.
func (w *TextField) Press(e *input.Event) int {
	if w.Edit == nil {
		w.BeginEdit(w, w.Text, false)

		if w.Edit == nil {
			return 0
		}
	}

	rd := rasm.RendererOf(w)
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
	w.Edit.SelectWord(w.Edit.IndexAt(rd, w.textX(rd, e)))
	w.Invalidate()

	return 1
}

// Drag extends the selection during an active edit.
func (w *TextField) Drag(e *input.Event) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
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
	ctx := w.Ctx()
	res := w.HandleKey(ctx, e)

	if w.Live && res == text.Changed && before != te.Text {
		w.FromText(te.Text)
	}

	if res == text.Next || res == text.Prev {
		if ctx != nil {
			ctx.Focus = nil

			w.FinishEdit(true)

			w.ClearEdit()

			dir := -1

			if res == text.Next {
				dir = 1
			}

			rasm.EditNext(w, dir)
		}

		w.Invalidate()

		return 1
	}

	if res == text.Confirm && w.EventsEnabled() {
		rasm.Emit(w, rasm.EvSubmit, nil, 0, 0)
	}

	if res == text.Confirm || res == text.Cancel {
		// end the edit and release focus
		if ctx != nil {
			ctx.Focus = nil

			if res == text.Confirm {
				w.FinishEdit(true)
			}

			// cancel: live fields already applied the text
			w.ClearEdit()
		}
	}

	w.Invalidate()

	return 1
}

// CursorAt returns the text insertion cursor.
func (w *TextField) CursorAt(x, y int) int {
	return input.CursorText
}

// Measure reserves seven widget units by one.
func (w *TextField) Measure(rd *rasm.Renderer) (float32, float32) {
	return 7 * rd.LayoutUnit(), rd.LayoutUnit()
}

// nodeMaskString returns an empty string when masking is disabled.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}

	return string(m)
}

// Draw paints the field and its optionally masked text.
func (w *TextField) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	inset := w.inset(rd)
	editing := w.Edit != nil
	st := rasm.StateOf(w)

	if editing {
		st = rasm.STSelect | rasm.STTextInput
	}

	colors := rd.WidgetState(&rd.Theme.Textfield, st)
	DrawBackground(rd, &colors, r, st, w.Corners)

	if !w.Icon.IsZero() {
		ic := colors.Text

		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(w.Icon, float32(r.Min.X)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ic, 1.0, 0)
	}

	tr := r

	tr.Min.X += inset

	if editing {
		w.HideValue()
		DrawEdit(w.Edit, rd, &tr, colors.Text)

		return
	}

	shown := w.Text
	tc := colors.Text

	if shown == "" {
		shown = w.Placeholder
		tc[3] = uint8(float32(tc[3]) * 0.65)
	}

	if w.Mask != 0 && w.Text != "" {
		shown = text.Mask(w.Text, len(w.Text), nodeMaskString(w.Mask))
	}

	w.PresentValue(rd, tr, shown, tc, rasm.AlignLeft)
}

// TouchOverlay supplies touch controls while selecting unmasked text.
func (w *TextField) TouchOverlay() rasm.Widget {
	if !w.SelectingText() || w.Ime() == nil {
		return nil
	}

	return selectionhandles.New(w)
}

// WidgetInfo identifies a single-line input with drag selection.
func (*TextField) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "textfield",
		A11yRole: rasm.RoleTextInput,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTextInput,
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

func (w *TextField) inset(rd *rasm.Renderer) int {
	if w.Icon.IsZero() {
		return 0
	}

	return rd.IconSize() + int(0.3*float32(rd.Unit()))
}

func (w *TextField) textX(rd *rasm.Renderer, e *input.Event) float32 {
	return float32(e.Lx - rd.Pad() - w.inset(rd))
}

// DrawEdit draws the field's visible text, selection, IME composition and caret.
func DrawEdit(te *text.Editor, rd *rasm.Renderer, rect *image.Rectangle, color [4]uint8) {
	p := rd.Pad()
	inner := max(1, float32(rect.Dx()-2*p))
	mask := te.MaskString()
	ime := &te.Ime
	textPx := te.MaskedWidth(rd, te.Caret, mask)
	caretPx := textPx
	content := te.Text[:scalar.ClampI(te.Len, 0, len(te.Text))]
	caret := scalar.ClampI(te.Caret, 0, len(content))

	if mask != "" {
		caret = len(text.Mask(content, caret, mask))
		content = text.Mask(content, len(content), mask)
	}

	if ime.Text != "" {
		var cursor int

		content, cursor = ime.Compose(content, caret)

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
	h := float32(rect.Dy())
	rd.ClipPush(rect.Min.X+1, rect.Min.Y, rect.Dx()-2, rect.Dy())
	ime.SetAnchor(image.Rectangle{})

	drawSelection(te, rd, rect, tx, textPx, mask)

	rasm.DrawTextAt(rd, tx, rd.TextBaseline(*rect), content, color, false)

	if ime.Text != "" {
		static.Underline(ime, rd, content, caret, tx, float32(rect.Max.Y), color)
	}

	m := 0.2 * h
	rd.Fill(scalar.FloorF(tx+caretPx), float32(rect.Min.Y)+m, max(1, scalar.FloorF(0.1*float32(rd.Unit())+0.5)),
		h-2*m, rd.Theme.Cursor)
	rd.ClipPop()
	ime.SetCandidate(int(scalar.FloorF(tx+caretPx))+5, rect.Max.Y+1)
	ime.SetCaret(int(scalar.FloorF(tx+caretPx)), rect.Min.Y,
		int(scalar.FloorF(0.1*float32(rd.Unit())+0.5)), rect.Dy())
}

func drawSelection(te *text.Editor, rd *rasm.Renderer, rect *image.Rectangle, tx, textPx float32, mask string) {
	a, b, ok := te.Selection()
	if !ok {
		return
	}

	ax := te.MaskedWidth(rd, te.Anchor, mask)
	te.Ime.SetAnchor(rasm.Pixels(scalar.IRound(tx+ax), rect.Min.Y, 1, rect.Dy()))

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

	rd.Fill(tx+min(ax, textPx), float32(rect.Min.Y)+m, max(ax, textPx)-min(ax, textPx), h-2*m, rd.Theme.Selection)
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
