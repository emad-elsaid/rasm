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
		return kit.IconSize() + int(0.3*float32(kit.Unit()))
	}
	return 0
}

// textToText is text_to_text.
func textToText(n *kit.Node) (string, bool) { return n.Text, true }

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
func textReset(n *kit.Node) { textFromText(n, "") }

// textActivate is text_activate.
func textActivate(n *kit.Node) { kit.BeginEdit(n, n.Text, true) }

// textFinish is text_finish.
func textFinish(n *kit.Node, confirm bool) {
	if confirm && n.Edit != nil {
		textFromText(n, n.Edit.Text)
	}
}

// textX is text_x. The HTML branch (e->lx - hp(4.0f)) is deferred with
// the HTML look.
func textX(n *kit.Node, e *kit.InputEvent) float32 {
	return float32(e.Lx - kit.Pad() - textInset(n))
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

// textKey is text_key.
func textKey(n *kit.Node, e *kit.InputEvent) int {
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

// textCursorAt is text_cursor_at.
func textCursorAt(n *kit.Node, x, y int) int { return kit.CursorText }

// textMeasure is text_measure.
func textMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return 7 * kit.Unit(), kit.Unit() }

// nodeMaskString is the node mask as the C's NUL-terminated char array.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}
	return string(m)
}

// textDraw is text_draw.
func textDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	inset := textInset(n)
	editing := n.Edit != nil
	st := kit.StateOf(n)
	if editing {
		st = kit.STSelect | kit.STTextInput
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Textfield, st)
	rd.WidgetTextbut(&w, r, st, n.Corners)
	if n.Icon != 0 {
		ic := w.Text
		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(n.Icon, float32(r.Xmin)+0.2*float32(kit.Unit())+float32(kit.IconSize())*0.5,
			float32(r.Ymin)+float32(r.H())*0.5, &ic, 1.0, 0)
	}
	tr := r
	tr.Xmin += inset
	if editing {
		rd.TeDraw(n.Edit, &tr, w.Text)
		return
	}
	shown := n.Text
	tc := w.Text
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

// searchInit is search_init.
func searchInit(n *kit.Node) {
	n.Icon = kit.IconsLookup("SEARCH")
	n.Flags |= kit.NFLive
	n.Placeholder = "Search"
}

// The Blender key names of key_label's table.
var keyLabelNames = []struct{ ks, name string }{
	{"space", "Spacebar"}, {"Return", "Return"}, {"Escape", "Esc"},
	{"BackSpace", "Backspace"}, {"Delete", "Delete"}, {"Tab", "Tab"},
	{"Prior", "Page Up"}, {"Next", "Page Down"},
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
func keyLabel(e *kit.InputEvent, size int) string {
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
	mods := []string{"Shift_L", "Shift_R", "Control_L", "Control_R", "Alt_L", "Alt_R",
		"Meta_L", "Meta_R", "Super_L", "Super_R", "Caps_Lock", "Win_L", "Win_R"}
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
		if ctx.Focus != nil && ctx.Focus != n && ctx.Focus.Class.CanFinishEdit() {
			ctx.Focus.Class.FinishEdit(ctx.Focus, true)
		}
		ctx.Focus = n
	}
	kit.Invalidate(n)
}

// hotkeyPress is hotkey_press.
func hotkeyPress(n *kit.Node, e *kit.InputEvent) int {
	if n.DragMode != 99 {
		hotkeyActivate(n)
	}
	return 1
}

// hotkeyFinish is hotkey_finish.
func hotkeyFinish(n *kit.Node, confirm bool) {
	n.DragMode = 0
	kit.Invalidate(n)
}

// hotkeyKey is hotkey_key.
func hotkeyKey(n *kit.Node, e *kit.InputEvent) int {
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
		hotkeyFinish(n, false)
	} else if !isModifier(e.Keysym) {
		buf := keyLabel(e, 96) // char buf[96]
		if ctx != nil {
			ctx.Focus = nil
		}
		hotkeyFinish(n, true)
		textFromText(n, buf)
	}
	return 1
}

// hotkeyMeasure is hotkey_measure.
func hotkeyMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return 6 * kit.Unit(), kit.Unit() }

