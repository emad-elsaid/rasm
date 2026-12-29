// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "math"

// Constraints describe the inclusive range of pixel sizes a parent accepts.
type Constraints struct {
	MinWidth, MaxWidth   float32
	MinHeight, MaxHeight float32
}

// Unbounded permits a child to use its preferred extent along an axis.
const Unbounded = math.MaxFloat32

// Tight fixes both axes to the supplied pixel size.
func Tight(width, height float32) Constraints {
	return Constraints{width, width, height, height}
}

// Clamp fits a preferred size into the permitted range.
func (c Constraints) Clamp(width, height float32) (w, h float32) {
	return max(c.MinWidth, min(width, c.MaxWidth)), max(c.MinHeight, min(height, c.MaxHeight))
}

// Loose lets a child choose its size within a proposed width, or without a limit for zero.
func Loose(width float32) Constraints {
	if width <= 0 {
		width = Unbounded
	}

	return Constraints{MaxWidth: width, MaxHeight: Unbounded}
}
