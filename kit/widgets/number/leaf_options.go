// SPDX-License-Identifier: GPL-3.0-or-later

package number

import "github.com/emad-elsaid/bui-go/kit"

// EvalNumber evaluates a finite Blender-style number expression.
func EvalNumber(text string) (float64, bool) {
	return kit.EvalNumber(text)
}

// NumberOpts configures NumberField and NumberSlider.
type NumberOpts struct {
	kit.Opts
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64
	Suffix    string
	OnChange  func(value float64)
}

// NewNumberField creates a scrubbable number field.
func NewNumberField(label string, value float64, options ...NumberOpts) *Number {
	o := kit.OneOption(options)

	n := NewNumber()
	n.configure(label, value, o)

	return n
}

// NewInt creates an integer field with step 1 and precision 0 by default.
func NewInt(label string, value int, options ...NumberOpts) *Number {
	o := kit.OneOption(options)
	o.Integer = true

	return NewNumberField(label, float64(value), o)
}

// NewNum infers integer mode from the type of value.
func NewNum[T int | float64](label string, value T, options ...NumberOpts) *Number {
	o := kit.OneOption(options)
	if _, ok := any(value).(int); ok {
		o.Integer = true
	}

	return NewNumberField(label, float64(value), o)
}

// NewNumberSlider creates a number field that fills with its value.
func NewNumberSlider(label string, value float64, options ...NumberOpts) *Slider {
	o := kit.OneOption(options)
	lo, hi := 0.0, 1.0
	if o.Min != nil {
		lo = *o.Min
	}
	if o.Max != nil {
		hi = *o.Max
	}
	o.Min, o.Max = &lo, &hi

	n := NewSlider()
	n.configure(label, value, o)

	return n
}

func (n *Number) configure(label string, value float64, o NumberOpts) {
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
