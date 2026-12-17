// SPDX-License-Identifier: GPL-3.0-or-later

package number

import (
	"math"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

// VectorOpts configures linked number fields.
type VectorOpts struct {
	kit.Opts
	Axes      string // per-field labels; "" uses upstream's "XYZW"
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64 // each field's reset value
	Suffix    string
	OnChange  func(value []float64)
}

// VectorField groups linked numeric axes under an optional label.
type VectorField struct {
	kit.Column
	fields   []*Number
	onChange func([]float64)
}

// NewVectorField builds linked axis fields under an optional label.
func NewVectorField(label string, value []float64, options ...VectorOpts) *VectorField {
	o := kit.OneOption(options)
	axes := []rune(o.Axes)
	if len(axes) == 0 {
		axes = []rune("XYZW") // upstream's default; Go cannot tell "" from omitted
	}

	w := &VectorField{fields: make([]*Number, len(value)), onChange: o.OnChange}
	kit.InitBase(w, &w.StackLayout)
	w.SetSpacing(max(int(math.RoundToEven(float64(kit.Unit())*0.1)), 1))
	if label != "" {
		w.Add(kit.NewLabel(label))
	}

	block := kit.NewColumnWith(kit.StackOpts{Align: true})

	for i, v := range value {
		name := strconv.Itoa(i)
		if i < len(axes) {
			name = string(axes[i])
		}
		field := NewNumberField(name, v, NumberOpts{
			Opts: o.Opts, Min: o.Min, Max: o.Max, Step: o.Step,
			Precision: o.Precision, Integer: o.Integer, Default: o.Default,
			Suffix: o.Suffix,
		})
		w.fields[i] = field
		block.Add(field)
	}
	LinkFields(w.fields)

	for _, field := range w.fields {
		if w.onChange != nil {
			kit.On(field, kit.Handlers{Change: func(kit.Widget) { w.notify() }})
		}
	}
	w.Add(block)

	return w
}

// LinkFields links Alt-drag peers and enables vector shortcuts on their parent column.
func LinkFields(fields []*Number) {
	for _, field := range fields {
		if field == nil {
			continue
		}
		field.linked = make([]dragField, 0, len(fields)-1)

		for _, peer := range fields {
			if peer != nil && peer != field {
				field.linked = append(field.linked, dragField{node: peer})
			}
		}
		if col := kit.As[*kit.Column](field.Parent); col != nil {
			col.Vector = true
		}
	}
}

// Values returns a snapshot in axis order.
func (w *VectorField) Values() []float64 {
	out := make([]float64, len(w.fields))
	for i, field := range w.fields {
		out[i] = field.Value
	}

	return out
}

// SetValues updates the supplied axes and notifies once.
func (w *VectorField) SetValues(value []float64) {
	w.SetValuesSilent(value)
	w.notify()
}

// SetValuesSilent updates the supplied axes without notifying.
func (w *VectorField) SetValuesSilent(value []float64) {
	for i := range min(len(w.fields), len(value)) {
		w.fields[i].SetValueInitial(value[i])
	}
}

func (w *VectorField) notify() {
	if w.onChange != nil {
		w.onChange(w.Values())
	}
}
