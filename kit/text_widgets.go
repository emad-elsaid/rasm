// Text, search and hotkey fields: single-line text editing, the search
// field with its magnifier, and Blender-style key capture. Faithful
// port of kit_widgets.c's "Text fields: TextField, SearchField,
// HotkeyField" section (text_*, search_init, key_label, is_modifier,
// hotkey_*) plus the Tab field walk of kit_core.c. The editing core and
// its drawing are textedit.go's Te* functions.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "strings"

// textInset is text_inset: the icon's room before the text.
func textInset(n *Node) int {
	if n.Icon != 0 {
		return IconSize() + int(0.3*float32(Unit()))
	}
	return 0
}

// textToText is text_to_text.
func textToText(n *Node) (string, bool) { return n.Text, true }

// textFromText is text_from_text.
func textFromText(n *Node, s string) bool {
	if n.Text != s {
		recordUndo(n, 1) // bk_undo_record(n, 1)
		n.Text = s
		changed(n)
	}
	return true
}

// textReset is text_reset.
func textReset(n *Node) { textFromText(n, "") }

// textActivate is text_activate.
func textActivate(n *Node) { beginEdit(n, n.Text, true) }

// textFinish is text_finish.
func textFinish(n *Node, confirm bool) {
	if confirm && n.Edit != nil {
		textFromText(n, n.Edit.Text)
	}
}

// textX is text_x. The HTML branch (e->lx - hp(4.0f)) is deferred with
// the HTML look.
func textX(n *Node, e *InputEvent) float32 {
	return float32(e.Lx - Pad() - textInset(n))
}

// textPress is text_press.
func textPress(n *Node, e *InputEvent) int {
	if n.Edit == nil {
		beginEdit(n, n.Text, false)
	}
	nodeRD(n).TeClick(n.Edit, textX(n, e), EvShift(e))
	invalidate(n)
	return 1
}

// textDbl is text_dbl.
func textDbl(n *Node, e *InputEvent) int {
	if n.Edit == nil {
		return textPress(n, e)
	}
	TeSelectWord(n.Edit, nodeRD(n).TeIndexAt(n.Edit, textX(n, e)))
	invalidate(n)
	return 1
}

// textDrag is text_drag.
func textDrag(n *Node, e *InputEvent) int {
	if n.Edit != nil {
		nodeRD(n).TeDrag(n.Edit, textX(n, e))
		invalidate(n)
	}
	return 1
}

// textKey is text_key.
func textKey(n *Node, e *InputEvent) int {
	if n.Edit == nil {
		if ValueKey(n, e) {
			return 1
		}
		return 0
	}
	te := n.Edit
	before := te.Text
	ctx := n.Ctx()
	res := TeKey(te, ctx, e.Text, e.Keysym, e.Mods)
	if n.Flags&NFLive != 0 && res == TEChanged && before != te.Text {
		textFromText(n, te.Text)
	}
	if res == TENext || res == TEPrev {
		if ctx != nil {
			ctx.Focus = nil
			textFinish(n, true)
			n.Edit = nil
			dir := -1
			if res == TENext {
				dir = 1
			}
			editNext(n, dir)
		}
		invalidate(n)
		return 1
	}
	if res == TEConfirm && n.Flags&NFEvents != 0 {
		emit(n, EvSubmit, nil, 0, 0)
	}
	if res == TEConfirm || res == TECancel {
		// end the edit and release focus
		if ctx != nil {
			ctx.Focus = nil
			if res == TEConfirm {
				textFinish(n, true)
			}
			// cancel: live fields already applied the text
			n.Edit = nil
		}
	}
	invalidate(n)
	return 1
}

// textCursorAt is text_cursor_at.
func textCursorAt(n *Node, x, y int) int { return CursorText }

// textMeasure is text_measure.
func (rd *Renderer) textMeasure(n *Node) (int, int) { return 7 * Unit(), Unit() }

