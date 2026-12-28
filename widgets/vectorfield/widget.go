// SPDX-License-Identifier: GPL-3.0-or-later

// Package vectorfield groups linked numeric axes in a column.
package vectorfield

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// VectorField groups linked numeric axes under an optional label.
type VectorField struct {
	rasm.Base
	layout   flex.Layout
	fields   []*number.Number
	onChange func([]float64)
}

// New builds linked axis fields under an optional label.
func New(title string, value []float64, o Opt) *VectorField {
	axes := []rune(o.Axes)
	if len(axes) == 0 {
		axes = []rune("XYZW")
	}

	w := &VectorField{fields: make([]*number.Number, len(value)), onChange: o.OnChange}
	w.layout.InitFor(w, flex.Opt{Direction: flex.Column}, nil)

	if title != "" {
		w.layout.Add(text.New(title, text.Opt{}))
	}

	block := column.New(column.Opt{Align: true})

	for i, v := range value {
		name := strconv.Itoa(i)
		if i < len(axes) {
			name = string(axes[i])
		}

		field := number.New(name, v, number.Opt{
			Opt: o.Opt, Tooltip: o.Tooltip, Min: o.Min, Max: o.Max, Step: o.Step,
			Precision: o.Precision, Integer: o.Integer, Default: o.Default,
			Suffix: o.Suffix,
		})

		w.fields[i] = field
		block.Add(field)
	}

	linked := make([]*number.Field, len(w.fields))
	for i, field := range w.fields {
		linked[i] = &field.Field
	}

	number.LinkFields(linked)

	for _, field := range w.fields {
		if w.onChange != nil {
			rasm.On(field, rasm.Handlers{Change: func(rasm.Widget) { w.notify() }})
		}
	}

	w.layout.Add(block)

	return w
}

// SetTooltip updates the hint on every axis.
func (w *VectorField) SetTooltip(content rasm.Widget) {
	for _, field := range w.fields {
		field.SetTooltip(content)
	}
}

// Measure returns the preferred size of the controls.
func (w *VectorField) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *VectorField) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *VectorField) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the vectorfield composite.
func (*VectorField) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "vectorfield"}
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
	for i, v := range value {
		if i >= len(w.fields) {
			break
		}

		w.fields[i].SetValueInitial(v)
	}
}

// Key handles copy and paste for linked vector components.
func (w *VectorField) Key(e *input.Event) int {
	const mods = input.Ctrl | input.Alt

	if e.Mods&mods != mods || len(w.fields) == 0 {
		return 0
	}

	ctx := w.Ctx()
	if ctx == nil {
		return 0
	}

	for _, field := range w.fields {
		if !field.Enabled() || !field.Visible() {
			return 0
		}
	}

	switch {
	case input.KeysymIs(e.Keysym, "c"):
		parts := make([]string, len(w.fields))
		for i, field := range w.fields {
			parts[i] = strconv.FormatFloat(field.Value, 'g', -1, 64)
		}

		ctx.Clipboard.Set("[" + strings.Join(parts, ", ") + "]")
	case input.KeysymIs(e.Keysym, "v"):
		vals := parseVector(ctx.Clipboard.Get(), len(w.fields))
		if len(vals) != len(w.fields) {
			return 1
		}

		for i, field := range w.fields {
			if field.ClampValue(vals[i]) != field.Value {
				rasm.RecordUndo(w, rasm.UndoNumbers)
				w.SetValues(vals)

				break
			}
		}
	default:
		return 0
	}

	return 1
}

func (w *VectorField) notify() {
	if w.onChange != nil {
		w.onChange(w.Values())
	}
}

// parseVector rejects extra components rather than pasting a partial vector.
func parseVector(s string, count int) []float64 {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") ||
		strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}

	out := make([]float64, 0, count)

	for part := range strings.FieldsFuncSeq(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		if len(out) == count {
			return nil
		}

		unsigned := strings.TrimLeft(part, "+-")
		hex := strings.HasPrefix(unsigned, "0x") || strings.HasPrefix(unsigned, "0X")

		if hex && !strings.ContainsAny(part, "pP") {
			part += "p0"
		}

		v, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}

		out = append(out, v)
	}

	return out
}
