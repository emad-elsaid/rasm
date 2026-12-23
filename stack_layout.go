// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
)

// StackState shares layout settings with row and column algorithms.
func (v *StackLayout) StackState() *StackLayout {
	return v
}

// StackLayout controls child gaps and container insets.
type StackLayout struct {
	Align bool
	component
	Spacing, Padding int
}

// Gap returns the gap in pixels, using theme spacing unless overridden.
func (s *StackLayout) Gap(row bool) int {
	if s.Align {
		return 0
	}

	if s.Spacing >= 0 {
		return s.Spacing
	}

	rd := RendererOf(s.owner)
	if row || s.owner.Has(CapSplit) {
		return rd.SpaceX()
	}

	return rd.SpaceY()
}

// JoinCorners rounds only the exposed ends of an aligned stack.
func (s *StackLayout) JoinCorners(i, count, first, last int) int {
	if !s.Align || count == 1 {
		return s.owner.Corners
	}

	c := 0
	if i == 0 {
		c |= first
	}

	if i == count-1 {
		c |= last
	}

	return c & s.owner.Corners
}

// SetSpacing sets the gap between children in pixels.
func (v *StackLayout) SetSpacing(px int) {
	n := v.owner
	n.Stale()

	v.Spacing = px

	Relayout(n)
}

// SetPadding sets the inset around children in pixels.
func (v *StackLayout) SetPadding(px int) {
	n := v.owner
	n.Stale()

	v.Padding = px

	Relayout(n)
}

// SetAlign joins adjacent controls into an aligned group.
func (v *StackLayout) SetAlign(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Align, on, true)
}

func (v *StackLayout) attachTo(n *Base) {
	v.owner = n
	v.Spacing = cmp.Or(v.Spacing, -1)
}
