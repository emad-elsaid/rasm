// SPDX-License-Identifier: GPL-3.0-or-later

package number

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures bounds, formatting and change notifications for a number field.
type Opt struct {
	kit.Opt
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64
	Suffix    string
	OnChange  func(value float64)
}

// Configure applies the initial value and options to an initialized field or slider.
func (o Opt) Configure(n *Number, label string, value float64) {
	o.Apply(n.Widget)
	if o.Integer {
		n.SetInteger(true)
	}
	if o.Min != nil {
		n.SetMin(*o.Min)
	}
	if o.Max != nil {
		n.SetMax(*o.Max)
	}
	step := 0.1
	if o.Integer {
		step = 1
	}
	if o.Step != nil {
		step = *o.Step
	}
	n.SetStep(step)
	precision := 3
	if o.Integer {
		precision = 0
	}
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
		kit.On(n.Widget, kit.Handlers{Change: func(kit.Widget) { cb(n.Value) }})
	}
}
