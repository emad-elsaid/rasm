// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// DisplayText returns the visible caption.
func (v *Caption) DisplayText() string {
	return v.Text
}

// SetText replaces the displayed text and requests layout.
func (v *Caption) SetText(s string) {
	n := v.owner
	n.Stale()

	v.Text = s

	n.Relayout()
	n.Invalidate()
}

// Caption stores displayed text on non-editable widgets.
type Caption struct {
	component
	Text string
}
