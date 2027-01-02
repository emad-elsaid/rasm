// SPDX-License-Identifier: GPL-3.0-or-later

// Package hotkey captures keyboard shortcuts as display labels.
package hotkey

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Hotkey captures a key combination as a display label.
type Hotkey struct {
	rasm.Base
	tooltip.Support
	rasm.ChangeHook

	OnChange    func(string)
	caption     text.Text
	Label, Text string
	capturing   bool
	Placeholder string
}

// Init binds the hotkey at its final address.
func (w *Hotkey) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()

	w.caption.Align = rasm.AlignCenter
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Text)
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*Hotkey) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Hotkey) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// LabelValue returns the control's label.
func (w *Hotkey) LabelValue() string {
	return w.Label
}

// SetLabel updates the control's label.
func (w *Hotkey) SetLabel(label string) {
	w.Label = label
	w.Relayout()
	w.Invalidate()
}

// TextValue returns the current shortcut.
func (w *Hotkey) TextValue() string {
	return w.Text
}

// SetTextValue updates the shortcut silently.
func (w *Hotkey) SetTextValue(value string) {
	w.Text = value
	w.Relayout()
	w.Invalidate()
}

// SetValueString records the new shortcut and notifies listeners on change.
func (w *Hotkey) SetValueString(value string) {
	if w.Text != value {
		rasm.RecordUndo(w, rasm.UndoText)
		w.SetTextValue(value)
		rasm.Changed(w)
	}
}

// ToText returns the shortcut for copying.
func (w *Hotkey) ToText() (string, bool) {
	return w.Text, true
}

// FromText updates the shortcut from a pasted or captured key.
func (w *Hotkey) FromText(value string) bool {
	w.SetValueString(strings.TrimSpace(value))

	return true
}

// Reset removes the shortcut.
func (w *Hotkey) Reset() {
	w.SetValueString("")
}

// Capturing reports whether the field is listening for a key combination.
func Capturing(n *Hotkey) bool {
	return n != nil && n.capturing
}

// keyLabel formats a shortcut such as "Ctrl Shift A".
func keyLabel(e *input.Event) string {
	var b strings.Builder

	if e.Ctrl() {
		b.WriteString("Ctrl ")
	}

	if e.Alt() {
		b.WriteString("Alt ")
	}

	if e.Shift() {
		b.WriteString("Shift ")
	}

	switch {
	case input.KeysymIs(e.Keysym, "space"):
		return b.String() + "Spacebar"
	case input.KeysymIs(e.Keysym, "Return"):
		return b.String() + "Return"
	case input.KeysymIs(e.Keysym, "Escape"):
		return b.String() + "Esc"
	case input.KeysymIs(e.Keysym, "BackSpace"):
		return b.String() + "Backspace"
	case input.KeysymIs(e.Keysym, "Delete"):
		return b.String() + "Delete"
	case input.KeysymIs(e.Keysym, "Tab"):
		return b.String() + "Tab"
	case input.KeysymIs(e.Keysym, "Prior"):
		return b.String() + "Page Up"
	case input.KeysymIs(e.Keysym, "Next"):
		return b.String() + "Page Down"
	}

	k := e.Keysym
	if len(k) == 1 && k[0] >= 'a' && k[0] <= 'z' {
		k = string(k[0] - 'a' + 'A')
	}

	k = strings.ReplaceAll(k, "_", " ")

	return b.String() + k
}

func isModifier(ks string) bool {
	mods := []string{
		"Shift_L", "Shift_R", "Control_L", "Control_R", "Alt_L", "Alt_R",
		"Meta_L", "Meta_R", "Super_L", "Super_R", "Caps_Lock", "Win_L", "Win_R",
	}
	for _, m := range mods {
		if input.KeysymIs(ks, m) {
			return true
		}
	}

	return false
}

// Activate takes focus and starts listening for a shortcut.
func (w *Hotkey) Activate() {
	if ctx := w.Ctx(); ctx != nil && !ctx.TakeFocus(w) {
		return
	}

	w.capturing = true
	w.Relayout()
	w.Invalidate()
}

// Press starts shortcut capture if it is not already active.
func (w *Hotkey) Press(e *input.Event) int {
	if !w.capturing {
		w.Activate()
	}

	return 1
}

// FinishEdit stops capture without changing the stored shortcut.
func (w *Hotkey) FinishEdit(bool) {
	w.capturing = false
	w.Relayout()
	w.Invalidate()
}

// Key records a shortcut or cancels capture on Escape.
func (w *Hotkey) Key(e *input.Event) int {
	if !w.capturing {
		if rasm.ValueKey(w, e) {
			return 1
		}

		return 0
	}

	if isModifier(e.Keysym) {
		return 1
	}

	if ctx := w.Ctx(); ctx != nil && ctx.Focus == &w.Base {
		ctx.EndEdit(false)
	} else {
		w.FinishEdit(false)
	}

	if !input.KeysymIs(e.Keysym, "Escape") {
		w.FromText(keyLabel(e))
	}

	return 1
}

// Layout reserves a minimum width and fits the displayed shortcut.
func (w *Hotkey) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	measured, lineHeight := w.caption.LineSize(rd, w.displayText())
	pad := rd.LayoutPad()

	width = max(6*rd.LayoutUnit(), measured+2*pad)
	height = max(rd.LayoutUnit(), lineHeight)

	cw, ch := c.Clamp(width, height)

	rasm.Layout(&w.caption, rd, rasm.Tight(max(0, cw-2*pad), ch))
	rd.Position(&w.caption, pad, 0)

	return width, height
}

// DrawTree displays the shortcut or the capture prompt.
func (w *Hotkey) DrawTree(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	capturing := w.capturing
	st := rasm.StateOf(w)

	if capturing {
		st |= rasm.STSelect
	}

	colors := rd.WidgetState(&rd.Theme.Regular, st)
	button.DrawBackground(rd, &colors, r, st, w.Corners)

	w.caption.Paint(rd, rasm.NodeRect(&w.caption), w.displayText(), colors.Text, w.caption.Align, 0)
}

// Metadata identifies a key capture field with IME disabled.
func (*Hotkey) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "hotkey",
		A11yRole: a11y.RoleTextInput,
		Flags:    rasm.FlagInteractive | rasm.FlagBoundedTree,
	}
}

func (w *Hotkey) displayText() string {
	v := "None"

	switch {
	case w.capturing:
		v = "Press a key"
	case w.Text != "":
		v = w.Text
	case w.Placeholder != "":
		v = w.Placeholder
	}

	if w.Label != "" {
		v = w.Label + ": " + v
	}

	return v
}
