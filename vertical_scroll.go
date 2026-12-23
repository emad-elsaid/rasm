// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// VerticalScroll stores the vertical position in the widget's own units.
type VerticalScroll struct {
	component
	Scroll int
}

// SetScroll sets the vertical scroll offset in pixels.
func (v *VerticalScroll) SetScroll(px int) {
	n := v.owner
	n.Stale()

	v.Scroll = px

	n.Relayout()
	n.Invalidate()
}

// ScrollPos returns the vertical scroll offset in pixels.
func (v *VerticalScroll) ScrollPos() int {
	return v.Scroll
}
