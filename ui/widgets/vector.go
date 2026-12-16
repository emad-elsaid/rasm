// VectorField and its value accessors: the structural containers live in
// ui/core, the widget-backed vector fields stay here.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"math"
	"strconv"

	core "github.com/emad-elsaid/bui-go/ui/core"

	"github.com/emad-elsaid/bui-go/kit"
)

// VectorOpts is VectorField.
type VectorOpts struct {
	core.Opts
	Axes      string // per-field labels; "" uses upstream's "XYZW"
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64 // each field's reset value
	Suffix    string
	OnChange  func(value []float64)
}

// VectorValue is upstream's VectorField.value.
func VectorValue(n *kit.Node) []float64 {
	fields := vectorFields(n)
	out := make([]float64, len(fields))
	for i, f := range fields {
		out[i] = f.Value
	}
	return out
}

// SetVectorValue is upstream's value setter (notifying): one number field
// per axis, then the VectorField's OnChange.
func SetVectorValue(n *kit.Node, value []float64) {
	SetVectorValueSilent(n, value)
	if s := leafOf(n); s != nil && s.vectorNotify != nil {
		s.vectorNotify()
	}
}

// SetVectorValueSilent writes the fields without notifying.
func SetVectorValueSilent(n *kit.Node, value []float64) {
	fields := vectorFields(n)
	for i, f := range fields {
		if i < len(value) {
			f.SetValueInitial(value[i])
		}
	}
}

// vectorFields finds VectorField's number children.
func vectorFields(n *kit.Node) []*kit.Node {
	if n == nil || len(n.Kids) == 0 {
		return nil
	}
	block := n.Kids[len(n.Kids)-1]
	if block == nil {
		return nil
	}
	return block.Kids
}

// ResetValue is ValueComponent.reset: the class's reset action.
func ResetValue(n *kit.Node) {
	if n != nil {
		if resetter, ok := n.Widget.(kit.Resetter); ok {
			resetter.Reset()
		}
	}
}

// VectorField is a label over aligned number fields (X/Y/Z). Alt-drag
// edits every field together, as the kit's linked fields. The common
// options apply to every axis field, as each axis gets the same number options.
func VectorField(label string, value []float64, o VectorOpts) *kit.Node {
	axes := []rune(o.Axes)
	if len(axes) == 0 {
		axes = []rune("XYZW") // upstream's default; Go cannot tell "" from omitted
	}
	fields := make([]*kit.Node, len(value))
	for i, v := range value {
		name := strconv.Itoa(i)
		if i < len(axes) {
			name = string(axes[i])
		}
		fields[i] = numberNode(number.NewNumber, name, v, NumberOpts{
			Opts: o.Opts, Min: o.Min, Max: o.Max, Step: o.Step,
			Precision: o.Precision, Integer: o.Integer, Default: o.Default,
			Suffix: o.Suffix,
		})
	}
	block := core.ColumnWith(core.StackOpts{Align: true}, fields...)
	if len(fields) > 0 {
		linkFields(fields)
	}
	children := make([]*kit.Node, 0, 2)
	if label != "" {
		children = append(children, Label(label, LabelOpts{}))
	}
	children = append(children, block)
	spacing := int(math.RoundToEven(float64(kit.Unit()) * 0.1))
	if spacing < 1 {
		spacing = 1
	}
	out := core.ColumnWith(core.StackOpts{Spacing: &spacing}, children...)
	if o.OnChange != nil {
		cb := o.OnChange
		read := func(*kit.Node) {
			vals := make([]float64, len(fields))
			for i, f := range fields {
				vals[i] = f.Value
			}
			cb(vals)
		}
		for _, f := range fields {
			core.On(f, core.Handlers{Change: read})
		}
		setLeaf(out, &leafState{vectorNotify: func() { read(out) }})
	}
	return out
}

// linkFields is BK_link_fields: every field links to the others and the
// parent block is marked as a vector.
func linkFields(fields []*kit.Node) {
	for i, f := range fields {
		f.Linked = make([]*kit.Node, 0, len(fields)-1)
		for j, other := range fields {
			if j != i {
				f.Linked = append(f.Linked, other)
			}
		}
		f.LinkedStart = make([]float64, len(f.Linked))
	}
	if parent := fields[0].Parent; parent != nil {
		parent.Flags |= kit.NFVector
	}
}
