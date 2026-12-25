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

// Width returns the caption's advance at the current font size.
func (v *Caption) Width(rd *Renderer, bold bool) float32 {
	return rd.TextWidth(v.Text, bold)
}

// DrawAt paints the caption at a baseline without padding or fitting.
func (v *Caption) DrawAt(rd *Renderer, x, baseline float32, ink [4]uint8, bold bool) {
	DrawTextAt(rd, x, baseline, v.Text, ink, bold)
}
