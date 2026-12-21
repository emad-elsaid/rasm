// SPDX-License-Identifier: GPL-3.0-or-later

// Package textfield shares value editing and initialization across single-line fields.
package textfield

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Field stores the label and editable value of a single-line field.
type Field struct {
	rasm.Base
	rasm.LabelText
	rasm.TextInput
}

// ToText returns the stored value without masking.
func (w *Field) ToText() (string, bool) {
	return w.Text, true
}

// FromText records undo and notifies listeners when the value changes.
func (w *Field) FromText(s string) bool {
	if w.Text != s {
		rasm.RecordUndo(w, rasm.UndoText)

		w.Text = s
		rasm.Changed(w)
	}

	return true
}

// Reset clears the stored value through the normal edit path.
func (w *Field) Reset() {
	w.FromText("")
}

// Options holds single-line input settings.
type Options struct {
	rasm.Opt
	Placeholder string
	Icon        *icons.Icon
	Live        bool
	OnChange    func(value string)
}

// Configure applies common options after the outer widget has been initialized.
func Configure(n *Field, label, value string, o Options) {
	o.Apply(n.Widget)

	if label != "" {
		n.SetLabel(label)
	}

	n.SetTextValue(value)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Text) }})
	}
}
