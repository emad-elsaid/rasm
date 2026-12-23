// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/internal/scalar"

// ColorField owns a selectable color or vector.
type ColorField struct {
	ChangeHook
	component
	Color [4]float32
}

// SetColor sets the widget's RGBA color.
func (v *ColorField) SetColor(c [4]float32) {
	n := v.owner
	if n.Meta.Flags&ClsUnclamped == 0 {
		for i := range c {
			c[i] = scalar.ClampF(c[i], 0, 1)
		}
	}

	v.Color = c

	n.Invalidate()
}

// SetValueColor clamps RGBA and notifies listeners on change.
func (v *ColorField) SetValueColor(c Color) {
	n := v.owner

	for i := range c {
		c[i] = scalar.ClampF(c[i], 0, 1)
	}

	if v.Color == c {
		return
	}

	recordUndoImpl(n, 2)

	v.Color = c

	Changed(n)
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (v *ColorField) ColorValue() Color {
	return v.Color
}

func (v *ColorField) attachTo(n *Base) {
	v.owner = n
	if v.Color == [4]float32{} {
		v.Color[3] = 1
	}
}
