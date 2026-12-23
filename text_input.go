// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// DisplayText returns the current contents of a single-line field.
func (v *TextInput) DisplayText() string {
	return v.Text
}

// SetValueString sets the string value and notifies listeners on change.
func (v *TextInput) SetValueString(s string) {
	n := v.owner
	if v.Text == s {
		return
	}

	recordUndoImpl(n, 1)

	v.Text = s
	v.followEdit()
	n.Stale()
	Changed(n)
}

// SetTextValue replaces the text value without sending a change notification.
func (v *TextInput) SetTextValue(s string) {
	n := v.owner
	n.Stale()

	v.Text = s
	v.followEdit()
	n.Invalidate()
}

// TextValue returns the string value or an empty string if unavailable.
func (v *TextInput) TextValue() string {
	return v.Text
}

func (v *TextInput) followEdit() {
	editor := nodeEditing(v.owner)
	if editor == nil {
		return
	}

	old := editor.Edit
	if old == nil || old.Text == v.Text {
		return
	}

	fresh := NewTextEdit(v.Text, false)

	fresh.Mask = old.Mask
	fresh.Caret = min(old.Caret, fresh.Len)
	fresh.Anchor = -1
	editor.Edit = fresh
}

// TextInput stores an editable single-line text value.
type TextInput struct {
	ChangeHook
	Text string
	component
}
