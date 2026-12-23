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
	Spacing, Padding           int
	spacingUnits, paddingUnits float32
}

// Gap resolves the spacing override or uses the container's default gap.
func (s *StackLayout) Gap(rd *Renderer, fallback float32) float32 {
	if s.Align {
		return 0
	}

	if s.Spacing >= 0 {
		return float32(s.Spacing)
	}

	if s.spacingUnits > 0 {
		return s.spacingUnits * rd.LayoutUnit()
	}

	return fallback
}

// Inset resolves the stack padding at the current layout scale.
func (s *StackLayout) Inset(rd *Renderer) float32 {
	if s.Padding < 0 {
		return s.paddingUnits * rd.LayoutUnit()
	}

	return float32(s.Padding)
}

// SetPaddingUnits sizes the inset in layout units until SetPadding overrides it.
func (s *StackLayout) SetPaddingUnits(units float32) {
	s.paddingUnits = units
	s.SetPadding(-1)
}

// SetSpacingUnits sizes the gap in layout units until SetSpacing overrides it.
func (s *StackLayout) SetSpacingUnits(units float32) {
	if units == 0 {
		s.SetSpacing(0)

		return
	}

	s.spacingUnits = units
	s.SetSpacing(-1)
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

	n.Relayout()
}

// SetPadding sets the inset around children in pixels.
func (v *StackLayout) SetPadding(px int) {
	n := v.owner
	n.Stale()

	v.Padding = px

	n.Relayout()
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
