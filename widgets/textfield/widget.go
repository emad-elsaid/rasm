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
	Line
}

// Line implements single-line editing and painting for text and search fields.
type Line struct {
	Icon icons.Icon
	FieldStyle
	Field
	Editing
}

// New creates a single-line text field.
func New(label, value string, o Opt) *TextField {
	w := &TextField{}
	rasm.InitBase(w, &w.Input, &w.FieldStyle)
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
func (w *Line) Activate() {
	owner := w.Input.OwnerBase()
	w.BeginEdit(owner, w.Text, true)
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *Line) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// Press starts editing if needed and places or extends the selection.
func (w *Line) Press(e *input.Event) int {
	owner := w.Input.OwnerBase()
	if w.Edit == nil {
		w.BeginEdit(owner, w.Text, false)
	}

	rd := rasm.RendererOf(owner)
	w.Edit.PlaceCaret(rd, w.textX(rd, e), e.Shift())
	owner.Invalidate()

	return 1
}

// Dbl selects a word while editing or starts an edit otherwise.
func (w *Line) Dbl(e *input.Event) int {
	owner := w.Input.OwnerBase()
	if w.Edit == nil {
		return w.Press(e)
	}

	rd := rasm.RendererOf(owner)
	w.Edit.SelectWord(w.Edit.IndexAt(rd, w.textX(rd, e)))
	owner.Invalidate()

	return 1
}

// Drag extends the selection during an active edit.
func (w *Line) Drag(e *input.Event) int {
	owner := w.Input.OwnerBase()
	if w.Edit != nil {
		rd := rasm.RendererOf(owner)
		w.Edit.PlaceCaret(rd, w.textX(rd, e), true)
		owner.Invalidate()
	}

	return 1
}

// Key handles editing shortcuts and text input.
func (w *Line) Key(e *input.Event) int {
	owner := w.Input.OwnerBase()
	if w.Edit == nil {
		if rasm.ValueKey(owner, e) {
			return 1
		}

		return 0
	}

	te := w.Edit
	before := te.Text
	ctx := owner.Ctx()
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

			rasm.EditNext(owner, dir)
		}

		owner.Invalidate()

		return 1
	}

	if res == text.Confirm && owner.EventsEnabled() {
		rasm.Emit(owner, rasm.EvSubmit, nil, 0, 0)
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

	owner.Invalidate()

	return 1
}

// CursorAt returns the text insertion cursor.
func (w *Line) CursorAt(x, y int) int {
	return input.CursorText
}

