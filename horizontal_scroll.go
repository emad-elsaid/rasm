// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// HorizontalScroll stores a horizontal offset in pixels.
type HorizontalScroll struct {
	component
	ScrollX int
}

// SetScrollX sets the horizontal scroll offset in pixels.
func (v *HorizontalScroll) SetScrollX(px int) {
	n := v.owner
	n.Stale()

	v.ScrollX = px

	n.Relayout()
	n.Invalidate()
}
