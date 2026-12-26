// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// ColorField owns a selectable color or vector.
type ColorField struct {
	rasm.ChangeHook
	rasm.Binding
	Color     [4]float32
	Unclamped bool
}

// SetColor sets the widget's RGBA color.
func (v *ColorField) SetColor(c [4]float32) {
	n := v.OwnerBase()
	if !v.Unclamped {
		for i := range c {
			c[i] = scalar.ClampF(c[i], 0, 1)
		}
	}

	v.Color = c

	n.Invalidate()
}

// SetValueColor clamps RGBA and notifies listeners on change.
func (v *ColorField) SetValueColor(c rasm.Color) {
	n := v.OwnerBase()

	for i := range c {
		c[i] = scalar.ClampF(c[i], 0, 1)
	}

	if v.Color == c {
		return
	}

	rasm.RecordUndo(n, rasm.UndoColor)

	v.Color = c

	rasm.Changed(n)
}

// ColorValue returns the widget's RGBA color or zero if unavailable.
func (v *ColorField) ColorValue() rasm.Color {
	return v.Color
}

// AttachTo initializes the component when its owner is constructed.
func (v *ColorField) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	if v.Color == [4]float32{} {
		v.Color[3] = 1
	}
}
