// SPDX-License-Identifier: GPL-3.0-or-later

// Package textinput shares single-line values and edit sessions across controls.
package textinput

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/text"
	static "github.com/emad-elsaid/rasm/widgets/text"
)

// Field stores the label and editable value of a single-line field.
type Field struct {
	caption static.Text
	Label   string
	rasm.ChangeHook
	rasm.Binding
	Text string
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

// LabelValue returns the control's label.
func (w *Field) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *Field) SetLabel(s string) {
	w.Label = s

	w.OwnerBase().Relayout()
	w.OwnerBase().Invalidate()
}

// DisplayText returns the current contents of a single-line field.
func (v *Field) DisplayText() string {
	return v.Text
}

// SetValueString sets the string value and notifies listeners on change.
func (v *Field) SetValueString(s string) {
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
func (v *Field) SetTextValue(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Text = s
	v.followEdit()
	n.Invalidate()
}

// TextValue returns the string value or an empty string if unavailable.
func (v *Field) TextValue() string {
	return v.Text
}

// HideValue clears the caption while the editor paints the active buffer.
func (n *Field) HideValue() {
	n.caption.Clear()
}

func (v *Field) followEdit() {
	if c, ok := v.OwnerBase().Widget.(interface{ ActiveEdit() *text.Editor }); ok {
		if edit := c.ActiveEdit(); edit != nil {
			edit.Reset(v.Text)
		}
	}
}
