// SPDX-License-Identifier: GPL-3.0-or-later

// Package propertyinspector edits numeric properties across a selection.
package propertyinspector

import (
	"slices"

	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Field holds one value per selected object and the selection's current keyframe flag.
type Field struct {
	Name   string
	Values []float64
	Keyed  bool
}

// Mixed reports whether the selection has differing values.
func (f Field) Mixed() bool {
	for i, v := range f.Values {
		if i > 0 && v != f.Values[0] {
			return true
		}
	}

	return false
}

type fieldRow struct {
	field  *Field
	name   *text.Text
	editor *number.Number
	key    *decorator.Decorator
	source int
}

// PropertyInspector binds editable rows to a caller-owned slice of fields.
type PropertyInspector struct {
	Fields []Field
	rasm.Base
	layout       flex.Layout
	rows         []fieldRow
	drag, target int
	OnChange     func(int)
}

// Init binds the propertyinspector at its final address.
func (w *PropertyInspector) Init() {
	if w.Widget() != nil {
		return
	}

	w.rows = make([]fieldRow, len(w.Fields))
	w.drag, w.target = -1, -1
	w.layout = flex.Layout{Direction: flex.Column}
	w.layout.Bind(w, nil)

	for i := range w.Fields {
		f := &w.Fields[i]
		r := &w.rows[i]

		r.field, r.source = f, -1
		r.name = rasm.Init(&text.Text{Text: f.Name, Icon: icons.Unlinked()})

		var initial float64

		if len(f.Values) > 0 {
			initial = f.Values[0]
		}

		r.editor = rasm.Init(&number.Number{
			Value: initial,
			OnScrubStart: func() func() {
				if !r.editor.Mixed {
					return nil
				}

				values := slices.Clone(f.Values)

				return func() {
					copy(f.Values, values)
					w.changed(i)
				}
			},
			OnChange: func(v float64) {
				for j := range f.Values {
					f.Values[j] = v
				}

				w.changed(i)
			},
		})
		r.key = rasm.Init(&decorator.Decorator{
			Value:   checkbox.State(f.Keyed),
			Tooltip: tooltip.Text("Toggle keyframe"),
			OnChange: func(on bool) {
				f.Keyed = on

				w.changed(i)
			},
		})
		w.layout.Add(rasm.Init(&row.Row{
			Items:   []flex.Item{flex.Portion(1), flex.Portion(1), {}},
			Content: []rasm.Widget{r.name, r.editor, r.key},
		}))
	}

	w.Refresh()
}

// Measure returns the preferred size of the controls.
func (w *PropertyInspector) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *PropertyInspector) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *PropertyInspector) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo lets passive property labels start link drags.
func (*PropertyInspector) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name: "propertyinspector", A11yRole: a11y.RoleGroup,
		Flags: rasm.ClsInteractive | rasm.ClsDrags, DragCursor: input.CursorMove,
	}
}

// Source returns the immediate driving field index, or -1 for an independent field.
func (w *PropertyInspector) Source(index int) int {
	if index < 0 || index >= len(w.rows) {
		return -1
	}

	return w.rows[index].source
}

// Link drives target from source, rejecting cycles and mismatched selections; -1 unlinks.
func (w *PropertyInspector) Link(source, target int) bool {
	if target < 0 || target >= len(w.rows) || source < -1 || source >= len(w.rows) {
		return false
	}

	r := &w.rows[target]
	if r.source == source {
		return false
	}

	if source >= 0 && (len(r.field.Values) == 0 || len(r.field.Values) != len(w.rows[source].field.Values)) {
		return false
	}

	for i := source; i >= 0; i = w.rows[i].source {
		if i == target {
			return false
		}
	}

	r.source = source

	icon := icons.Unlinked()

	if source >= 0 {
		icon = icons.Linked()
	}

	r.name.SetIcon(icon)
	w.changed(target)

	return true
}

// Refresh silently removes incompatible links and propagates external field changes.
func (w *PropertyInspector) Refresh() {
	for i, r := range w.rows {
		if r.source >= 0 && (len(r.field.Values) == 0 || len(w.rows[r.source].field.Values) != len(r.field.Values)) {
			w.rows[i].source = -1

			r.name.SetIcon(icons.Unlinked())
		}
	}

	for i, r := range w.rows {
		root := i
		for w.rows[root].source >= 0 {
			root = w.rows[root].source
		}

		if root != i {
			copy(r.field.Values, w.rows[root].field.Values)
		}

		if r.name.Text != r.field.Name {
			r.name.SetText(r.field.Name)
		}

		hasValues := len(r.field.Values) > 0
		r.editor.SetEnabled(hasValues && r.source < 0)
		r.key.SetEnabled(hasValues)
		r.key.SetValueSilent(scalar.Btof(r.field.Keyed))

		var value float64

		if hasValues {
			value = r.field.Values[0]
		}

		r.editor.SetValueSilent(value)

		caption := ""

		r.editor.Mixed = r.field.Mixed()

		if r.editor.Mixed {
			caption = "Mixed"
		}

		if r.editor.Label != caption {
			r.editor.SetLabel(caption)
		}
	}
}

// Press starts linking from a populated property label.
func (w *PropertyInspector) Press(e *input.Event) int {
	for i, r := range w.rows {
		if len(r.field.Values) > 0 && r.name.Contains(e.X, e.Y) {
			w.drag = i

			r.name.SetBold(true)

			return 1
		}
	}

	return 0
}

// Drag highlights the property under the pointer.
func (w *PropertyInspector) Drag(e *input.Event) int {
	if w.drag < 0 {
		return 0
	}

	if w.target >= 0 {
		w.rows[w.target].name.SetBold(false)
	}

	w.target = w.rowAt(e)
	if w.target >= 0 {
		w.rows[w.target].name.SetBold(true)
	}

	return 1
}

// Release links to another row or detaches a linked field on a label click.
func (w *PropertyInspector) Release(e *input.Event) int {
	if w.drag < 0 {
		return 0
	}

	source, target := w.drag, w.rowAt(e)
	w.Cancel()

	if !e.Dragged && target == source && w.rows[source].name.Contains(e.X, e.Y) {
		source = -1
	}

	w.Link(source, target)

	return 1
}

// Cancel clears the link preview.
func (w *PropertyInspector) Cancel() {
	if w.drag >= 0 {
		w.rows[w.drag].name.SetBold(false)
	}

	if w.target >= 0 {
		w.rows[w.target].name.SetBold(false)
	}

	w.drag, w.target = -1, -1
}

func (w *PropertyInspector) rowAt(e *input.Event) int {
	for i, r := range w.rows {
		if r.name.Parent().Contains(e.X, e.Y) {
			return i
		}
	}

	return -1
}

func (w *PropertyInspector) changed(i int) {
	w.Refresh()

	if w.OnChange != nil {
		w.OnChange(i)
	}
}
