// SPDX-License-Identifier: GPL-3.0-or-later

// Package vectorfield groups linked numeric axes in a column.
package vectorfield

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// VectorField groups linked numeric axes under an optional label.
type VectorField struct {
	rasm.Base
	Title    text.Text
	Fields   []number.Number // Keep the length, order and addresses fixed after Init.
	OnChange func([]float64)
	layout   flex.Layout
}

// Init links the supplied fields and labels unnamed axes X, Y, Z, W, then by index.
func (w *VectorField) Init() {
	if w.Widget() != nil {
		return
	}

	const axes = "XYZW"

	w.layout = flex.Layout{Direction: flex.Column, Align: true, Resolve: w.axisItem}

	w.layout.Bind(w, nil)

	changed := rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) { w.notify() }}
	linked := make([]*number.Field, len(w.Fields))

	for i := range w.Fields {
		field := &w.Fields[i]
		if field.Label == "" {
			if i < len(axes) {
				field.Label = axes[i : i+1]
			} else {
				field.Label = strconv.Itoa(i)
			}
		}

		rasm.On(field, changed)

		linked[i] = &field.Field
	}

	number.LinkFields(linked)

	if w.Disabled {
		w.SetEnabled(false)
	}

	if w.Hidden {
		w.SetVisible(false)
	}

	if w.Events {
		w.SetEvents(true)
	}

	if w.ViewEvents {
		w.SetViewEvents(true)
	}
}

// ChildCount includes the title even when it has no text.
func (w *VectorField) ChildCount() int {
	return 1 + len(w.Fields)
}

// Child returns the inline title or an axis, or nil outside the column.
func (w *VectorField) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.Title
	}

	if i > 0 && i <= len(w.Fields) {
		return &w.Fields[i-1]
	}

	return nil
}

// ChildState suppresses the emboss between adjacent axes.
func (w *VectorField) ChildState(child *rasm.Base) int {
	if child != &w.Title.Base && child.Corners&(rasm.CnrBL|rasm.CnrBR) == 0 {
		return rasm.STAlignDown
	}

	return 0
}

// SetEnabled toggles interaction on every axis.
func (w *VectorField) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for i := range w.Fields {
		w.Fields[i].SetEnabled(on)
	}
}

// SetVisible hides the axes with their owner without changing per-axis visibility.
func (w *VectorField) SetVisible(on bool) {
	w.Base.SetVisible(on)

	for i := range w.Fields {
		w.Fields[i].SetLayoutHidden(!on)
	}
}

// SetEvents toggles raw input and configuration events for the vector and its axes.
func (w *VectorField) SetEvents(on bool) {
	w.Base.SetEvents(on)

	for i := range w.Fields {
		w.Fields[i].SetEvents(on)
	}
}

// SetViewEvents toggles visible-range notifications for the vector and its axes.
func (w *VectorField) SetViewEvents(on bool) {
	w.Base.SetViewEvents(on)

	for i := range w.Fields {
		w.Fields[i].SetViewEvents(on)
	}
}

// SetTooltip updates the hint on every axis.
func (w *VectorField) SetTooltip(content rasm.Widget) {
	for i := range w.Fields {
		w.Fields[i].SetTooltip(content)
	}
}

// Measure returns the preferred size of the controls.
func (w *VectorField) Measure(rd *rasm.Renderer) (width, height float32) {
	w.Title.SetLayoutHidden(w.Title.Text == "")

	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *VectorField) Arrange(rd *rasm.Renderer) {
	w.Title.SetLayoutHidden(w.Title.Text == "")
	w.layout.Arrange(rd)

	if !w.Title.Visible() {
		return
	}

	w.Title.Corners = w.Corners

	for i := range w.Fields {
		if w.Fields[i].Visible() {
			w.Fields[i].Corners |= w.Corners & (rasm.CnrTL | rasm.CnrTR)

			return
		}
	}
}

// WidgetInfo identifies the vectorfield composite.
func (*VectorField) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "vectorfield"}
}

// Values returns a snapshot in axis order.
func (w *VectorField) Values() []float64 {
	out := make([]float64, len(w.Fields))
	for i := range w.Fields {
		out[i] = w.Fields[i].Value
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
		if i >= len(w.Fields) {
			break
		}

		w.Fields[i].SetValueInitial(v)
	}
}

// Key handles copy and paste for linked vector components.
func (w *VectorField) Key(e *input.Event) int {
	const mods = input.Ctrl | input.Alt

	if e.Mods&mods != mods || len(w.Fields) == 0 {
		return 0
	}

	ctx := w.Ctx()
	if ctx == nil {
		return 0
	}

	for i := range w.Fields {
		field := &w.Fields[i]
		if !field.Enabled() || !field.Visible() {
			return 0
		}
	}

	switch {
	case input.KeysymIs(e.Keysym, "c"):
		parts := make([]string, len(w.Fields))
		for i := range w.Fields {
			parts[i] = strconv.FormatFloat(w.Fields[i].Value, 'g', -1, 64)
		}

		ctx.Clipboard.Set("[" + strings.Join(parts, ", ") + "]")
	case input.KeysymIs(e.Keysym, "v"):
		vals := parseVector(ctx.Clipboard.Get(), len(w.Fields))
		if len(vals) != len(w.Fields) {
			return 1
		}

		for i := range w.Fields {
			field := &w.Fields[i]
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

func (w *VectorField) axisItem(rd *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
	if child == &w.Title.Base {
		item.Margin.Bottom = rd.SpaceY()
	}

	return item
}

func (w *VectorField) notify() {
	if w.OnChange != nil {
		w.OnChange(w.Values())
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
