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

// textInset is text_inset: the icon's room before the text.
func textInset(n *kit.Node) int {
	if n.Icon != 0 {
		rd := kit.RendererOf(n)

		return rd.IconSize() + int(0.3*float32(rd.Unit()))
	}

	return 0
}

// textToText is text_to_text.
func textToText(n *kit.Node) (string, bool) {
	return n.Text, true
}

// textFromText is text_from_text.
func textFromText(n *kit.Node, s string) bool {
	if n.Text != s {
		kit.RecordUndo(n, 1) // bk_undo_record(n, 1)
		n.Text = s
		kit.Changed(n)
	}

	return true
}

// textReset is text_reset.
func textReset(n *kit.Node) {
	textFromText(n, "")
}

// Activate is text_activate.
func (w *Text) Activate() {
	n := w.BaseWidget()
	kit.BeginEdit(n, n.Text, true)
}

// textFinish is text_finish.
func textFinish(n *kit.Node, confirm bool) {
	if confirm && n.Edit != nil {
		textFromText(n, n.Edit.Text)
	}
}

// textX is text_x. The HTML branch (e->lx - hp(4.0f)) is deferred with
// the HTML look.
func textX(n *kit.Node, e *kit.InputEvent) float32 {
	return float32(e.Lx - kit.RendererOf(n).Pad() - textInset(n))
}

// textPress is text_press.
func textPress(n *kit.Node, e *kit.InputEvent) int {
	if n.Edit == nil {
		kit.BeginEdit(n, n.Text, false)
	}
	kit.RendererOf(n).TeClick(n.Edit, textX(n, e), kit.EvShift(e))
	kit.Invalidate(n)

	return 1
}

// textDbl is text_dbl.
func textDbl(n *kit.Node, e *kit.InputEvent) int {
	if n.Edit == nil {
		return textPress(n, e)
	}
	kit.TeSelectWord(n.Edit, kit.RendererOf(n).TeIndexAt(n.Edit, textX(n, e)))
	kit.Invalidate(n)

	return 1
}

// textDrag is text_drag.
func textDrag(n *kit.Node, e *kit.InputEvent) int {
	if n.Edit != nil {
		kit.RendererOf(n).TeDrag(n.Edit, textX(n, e))
		kit.Invalidate(n)
	}

	return 1
}

// Key is text_key.
func (w *Text) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if n.Edit == nil {
		if kit.ValueKey(n, e) {
			return 1
		}

		return 0
	}
	te := n.Edit
	before := te.Text
	ctx := n.Ctx()
	res := kit.TeKey(te, ctx, e.Text, e.Keysym, e.Mods)
	if n.Flags&kit.NFLive != 0 && res == kit.TEChanged && before != te.Text {
		textFromText(n, te.Text)
	}
	if res == kit.TENext || res == kit.TEPrev {
		if ctx != nil {
			ctx.Focus = nil
			textFinish(n, true)
			n.Edit = nil
			dir := -1
			if res == kit.TENext {
				dir = 1
			}
			kit.EditNext(n, dir)
		}
		kit.Invalidate(n)

		return 1
	}
	if res == kit.TEConfirm && n.Flags&kit.NFEvents != 0 {
		kit.Emit(n, kit.EvSubmit, nil, 0, 0)
	}
	if res == kit.TEConfirm || res == kit.TECancel {
		// end the edit and release focus
		if ctx != nil {
			ctx.Focus = nil
			if res == kit.TEConfirm {
				textFinish(n, true)
			}
			// cancel: live fields already applied the text
			n.Edit = nil
		}
	}
	kit.Invalidate(n)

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
	n := w.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	inset := textInset(n)
	editing := n.Edit != nil
	st := kit.StateOf(n)
	if editing {
		st = kit.STSelect | kit.STTextInput
	}
	colors := kit.WidgetState(&rd.Theme.Textfield, st)
	rd.WidgetTextbut(&colors, r, st, n.Corners)
	if n.Icon != 0 {
		ic := colors.Text
		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(n.Icon, float32(r.Xmin)+0.2*float32(rd.Unit())+float32(rd.IconSize())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1.0, 0)
	}
	tr := r
	tr.Xmin += inset
	if editing {
		rd.TeDraw(n.Edit, &tr, colors.Text)

		return
	}
	shown := n.Text
	tc := colors.Text
	if shown == "" {
		shown = n.Placeholder
		tc[3] = uint8(float32(tc[3]) * 0.45)
	}
	if n.Mask != 0 && n.Text != "" {
		shown = kit.MaskText(n.Text, len(n.Text), nodeMaskString(n.Mask))
	}
	if n.Label != "" {
		shown = n.Label + ": " + shown
	}
	rd.TextIn(tr, shown, tc, kit.AlignLeft, false)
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

