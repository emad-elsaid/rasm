// SPDX-License-Identifier: GPL-3.0-or-later

// Package text provides single-line editing with masking and live updates.
package text

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/textfield"
)

// Text edits a single line with optional masking and live updates.
type Text struct {
	kit.LeadingIcon
	kit.FieldStyle
	textfield.Field
	kit.Editing
}

// New creates a single-line text field.
func New(label, value string, o Opt) *Text {
	w := &Text{}
	kit.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)
	textfield.Configure(&w.Field, label, value, textfield.Options(o))
	if o.Placeholder != "" {
		w.SetPlaceholder(o.Placeholder)
	}
	if o.Icon != "" {
		w.SetIconName(o.Icon)
	}
	if o.Live {
		w.SetLive(true)
	}

	return w
}

// Activate opens the editor with the whole value selected.
func (w *Text) Activate() {
	kit.BeginEdit(w, w.Text, true)
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *Text) FinishEdit(confirm bool) {
	if confirm && w.Edit != nil {
		w.FromText(w.Edit.Text)
	}
}

// Press starts editing if needed and places or extends the selection.
func (w *Text) Press(e *kit.InputEvent) int {
	if w.Edit == nil {
		kit.BeginEdit(w, w.Text, false)
	}
	rd := kit.RendererOf(w)
	rd.TeClick(w.Edit, w.textX(rd, e), kit.EvShift(e))
	w.Invalidate()

	return 1
}

// Dbl selects a word while editing or starts an edit otherwise.
func (w *Text) Dbl(e *kit.InputEvent) int {
	if w.Edit == nil {
		return w.Press(e)
	}
	rd := kit.RendererOf(w)
	kit.TeSelectWord(w.Edit, rd.TeIndexAt(w.Edit, w.textX(rd, e)))
	w.Invalidate()

	return 1
}

// Drag extends the selection during an active edit.
func (w *Text) Drag(e *kit.InputEvent) int {
	if w.Edit != nil {
		rd := kit.RendererOf(w)
		rd.TeDrag(w.Edit, w.textX(rd, e))
		w.Invalidate()
	}

	return 1
}

// Key handles editing shortcuts and text input.
func (w *Text) Key(e *kit.InputEvent) int {
	if w.Edit == nil {
		if kit.ValueKey(w, e) {
			return 1
		}

		return 0
	}
	te := w.Edit
	before := te.Text
	ctx := w.Ctx()
	res := kit.TeKey(te, ctx, e.Text, e.Keysym, e.Mods)
	if w.Live && res == kit.TEChanged && before != te.Text {
		w.FromText(te.Text)
	}
	if res == kit.TENext || res == kit.TEPrev {
		if ctx != nil {
			ctx.Focus = nil
			w.FinishEdit(true)
			w.Edit = nil
			dir := -1
			if res == kit.TENext {
				dir = 1
			}
			kit.EditNext(w, dir)
		}
		w.Invalidate()

		return 1
	}
	if res == kit.TEConfirm && w.EventsEnabled() {
		kit.Emit(w, kit.EvSubmit, nil, 0, 0)
	}
	if res == kit.TEConfirm || res == kit.TECancel {
		// end the edit and release focus
		if ctx != nil {
			ctx.Focus = nil
			if res == kit.TEConfirm {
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
	return kit.CursorText
}

// Measure reserves seven widget units by one.
func (w *Text) Measure(rd *kit.Renderer) (int, int) {
	return 7 * rd.Unit(), rd.Unit()
}

// nodeMaskString returns an empty string when masking is disabled.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}

	return string(m)
}

// Draw paints the field and its optionally masked text.
func (w *Text) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(w)
	inset := w.inset(rd)
	editing := w.Edit != nil
	st := kit.StateOf(w)
	if editing {
		st = kit.STSelect | kit.STTextInput
	}
	colors := kit.WidgetState(&rd.Theme.Textfield, st)
	rd.WidgetTextbut(&colors, r, st, w.Corners)
	if w.Icon != 0 {
		ic := colors.Text
		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(w.Icon, float32(r.Xmin)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1.0, 0)
	}
	tr := r
	tr.Xmin += inset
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
		shown = kit.MaskText(w.Text, len(w.Text), nodeMaskString(w.Mask))
	}
	if w.Label != "" {
		shown = w.Label + ": " + shown
	}
	rd.TextIn(tr, shown, tc, kit.AlignLeft, false)
}

// WidgetInfo identifies a single-line input with drag selection.
func (*Text) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "text",
		A11yRole: kit.RoleTextInput,
		Flags:    kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:     kit.CapTextInput,
		Cursor:   kit.CursorText,
	}
}

func (w *Text) inset(rd *kit.Renderer) int {
	if w.Icon == 0 {
		return 0
	}

	return rd.IconSize() + int(0.3*float32(rd.Unit()))
}

func (w *Text) textX(rd *kit.Renderer, e *kit.InputEvent) float32 {
	return float32(e.Lx - rd.Pad() - w.inset(rd))
}
