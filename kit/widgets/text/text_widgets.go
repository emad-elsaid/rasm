// Text, search and hotkey fields: single-line text editing, the search
// field with its magnifier, and Blender-style key capture. Faithful
// port of kit_widgets.c's "Text fields: TextField, SearchField,
// HotkeyField" section (text_*, search_init, key_label, is_modifier,
// hotkey_*) plus the Tab field walk of kit_core.c. The editing core and
// its drawing are textedit.go's Te* functions.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// Text edits a single line with optional masking and live updates.
type Text struct {
	kit.LeadingIcon
	kit.FieldStyle
	field
	kit.Editing
}

// Search is a single-line field with the search input accessibility role.
type Search struct{ Text }

// Hotkey captures a key combination as a display label.
type Hotkey struct {
	field
	capturing bool
}

type field struct {
	kit.Base
	kit.LabelText
	kit.TextInput
}

// ToText returns the stored value without masking.
func (w *field) ToText() (string, bool) {
	return w.Text, true
}

// FromText records undo and notifies listeners when the value changes.
func (w *field) FromText(s string) bool {
	if w.Text != s {
		kit.RecordUndo(w, kit.UndoText)
		w.Text = s
		kit.Changed(w)
	}

	return true
}

// Reset clears the stored value through the normal edit path.
func (w *field) Reset() {
	w.FromText("")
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

// Key is text_key.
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

// CursorAt is text_cursor_at.
func (w *Text) CursorAt(x, y int) int {
	return kit.CursorText
}

// Measure is text_measure.
func (w *Text) Measure(rd *kit.Renderer) (int, int) {
	return 7 * rd.Unit(), rd.Unit()
}

// nodeMaskString is the node mask as the C's NUL-terminated char array.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}

	return string(m)
}

// Draw is text_draw.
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
		tc[3] = uint8(float32(tc[3]) * 0.45)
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

// The Blender key names of key_label's table.
var keyLabelNames = []struct{ ks, name string }{
	{"space", "Spacebar"},
	{"Return", "Return"},
	{"Escape", "Esc"},
	{"BackSpace", "Backspace"},
	{"Delete", "Delete"},
	{"Tab", "Tab"},
	{"Prior", "Page Up"},
	{"Next", "Page Down"},
}

// truncateLabel is the C's strncat(buffer, s, size - strlen - 1).
func truncateLabel(s string, size int) string {
	if size <= 0 {
		return ""
	}
	if len(s) >= size {
		return s[:size-1]
	}

	return s
}

// keyLabel is key_label: Blender-style key text, e.g. "Ctrl Shift A".
func keyLabel(e *kit.InputEvent) string {
	const size = 96
	var b strings.Builder
	if kit.EvCtrl(e) {
		b.WriteString("Ctrl ")
	}
	if kit.EvAlt(e) {
		b.WriteString("Alt ")
	}
	if kit.EvShift(e) {
		b.WriteString("Shift ")
	}

	for _, kn := range keyLabelNames {
		if kit.KeysymIs(e.Keysym, kn.ks) {
			return truncateLabel(b.String()+kn.name, size)
		}
	}
	k := e.Keysym
	if len(k) > 31 { // char k[32]
		k = k[:31]
	}
	if len(k) == 1 && k[0] >= 'a' && k[0] <= 'z' {
		k = string(k[0] - 'a' + 'A')
	}
	k = strings.ReplaceAll(k, "_", " ")

	return truncateLabel(b.String()+k, size)
}

// isModifier is is_modifier.
func isModifier(ks string) bool {
	mods := []string{
		"Shift_L", "Shift_R", "Control_L", "Control_R", "Alt_L", "Alt_R",
		"Meta_L", "Meta_R", "Super_L", "Super_R", "Caps_Lock", "Win_L", "Win_R",
	}
	for _, m := range mods {
		if kit.KeysymIs(ks, m) {
			return true
		}
	}

	return false
}

// Activate takes focus and starts listening for a shortcut.
func (w *Hotkey) Activate() {
	ctx := w.Ctx()
	w.capturing = true
	if ctx != nil {
		if ctx.Focus != nil && ctx.Focus != &w.Base {
			if editor, ok := ctx.Focus.Widget.(kit.Editor); ok {
				editor.FinishEdit(true)
			}
		}
		ctx.Focus = &w.Base
	}
	w.Invalidate()
}

// Press is hotkey_press.
func (w *Hotkey) Press(e *kit.InputEvent) int {
	if !w.capturing {
		w.Activate()
	}

	return 1
}

// FinishEdit stops capture without changing the stored shortcut.
func (w *Hotkey) FinishEdit(bool) {
	w.capturing = false
	w.Invalidate()
}

// Key is hotkey_key.
func (w *Hotkey) Key(e *kit.InputEvent) int {
	if !w.capturing {
		if kit.ValueKey(w, e) {
			return 1
		}

		return 0
	}
	ctx := w.Ctx()
	if kit.KeysymIs(e.Keysym, "Escape") {
		if ctx != nil {
			ctx.Focus = nil
		}
		w.FinishEdit(false)
	} else if !isModifier(e.Keysym) {
		buf := keyLabel(e) // char buf[96]
		if ctx != nil {
			ctx.Focus = nil
		}
		w.FinishEdit(false)
		w.FromText(buf)
	}

	return 1
}

// Measure is hotkey_measure.
func (w *Hotkey) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), rd.Unit()
}

// Draw is hotkey_draw.
func (w *Hotkey) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(w)
	capturing := w.capturing
	st := kit.StateOf(w)
	if capturing {
		st |= kit.STSelect
	}
	colors := kit.WidgetState(&rd.Theme.Regular, st)
	rd.WidgetBut(&colors, r, st, w.Corners)
	v := "None"
	if capturing {
		v = "Press a key"
	} else if w.Text != "" {
		v = w.Text
	}
	if w.Label != "" {
		v = w.Label + ": " + v
	}
	rd.TextIn(r, v, colors.Text, kit.AlignCenter, false)
}

// WidgetInfo identifies a searchable text input with drag selection.
func (*Search) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "search",
		A11yRole: kit.RoleSearchInput,
		Flags:    kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:     kit.CapTextInput,
		Cursor:   kit.CursorText,
	}
}

// WidgetInfo identifies a key capture field with IME disabled.
func (*Hotkey) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "hotkey",
		A11yRole: kit.RoleTextInput,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapNoIme,
	}
}
