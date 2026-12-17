// SPDX-License-Identifier: GPL-3.0-or-later

// Package vectorfield groups linked numeric axes in a column.
package vectorfield

import (
	"math"
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

// VectorField groups linked numeric axes under an optional label.
type VectorField struct {
	column.Column
	fields   []*number.Number
	onChange func([]float64)
}

// New builds linked axis fields under an optional label.
func New(title string, value []float64, o Opt) *VectorField {
	axes := []rune(o.Axes)
	if len(axes) == 0 {
		axes = []rune("XYZW") // upstream's default; Go cannot tell "" from omitted
	}

	w := &VectorField{fields: make([]*number.Number, len(value)), onChange: o.OnChange}
	kit.InitBase(w, &w.StackLayout)
	w.SetSpacing(max(int(math.RoundToEven(float64(kit.Unit())*0.1)), 1))
	if title != "" {
		w.Add(label.New(title, label.Opt{}))
	}

	block := column.New(column.Opt{Align: true})

	for i, v := range value {
		name := strconv.Itoa(i)
		if i < len(axes) {
			name = string(axes[i])
		}
		field := number.New(name, v, number.Opt{
			Opt: o.Opt, Min: o.Min, Max: o.Max, Step: o.Step,
			Precision: o.Precision, Integer: o.Integer, Default: o.Default,
			Suffix: o.Suffix,
		})
		w.fields[i] = field
		block.Add(field)
	}
	number.LinkFields(w.fields)

	for _, field := range w.fields {
		if w.onChange != nil {
			kit.On(field, kit.Handlers{Change: func(kit.Widget) { w.notify() }})
		}
	}
	w.Add(block)

	return w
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
