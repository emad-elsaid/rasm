// SPDX-License-Identifier: GPL-3.0-or-later

// Package text provides single-line editing with masking and live updates.
package text

import (
	"github.com/emad-elsaid/rasm"
)

// Text edits a single line with optional masking and live updates.
type Text struct {
	rasm.LeadingIcon
	rasm.FieldStyle
	rasm.Base
	Field
	rasm.Editing
}

// New creates a single-line text field.
func New(label, value string, o Opt) *Text {
	w := &Text{}
	rasm.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)
	w.Configure(label, value, o)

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
func (w *Text) Activate() {
	rasm.BeginEdit(w, w.Text, true)
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *Text) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// Press starts editing if needed and places or extends the selection.
func (w *Text) Press(e *rasm.InputEvent) int {
	if w.Edit == nil {
		rasm.BeginEdit(w, w.Text, false)
	}

	rd := rasm.RendererOf(w)
	rd.TeClick(w.Edit, w.textX(rd, e), rasm.EvShift(e))
	w.Invalidate()

	return 1
}

// Dbl selects a word while editing or starts an edit otherwise.
func (w *Text) Dbl(e *rasm.InputEvent) int {
	if w.Edit == nil {
		return w.Press(e)
	}

	rd := rasm.RendererOf(w)
	rasm.TeSelectWord(w.Edit, rd.TeIndexAt(w.Edit, w.textX(rd, e)))
	w.Invalidate()

	return 1
}

// Drag extends the selection during an active edit.
func (w *Text) Drag(e *rasm.InputEvent) int {
	if w.Edit != nil {
		rd := rasm.RendererOf(w)
		rd.TeDrag(w.Edit, w.textX(rd, e))
		w.Invalidate()
	}

	return 1
}

// Key handles editing shortcuts and text input.
func (w *Text) Key(e *rasm.InputEvent) int {
	if w.Edit == nil {
		if rasm.ValueKey(w, e) {
			return 1
		}

		return 0
	}

	te := w.Edit
	before := te.Text
	ctx := w.Ctx()
	res := rasm.TeKey(te, ctx, e.Text, e.Keysym, e.Mods)

	if w.Live && res == rasm.TEChanged && before != te.Text {
		w.FromText(te.Text)
	}

	if res == rasm.TENext || res == rasm.TEPrev {
		if ctx != nil {
			ctx.Focus = nil

			w.FinishEdit(true)

			w.Edit = nil

			dir := -1

			if res == rasm.TENext {
				dir = 1
			}

			rasm.EditNext(w, dir)
		}

		w.Invalidate()

		return 1
	}

	if res == rasm.TEConfirm && w.EventsEnabled() {
		rasm.Emit(w, rasm.EvSubmit, nil, 0, 0)
	}

	if res == rasm.TEConfirm || res == rasm.TECancel {
		// end the edit and release focus
		if ctx != nil {
			ctx.Focus = nil

			if res == rasm.TEConfirm {
				w.FinishEdit(true)
			}

			// cancel: live fields already applied the text
			w.Edit = nil
		}
	}

	w.Invalidate()

	return 1
}

// CursorAt returns the text insertion cursor.
func (w *Text) CursorAt(x, y int) int {
	return rasm.CursorText
}

// Measure reserves seven widget units by one.
func (w *Text) Measure(rd *rasm.Renderer) (float32, float32) {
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
func (w *Text) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	inset := w.inset(rd)
	editing := w.Edit != nil
	st := rasm.StateOf(w)

	if editing {
		st = rasm.STSelect | rasm.STTextInput
	}

	colors := rd.WidgetState(&rd.Theme.Textfield, st)
	rd.WidgetTextbut(&colors, r, st, w.Corners)

	if !w.Icon.IsZero() {
		ic := colors.Text

		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(w.Icon, float32(r.Min.X)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ic, 1.0, 0)
	}

	tr := r

	tr.Min.X += inset

	if editing {
		rd.TeDraw(w.Edit, &tr, colors.Text)

		return
	}

	shown := w.Text
	tc := colors.Text

	if shown == "" {
		shown = w.Placeholder
		tc[3] = uint8(float32(tc[3]) * 0.65)
	}

	if w.Mask != 0 && w.Text != "" {
		shown = rasm.MaskText(w.Text, len(w.Text), nodeMaskString(w.Mask))
	}

	if w.Label != "" {
		shown = w.Label + ": " + shown
	}

	rd.TextIn(tr, shown, tc, rasm.AlignLeft, false)
}

// WidgetInfo identifies a single-line input with drag selection.
func (*Text) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "text",
		A11yRole: rasm.RoleTextInput,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTextInput,
		Cursor:   rasm.CursorText,
	}
}

func (w *Text) inset(rd *rasm.Renderer) int {
	if w.Icon.IsZero() {
		return 0
	}

	return rd.IconSize() + int(0.3*float32(rd.Unit()))
}

func (w *Text) textX(rd *rasm.Renderer, e *rasm.InputEvent) float32 {
	return float32(e.Lx - rd.Pad() - w.inset(rd))
}

// Field stores the label and editable value of a single-line field.
type Field struct {
	rasm.LabelText
	rasm.TextInput
}

// ToText returns the stored value without masking.
func (w *Field) ToText() (string, bool) {
	return w.Text, true
}

// FromText records undo and notifies listeners when the value changes.
func (w *Field) FromText(s string) bool {
	owner := w.TextInput.OwnerBase()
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
func (n *Field) Configure(label, value string, o Opt) {
	owner := n.TextInput.OwnerBase()
	o.Apply(owner.Widget)

	if label != "" {
		n.SetLabel(label)
	}

	n.SetTextValue(value)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(owner.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Text) }})
	}
}
