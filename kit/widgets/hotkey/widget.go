// SPDX-License-Identifier: GPL-3.0-or-later

// Package hotkey captures keyboard shortcuts as display labels.
package hotkey

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/textfield"
)

// Hotkey captures a key combination as a display label.
type Hotkey struct {
	textfield.Field
	capturing bool
}

// New creates a shortcut field that begins capture on click.
func New(label, value string, o Opt) *Hotkey {
	w := &Hotkey{}
	kit.InitBase(w, &w.LabelText, &w.TextInput)
	textfield.Configure(&w.Field, label, value, textfield.Options(o))

	return w
}

// HotkeyCapturing reports whether the field is listening for a key combination.
func HotkeyCapturing(n *Hotkey) bool {
	return n != nil && n.capturing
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

// WidgetInfo identifies a key capture field with IME disabled.
func (*Hotkey) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "hotkey",
		A11yRole: kit.RoleTextInput,
		Flags:    kit.ClsInteractive | kit.ClsValue,
		Caps:     kit.CapNoIme,
	}
}
