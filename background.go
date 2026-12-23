// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// BackgroundColor returns the background fill.
func (v *Background) BackgroundColor() [4]float32 {
	return v.BG
}

// SetBG sets the background RGBA color.
func (v *Background) SetBG(c [4]float32) {
	n := v.owner

	v.BG = c
	v.HasBG = c[3] > 0

	n.Invalidate()
}

// Background supplies an optional fill behind a widget's content.
type Background struct {
	HasBG bool
	component
	BG [4]float32
}