// hotkeyDraw is hotkey_draw.
func hotkeyDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	cap := n.DragMode == 99
	st := kit.StateOf(n)
	if cap {
		st |= kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Regular, st)
	rd.WidgetBut(&w, r, st, n.Corners)
	v := "None"
	if cap {
		v = "Press a key"
	} else if n.Text != "" {
		v = n.Text
	}
	if n.Label != "" {
		v = n.Label + ": " + v
	}
	rd.TextIn(r, v, w.Text, kit.AlignCenter, false)
}

// -- Tab / Shift+Tab field walk (kit_core.c) ----------------------------

// -- classes ------------------------------------------------------------

// textBehaviour is TEXT_CLASS_COMMON: the single-line text editing hooks.
type textBehaviour struct{}

func (textBehaviour) ClassName() string                                { return "text" }
func (textBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) { return textMeasure(rd, n) }
func (textBehaviour) Draw(rd *kit.Renderer, n *kit.Node)               { textDraw(rd, n) }
func (textBehaviour) Press(n *kit.Node, e *kit.InputEvent) int         { return textPress(n, e) }
func (textBehaviour) Dbl(n *kit.Node, e *kit.InputEvent) int           { return textDbl(n, e) }
func (textBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int          { return textDrag(n, e) }
func (textBehaviour) Key(n *kit.Node, e *kit.InputEvent) int           { return textKey(n, e) }
func (textBehaviour) CursorAt(n *kit.Node, x, y int) int               { return textCursorAt(n, x, y) }
func (textBehaviour) FinishEdit(n *kit.Node, confirm bool)             { textFinish(n, confirm) }
func (textBehaviour) ToText(n *kit.Node) (string, bool)                { return textToText(n) }
func (textBehaviour) FromText(n *kit.Node, s string) bool              { return textFromText(n, s) }
func (textBehaviour) Reset(n *kit.Node)                                { textReset(n) }
func (textBehaviour) Activate(n *kit.Node)                             { textActivate(n) }

// searchBehaviour is the search field class.
type searchBehaviour struct{ textBehaviour }

func (searchBehaviour) ClassName() string { return "search" }
func (searchBehaviour) Init(n *kit.Node)  { searchInit(n) }

// hotkeyBehaviour is the key capture class.
type hotkeyBehaviour struct{}

func (hotkeyBehaviour) ClassName() string { return "hotkey" }
func (hotkeyBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return hotkeyMeasure(rd, n)
}
func (hotkeyBehaviour) Draw(rd *kit.Renderer, n *kit.Node)       { hotkeyDraw(rd, n) }
func (hotkeyBehaviour) Press(n *kit.Node, e *kit.InputEvent) int { return hotkeyPress(n, e) }
func (hotkeyBehaviour) Key(n *kit.Node, e *kit.InputEvent) int   { return hotkeyKey(n, e) }
func (hotkeyBehaviour) FinishEdit(n *kit.Node, confirm bool)     { hotkeyFinish(n, confirm) }
func (hotkeyBehaviour) ToText(n *kit.Node) (string, bool)        { return textToText(n) }
func (hotkeyBehaviour) FromText(n *kit.Node, s string) bool      { return textFromText(n, s) }
func (hotkeyBehaviour) Reset(n *kit.Node)                        { textReset(n) }
func (hotkeyBehaviour) Activate(n *kit.Node)                     { hotkeyActivate(n) }

var (
	textClass = kit.NewClass(textBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleTextInput, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps: kit.CapTextInput, Cursor: kit.CursorText,
	})
	searchClass = kit.NewClass(searchBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleSearchInput, Flags: kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps: kit.CapTextInput, Cursor: kit.CursorText,
	})
	hotkeyClass = kit.NewClass(hotkeyBehaviour{}, kit.ClassMeta{
		A11yRole: kit.RoleTextInput, Flags: kit.ClsInteractive | kit.ClsValue,
		Caps: kit.CapHotkeyInput,
	})
)

func init() {
	kit.RegisterClass(textClass)
	kit.RegisterClass(searchClass)
	kit.RegisterClass(hotkeyClass)
}