// nodeMaskString is the node mask as the C's NUL-terminated char array.
func nodeMaskString(m rune) string {
	if m == 0 {
		return ""
	}
	return string(m)
}

// textDraw is text_draw.
func (rd *Renderer) textDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	inset := textInset(n)
	editing := n.Edit != nil
	st := stateOf(n)
	if editing {
		st = STSelect | STTextInput
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Textfield, st)
	rd.WidgetTextbut(&w, r, st, n.Corners)
	if n.Icon != 0 {
		ic := w.Text
		ic[3] = uint8(float32(ic[3]) * 0.7)
		rd.Icon(n.Icon, float32(r.Xmin)+0.2*float32(Unit())+float32(IconSize())*0.5,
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
		shown = MaskText(n.Text, len(n.Text), nodeMaskString(n.Mask))
	}
	if n.Label != "" {
		shown = n.Label + ": " + shown
	}
	rd.TextIn(tr, shown, tc, AlignLeft, false)
}

// searchInit is search_init.
func searchInit(n *Node) {
	n.Icon = IconsLookup("SEARCH")
	n.Flags |= NFLive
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
func keyLabel(e *InputEvent, size int) string {
	var b strings.Builder
	if EvCtrl(e) {
		b.WriteString("Ctrl ")
	}
	if EvAlt(e) {
		b.WriteString("Alt ")
	}
	if EvShift(e) {
		b.WriteString("Shift ")
	}
	for _, kn := range keyLabelNames {
		if keysymIs(e.Keysym, kn.ks) {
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
		if keysymIs(ks, m) {
			return true
		}
	}
	return false
}

// hotkeyActivate is hotkey_activate.
func hotkeyActivate(n *Node) {
	ctx := n.Ctx()
	n.DragMode = 99 // capturing
	if ctx != nil {
		if ctx.Focus != nil && ctx.Focus != n && ctx.Focus.Class.CanFinishEdit() {
			ctx.Focus.Class.FinishEdit(ctx.Focus, true)
		}
		ctx.Focus = n
	}
	invalidate(n)
}

// hotkeyPress is hotkey_press.
func hotkeyPress(n *Node, e *InputEvent) int {
	if n.DragMode != 99 {
		hotkeyActivate(n)
	}
	return 1
}

// hotkeyFinish is hotkey_finish.
func hotkeyFinish(n *Node, confirm bool) {
	n.DragMode = 0
	invalidate(n)
}

// hotkeyKey is hotkey_key.
func hotkeyKey(n *Node, e *InputEvent) int {
	if n.DragMode != 99 {
		if ValueKey(n, e) {
			return 1
		}
		return 0
	}
	ctx := n.Ctx()
	if keysymIs(e.Keysym, "Escape") {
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
func (rd *Renderer) hotkeyMeasure(n *Node) (int, int) { return 6 * Unit(), Unit() }

// hotkeyDraw is hotkey_draw.
func (rd *Renderer) hotkeyDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	cap := n.DragMode == 99
	st := stateOf(n)
	if cap {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Regular, st)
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
	rd.TextIn(r, v, w.Text, AlignCenter, false)
}

// -- Tab / Shift+Tab field walk (kit_core.c) ----------------------------

// isEditable is is_editable. The C compares the class pointers; the
// class name is the same set here.
func isEditable(n *Node) bool {
	switch n.Class.Name {
	case "number", "slider", "text", "search":
		return true
	}
	return false
}

// collectEditable is collect_editable.
func collectEditable(n *Node, out []*Node) []*Node {
	if !n.Visible() || len(out) >= 512 {
		return out
	}
	if n.Class.Name == "panel" && n.Flags&NFCollapsed != 0 {
		return out
	}
	if isEditable(n) && n.Enabled() {
		out = append(out, n)
	}
	for _, k := range n.Kids {
		out = collectEditable(k, out)
	}
	return out
}

// nextEditable is bk_next_editable.
func nextEditable(from *Node, dir int) *Node {
	top := from
	for top.Parent != nil {
		top = top.Parent
	}
	list := collectEditable(top, nil)
	at := -1
	for i, n := range list {
		if n == from {
			at = i
		}
	}
	if at < 0 || len(list) < 2 {
		return nil
	}
	return list[(at+dir+len(list))%len(list)]
}

// editNext is bk_edit_next.
func editNext(from *Node, dir int) {
	next := nextEditable(from, dir)
	if next != nil && next.Class.CanActivate() {
		next.Class.Activate(next)
	}
}

// -- classes ------------------------------------------------------------

// textBehaviour is TEXT_CLASS_COMMON: the single-line text editing hooks.
type textBehaviour struct{}

func (textBehaviour) ClassName() string                        { return "text" }
func (textBehaviour) Measure(rd *Renderer, n *Node) (int, int) { return rd.textMeasure(n) }
func (textBehaviour) Draw(rd *Renderer, n *Node)               { rd.textDraw(n) }
func (textBehaviour) Press(n *Node, e *InputEvent) int         { return textPress(n, e) }
func (textBehaviour) Dbl(n *Node, e *InputEvent) int           { return textDbl(n, e) }
func (textBehaviour) Drag(n *Node, e *InputEvent) int          { return textDrag(n, e) }
func (textBehaviour) Key(n *Node, e *InputEvent) int           { return textKey(n, e) }
func (textBehaviour) CursorAt(n *Node, x, y int) int           { return textCursorAt(n, x, y) }
func (textBehaviour) FinishEdit(n *Node, confirm bool)         { textFinish(n, confirm) }
func (textBehaviour) ToText(n *Node) (string, bool)            { return textToText(n) }
func (textBehaviour) FromText(n *Node, s string) bool          { return textFromText(n, s) }
func (textBehaviour) Reset(n *Node)                            { textReset(n) }
func (textBehaviour) Activate(n *Node)                         { textActivate(n) }

// searchBehaviour is the search field class.
type searchBehaviour struct{ textBehaviour }

func (searchBehaviour) ClassName() string { return "search" }
func (searchBehaviour) Init(n *Node)      { searchInit(n) }

// hotkeyBehaviour is the key capture class.
type hotkeyBehaviour struct{}

func (hotkeyBehaviour) ClassName() string { return "hotkey" }
func (hotkeyBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.hotkeyMeasure(n)
}
func (hotkeyBehaviour) Draw(rd *Renderer, n *Node)       { rd.hotkeyDraw(n) }
func (hotkeyBehaviour) Press(n *Node, e *InputEvent) int { return hotkeyPress(n, e) }
func (hotkeyBehaviour) Key(n *Node, e *InputEvent) int   { return hotkeyKey(n, e) }
func (hotkeyBehaviour) FinishEdit(n *Node, confirm bool) { hotkeyFinish(n, confirm) }
func (hotkeyBehaviour) ToText(n *Node) (string, bool)    { return textToText(n) }
func (hotkeyBehaviour) FromText(n *Node, s string) bool  { return textFromText(n, s) }
func (hotkeyBehaviour) Reset(n *Node)                    { textReset(n) }
func (hotkeyBehaviour) Activate(n *Node)                 { hotkeyActivate(n) }

var (
	textClass = NewClass(textBehaviour{}, ClassMeta{
		A11yRole: RoleTextInput, Flags: ClsInteractive | ClsValue | ClsDrags,
		Cursor: CursorText,
	})
	searchClass = NewClass(searchBehaviour{}, ClassMeta{
		A11yRole: RoleSearchInput, Flags: ClsInteractive | ClsValue | ClsDrags,
		Cursor: CursorText,
	})
	hotkeyClass = NewClass(hotkeyBehaviour{}, ClassMeta{
		A11yRole: RoleTextInput, Flags: ClsInteractive | ClsValue,
	})
)

func init() {
	RegisterClass(textClass)
	RegisterClass(searchClass)
	RegisterClass(hotkeyClass)
}
