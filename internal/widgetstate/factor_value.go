// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
)

// FactorAmount returns the size factor.
func (v *FactorValue) FactorAmount() float64 {
	return v.Factor
}

// SetFactor updates the widget's numeric factor.
func (v *FactorValue) SetFactor(f float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Factor = f

	n.Relayout()
	n.Invalidate()
}

// FactorValue supplies the factor property for separators, scrollbars and progress bars.
type FactorValue struct {
	rasm.Binding
	Factor float64
}