// Measure reserves seven widget units by one.
func (w *Line) Measure(rd *rasm.Renderer) (float32, float32) {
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
func (w *Line) Draw(rd *rasm.Renderer) {
	owner := w.Input.OwnerBase()
	r := rasm.NodeRect(owner)
	inset := w.inset(rd)
	editing := w.Edit != nil
	st := rasm.StateOf(owner)

	if editing {
		st = rasm.STSelect | rasm.STTextInput
	}

	colors := rd.WidgetState(&rd.Theme.Textfield, st)
	DrawBackground(rd, &colors, r, st, owner.Corners)

	if !w.Icon.IsZero() {
		ic := colors.Text

		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(w.Icon, float32(r.Min.X)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ic, 1.0, 0)
	}

	tr := r

	tr.Min.X += inset

	if editing {
		w.caption.Clear()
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
func (w *Line) TouchOverlay() rasm.Widget {
	if !w.SelectingText() || w.Ime() == nil {
		return nil
	}

	return selectionhandles.New(rasm.As[selectionhandles.Editor](w.Input.OwnerBase()))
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

// LabelValue returns the control's label.
func (w *Field) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *Field) SetLabel(s string) {
	w.Label = s

	w.Input.OwnerBase().Relayout()
	w.Input.OwnerBase().Invalidate()
}

// SetIcon selects the leading icon.
func (w *Line) SetIcon(icon icons.Icon) {
	w.Icon = icon

	w.Input.OwnerBase().Relayout()
	w.Input.OwnerBase().Invalidate()
}

func (w *Line) inset(rd *rasm.Renderer) int {
	if w.Icon.IsZero() {
		return 0
	}

	return rd.IconSize() + int(0.3*float32(rd.Unit()))
}

func (w *Line) textX(rd *rasm.Renderer, e *input.Event) float32 {
	return float32(e.Lx - rd.Pad() - w.inset(rd))
}

// Field stores the label and editable value of a single-line field.
type Field struct {
	caption static.Text
	Label   string
	Input
}

// Arrange fits the caption to its field.
func (n *Field) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)
}

// PresentValue supplies the field's label and display value for the caption draw.
func (n *Field) PresentValue(rd *rasm.Renderer, box image.Rectangle, value string, ink [4]uint8, align int) {
	if n.Label != "" {
		value = n.Label + ": " + value
	}

	n.caption.Plain(box, value, ink, align, rd.Pad())
}

// ToText returns the stored value without masking.
func (w *Field) ToText() (string, bool) {
	return w.Text, true
}

// FromText records undo and notifies listeners when the value changes.
func (w *Field) FromText(s string) bool {
	owner := w.OwnerBase()
	if w.Text != s {
		rasm.RecordUndo(owner, rasm.UndoText)

		w.Text = s

		rasm.Changed(owner)
	}

	return true
}

// Reset clears the stored value through the normal edit path.
func (w *Field) Reset() {
	w.FromText("")
}

// Configure applies common options after the outer widget has been initialized.
func (n *Field) Configure(label, value string, o rasm.Opt, onChange func(string)) {
	owner := n.OwnerBase()
	if n.caption.Parent == nil {
		n.caption.InitCaption(owner)
	}

	o.Apply(owner.Widget)

	if label != "" {
		n.SetLabel(label)
	}

	n.SetTextValue(value)

	if onChange != nil {
		rasm.On(owner.Widget, rasm.Handlers{Change: func(rasm.Widget) { onChange(n.Text) }})
	}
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

// ActiveEdit returns the active single-line editor, if any.
func (v *Editing) ActiveEdit() *text.Editor {
	return v.Edit
}

// SelectingText reports whether a single-line edit is active.
func (v *Editing) SelectingText() bool {
	return v.Edit != nil
}

// ReverseSelection makes the fixed endpoint the moving caret.
func (v *Editing) ReverseSelection() {
	if te := v.Edit; te != nil && te.Anchor >= 0 {
		te.Anchor, te.Caret = te.Caret, te.Anchor
	}
}

// CollapseSelection drops the anchor without moving the caret.
func (v *Editing) CollapseSelection() {
	if v.Edit != nil {
		v.Edit.Anchor = -1
	}
}

// Editing holds the live single-line editor for a field or a row rename.
type Editing struct {
	Edit  *text.Editor
	owner *rasm.Base
}

// DeleteSurrounding sends deletions through the field's normal key handler.
func (v *Editing) DeleteSurrounding(before, after int) bool {
	if v.Edit == nil || v.owner == nil {
		return false
	}

	ctx := v.owner.Ctx()
	if ctx == nil || ctx.Focus != v.owner {
		return false
	}

	e := v.Edit

	start, end := text.SurroundingRange(e.Text, e.Caret, before, after)
	if start == end {
		return false
	}

	e.Anchor, e.Caret = start, end

	return ctx.Key("", "Delete", 0) != 0
}

// HandleKey supplies the focused field's clipboard and layout to its editor.
func (v *Editing) HandleKey(ctx *rasm.Context, e *input.Event) int {
	if ctx == nil {
		return v.Edit.Key(nil, nil, e.Text, e.Keysym, e.Mods)
	}

	var metrics text.Metrics

	if ctx.RD != nil {
		metrics = ctx.RD
	}

	return v.Edit.Key(&ctx.Clipboard, metrics, e.Text, e.Keysym, e.Mods)
}

// ClearEdit drops a finished or detached session.
func (v *Editing) ClearEdit() {
	v.Edit = nil
	v.owner = nil
}

// Ime exposes composition only for active, unmasked edits.
func (v *Editing) Ime() *text.Composition {
	if v.Edit == nil || v.Edit.Mask != 0 {
		return nil
	}

	return &v.Edit.Ime
}

// DeleteSelection removes the selection when composition starts.
func (v *Editing) DeleteSelection() bool {
	return v.Edit != nil && v.Edit.DeleteSelection()
}

// HasSelection reports whether a range is selected.
func (v *Editing) HasSelection() bool {
	if v.Edit == nil {
		return false
	}

	_, _, ok := v.Edit.Selection()

	return ok
}

// EditDepth returns the undo and redo counts for the active session.
func (v *Editing) EditDepth() (int, int) {
	if v.Edit == nil {
		return 0, 0
	}

	return v.Edit.Undo.Depth()
}

// BeginEdit commits any other focused field before starting a new edit.
func (v *Editing) BeginEdit(w rasm.Widget, value string, selectAll bool) {
	n := rasm.BaseOf(w)

	ctx := n.Ctx()
	if ctx != nil && ctx.Focus != nil && ctx.Focus != n {
		ctx.EndEdit(true)
	}

	edit := text.NewEditor(value, selectAll)
	if style, ok := n.Widget.(interface{ InputStyle() (string, rune) }); ok {
		_, edit.Mask = style.InputStyle()
	}

	v.owner = n
	v.Edit = edit

	if ctx != nil {
		ctx.Focus = n
		ctx.Cursor = -1 // re-evaluate (text cursor)
	}

	n.Invalidate()
}

// EditKey handles a key in the active edit and returns zero if no edit is active.
func (v *Editing) EditKey(e *input.Event) int {
	n := v.owner

	if v.Edit == nil {
		return 0
	}

	ctx := n.Ctx()
	res := v.HandleKey(ctx, e)

	if (res == text.Confirm || res == text.Cancel) && ctx != nil {
		ctx.EndEdit(res == text.Confirm)
	} else if (res == text.Next || res == text.Prev) && ctx != nil {
		ctx.EndEdit(true)

		dir := 1
		if res == text.Prev {
			dir = -1
		}

		rasm.EditNext(n, dir)
	}

	n.Invalidate()

	return 1
}

// InputStyle returns the placeholder and password mask.
func (v *FieldStyle) InputStyle() (placeholder string, mask rune) {
	return v.Placeholder, v.Mask
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (v *FieldStyle) SetPlaceholder(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Placeholder = s

	n.Invalidate()
}

// SetMask displays the first rune of s in place of each character; an empty string restores plain text.
func (v *FieldStyle) SetMask(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Mask = 0
	if s != "" {
		v.Mask, _ = utf8.DecodeRuneInString(s)
	}

	if edit := fieldEdit(n); edit != nil {
		edit.Mask = v.Mask
	}

	if ctx := n.Ctx(); v.Mask != 0 && ctx != nil && ctx.Focus == n {
		ctx.HideTouchOverlay()
	}

	n.Invalidate()
}

// SetLive controls whether text edits emit changes before confirmation.
func (v *FieldStyle) SetLive(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Live, on, false)
}

// FieldStyle holds the presentation and password mask of a text input.
type FieldStyle struct {
	Live bool
	rasm.Binding
	Placeholder string
	Mask        rune
}

// DisplayText returns the current contents of a single-line field.
func (v *Input) DisplayText() string {
	return v.Text
}

// SetValueString sets the string value and notifies listeners on change.
func (v *Input) SetValueString(s string) {
	n := v.OwnerBase()
	if v.Text == s {
		return
	}

	rasm.RecordUndo(n, rasm.UndoText)

	v.Text = s
	v.followEdit()
	n.Stale()
	rasm.Changed(n)
}

// SetTextValue replaces the text value without sending a change notification.
func (v *Input) SetTextValue(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Text = s
	v.followEdit()
	n.Invalidate()
}

// TextValue returns the string value or an empty string if unavailable.
func (v *Input) TextValue() string {
	return v.Text
}

func (v *Input) followEdit() {
	if edit := fieldEdit(v.OwnerBase()); edit != nil {
		edit.Reset(v.Text)
	}
}

// Input stores an editable single-line text value.
type Input struct {
	rasm.ChangeHook
	Text string
	rasm.Binding
}

func fieldEdit(n *rasm.Base) *text.Editor {
	if c, ok := n.Widget.(interface{ ActiveEdit() *text.Editor }); ok {
		return c.ActiveEdit()
	}

	return nil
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
