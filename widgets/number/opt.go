// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"maps"

	"github.com/emad-elsaid/rasm"
)

// Opt configures bounds, formatting and change notifications for a number field.
type Opt struct {
	rasm.Opt
	Tooltip      rasm.Widget
	Min, Max     *float64
	Step         *float64
	Precision    *int
	Integer      bool
	Default      *float64
	Suffix       string
	Units        map[string]float64 // Input suffixes mapped to multipliers in the displayed unit.
	OnChange     func(value float64)
	OnScrubStart func() func() // Returns an optional rollback for state outside the numeric field.
}

// Configure applies the initial value and options to an initialized field or slider.
func (o Opt) Configure(n *Field, label string, value float64) {
	owner := n.NumericRange.OwnerBase()
	o.Apply(owner.Widget)

	n.units = maps.Clone(o.Units)
	n.onScrubStart = o.OnScrubStart

	if o.Integer {
		n.SetInteger(true)
	}

	if o.Min != nil {
		n.SetMin(*o.Min)
	}

	if o.Max != nil {
		n.SetMax(*o.Max)
	}

	step, precision := 0.1, 3
	if o.Integer {
		step, precision = 1, 0
	}

	if o.Step != nil {
		step = *o.Step
	}

	n.SetStep(step)

	if o.Precision != nil {
		precision = *o.Precision
	}

	n.SetPrecision(precision)

	if o.Suffix != "" {
		n.SetSuffix(o.Suffix)
	}

	if label != "" {
		n.SetLabel(label)
	}

	n.SetValueInitial(value)

	def := value
	if o.Default != nil {
		def = *o.Default
	}

	n.SetDefault(def)

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(owner.Widget, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Value) }})
	}
}