// hotkeyActivate is hotkey_activate.
func hotkeyActivate(n *kit.Node) {
	ctx := n.Ctx()
	n.DragMode = 99 // capturing
	if ctx != nil {
		if ctx.Focus != nil && ctx.Focus != n {
			if editor, ok := ctx.Focus.Widget.(kit.Editor); ok {
				editor.FinishEdit(true)
			}
		}
		ctx.Focus = n
	}
	kit.Invalidate(n)
}

// Press is hotkey_press.
func (w *Hotkey) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if n.DragMode != 99 {
		hotkeyActivate(n)
	}

	return 1
}

// hotkeyFinish is hotkey_finish.
func hotkeyFinish(n *kit.Node) {
	n.DragMode = 0
	kit.Invalidate(n)
}

// Key is hotkey_key.
func (w *Hotkey) Key(e *kit.InputEvent) int {
	n := w.BaseWidget()
	if n.DragMode != 99 {
		if kit.ValueKey(n, e) {
			return 1
		}

		return 0
	}
	ctx := n.Ctx()
	if kit.KeysymIs(e.Keysym, "Escape") {
		if ctx != nil {
			ctx.Focus = nil
		}
		hotkeyFinish(n)
	} else if !isModifier(e.Keysym) {
		buf := keyLabel(e) // char buf[96]
		if ctx != nil {
			ctx.Focus = nil
		}
		hotkeyFinish(n)
		textFromText(n, buf)
	}

	return 1
}

// Measure is hotkey_measure.
func (w *Hotkey) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), rd.Unit()
}

// Draw is hotkey_draw.
func (w *Hotkey) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	capturing := n.DragMode == 99
	st := kit.StateOf(n)
	if capturing {
		st |= kit.STSelect
	}
	colors := kit.WidgetState(&rd.Theme.Regular, st)
	rd.WidgetBut(&colors, r, st, n.Corners)
	v := "None"
	if capturing {
		v = "Press a key"
	} else if n.Text != "" {
		v = n.Text
	}
	if n.Label != "" {
		v = n.Label + ": " + v
	}
	rd.TextIn(r, v, colors.Text, kit.AlignCenter, false)
}

// -- Tab / Shift+Tab field walk (kit_core.c) ----------------------------

// -- widget types -------------------------------------------------------

// Text edits a single line with optional masking and live updates.
type Text struct{ kit.Base }

// Press starts editing if needed and places or extends the selection.
func (w *Text) Press(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return textPress(n, e)
}

// Dbl selects a word while editing or starts an edit otherwise.
func (w *Text) Dbl(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return textDbl(n, e)
}

// Drag extends the selection during an active edit.
func (w *Text) Drag(e *kit.InputEvent) int {
	n := w.BaseWidget()

	return textDrag(n, e)
}

// FinishEdit applies the edit buffer only on confirmation.
func (w *Text) FinishEdit(b bool) {
	n := w.BaseWidget()
	textFinish(n, b)
}

// ToText returns the stored value without masking.
func (w *Text) ToText() (string, bool) {
	n := w.BaseWidget()

	return textToText(n)
}

// FromText records undo and notifies listeners when the value changes.
func (w *Text) FromText(s string) bool {
	n := w.BaseWidget()

	return textFromText(n, s)
}

// Reset clears the stored value through the normal edit path.
func (w *Text) Reset() {
	n := w.BaseWidget()
	textReset(n)
}

// Search is a single-line field with the search input accessibility role.
type Search struct{ Text }

// Hotkey captures a key combination as a display label.
type Hotkey struct{ kit.Base }

// FinishEdit stops capture without changing the stored shortcut.
func (w *Hotkey) FinishEdit(b bool) {
	n := w.BaseWidget()
	hotkeyFinish(n)
}

// ToText returns the stored shortcut label.
func (w *Hotkey) ToText() (string, bool) {
	n := w.BaseWidget()

	return textToText(n)
}

// FromText stores a shortcut label without parsing it.
func (w *Hotkey) FromText(s string) bool {
	n := w.BaseWidget()

	return textFromText(n, s)
}

// Reset clears the stored shortcut label.
func (w *Hotkey) Reset() {
	n := w.BaseWidget()
	textReset(n)
}

// Activate takes focus and starts listening for a shortcut.
func (w *Hotkey) Activate() {
	n := w.BaseWidget()
	hotkeyActivate(n)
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
