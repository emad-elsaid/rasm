// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LabelValue returns the label beside the control.
func (v *LabelText) LabelValue() string {
	return v.Label
}

// SetLabel changes the widget label and requests layout.
func (v *LabelText) SetLabel(s string) {
	n := v.owner
	n.Stale()

	v.Label = s

	n.Relayout()
	n.Invalidate()
}

// LabelText supplies a label beside a control's value.
type LabelText struct {
	component
	Label string
}
