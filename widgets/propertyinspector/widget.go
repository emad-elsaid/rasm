// SPDX-License-Identifier: GPL-3.0-or-later

// Package propertyinspector edits numeric properties across a selection.
package propertyinspector

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Field holds one value per selected object and the selection's current keyframe flag.
type Field struct {
	Name   string
	Values []float64
	Keyed  bool
}

type fieldRow struct {
	field  *Field
	group  row.Row
	name   text.Text
	mark   image.Image
	label  row.Row
	editor number.Number
	key    decorator.Decorator
	source int
}

// PropertyInspector binds editable rows to a caller-owned slice of fields.
type PropertyInspector struct {
	rasm.Base

	Fields       []Field
	layout       flex.Layouter
	rows         []fieldRow
	drag, target int
	OnChange     func(int)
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

// Init binds the propertyinspector at its final address.
func (w *PropertyInspector) Init() {
	if w.Widget() != nil {
		return
	}

	w.rows = make([]fieldRow, len(w.Fields))
	w.drag, w.target = -1, -1

	for i := range w.Fields {
		w.rows[i].init(w, i)
	}

	w.layout.Direction = flex.Column
	w.layout.Bind(w, nil)
	w.Refresh()
}

// ChildCount returns the number of bound property rows.
func (w *PropertyInspector) ChildCount() int {
	return len(w.rows)
}

// Child returns the row for field i.
func (w *PropertyInspector) Child(i int) rasm.Widget {
	if i < 0 || i >= len(w.rows) {
		return nil
	}

	return &w.rows[i].group
}

// Layout returns the preferred size of the controls.
func (w *PropertyInspector) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	return w.layout.Layout(rd, limits)
}

// Metadata lets passive property labels start link drags.
func (*PropertyInspector) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name: "propertyinspector", A11yRole: a11y.RoleGroup,
		Flags: rasm.FlagInteractive | rasm.FlagTouchPress, DragCursor: input.CursorMove,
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

	r.mark.Icon = icons.Unlinked()
	if source >= 0 {
		r.mark.Icon = icons.Linked()
	}

	r.mark.Invalidate()
	w.changed(target)

	return true
}

// Refresh silently removes incompatible links and propagates external field changes.
func (w *PropertyInspector) Refresh() {
	for i := range w.rows {
		r := &w.rows[i]
		if r.source >= 0 && (len(r.field.Values) == 0 || len(w.rows[r.source].field.Values) != len(r.field.Values)) {
			r.source = -1

			r.mark.Icon = icons.Unlinked()
			r.mark.Invalidate()
		}
	}

	for i := range w.rows {
		r := &w.rows[i]
		root := i

		for w.rows[root].source >= 0 {
			root = w.rows[root].source
		}

		if root != i {
			copy(r.field.Values, w.rows[root].field.Values)
		}

		if r.name.String != r.field.Name {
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

		if r.editor.Label.String != caption {
			r.editor.Label.SetText(caption)
		}
	}
}

// Press starts linking from a populated property label.
func (w *PropertyInspector) Press(e *input.Event) int {
	for i := range w.rows {
		r := &w.rows[i]
		if len(r.field.Values) > 0 && r.label.Contains(e.X, e.Y) {
			w.drag = i

			w.highlight(i, true)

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

	w.highlight(w.target, false)

	w.target = w.rowAt(e)
	w.highlight(w.target, true)

	return 1
}

// Release links to another row or detaches a linked field on a label click.
func (w *PropertyInspector) Release(e *input.Event) int {
	if w.drag < 0 {
		return 0
	}

	source, target := w.drag, w.rowAt(e)
	w.Cancel()

	if !e.Dragged && target == source && w.rows[source].label.Contains(e.X, e.Y) {
		source = -1
	}

	w.Link(source, target)

	return 1
}

// Cancel clears the link preview.
func (w *PropertyInspector) Cancel() {
	w.highlight(w.drag, false)
	w.highlight(w.target, false)

	w.drag, w.target = -1, -1
}

func (w *PropertyInspector) highlight(i int, on bool) {
	if i >= 0 {
		name := &w.rows[i].name
		name.UpdateStyle(&name.Bold, on, true)
	}
}

func (w *PropertyInspector) rowAt(e *input.Event) int {
	for i := range w.rows {
		if w.rows[i].group.Contains(e.X, e.Y) {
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

func (r *fieldRow) init(w *PropertyInspector, i int) {
	f := &w.Fields[i]

	r.field, r.source = f, -1
	r.name.String, r.mark.Icon = f.Name, icons.Unlinked()

	if len(f.Values) > 0 {
		r.editor.Value = f.Values[0]
	}

	r.editor.OnScrubStart = func() func() {
		if !r.editor.Mixed {
			return nil
		}

		values := slices.Clone(f.Values)

		return func() {
			copy(f.Values, values)
			w.changed(i)
		}
	}
	r.editor.OnChange = func(v float64) {
		for j := range f.Values {
			f.Values[j] = v
		}

		w.changed(i)
	}
	r.key.Value = checkbox.State(f.Keyed)
	r.key.Tooltip = tooltip.Text("Toggle keyframe")
	r.key.OnChange = func(on bool) {
		f.Keyed = on

		w.changed(i)
	}
	r.label.InitFixed(2, func(j int) rasm.Widget { return [...]rasm.Widget{&r.mark, &r.name}[j] })

	r.label.GapUnits = 0.14
	r.label.SetItem(&r.mark, flex.Item{})
	r.mark.Meta.SetDecorative()

	r.group.InitFixed(3, func(j int) rasm.Widget {
		return [...]rasm.Widget{&r.label, &r.editor, &r.key}[j]
	})

	r.group.GapUnits = 0.14
	r.group.SetItem(&r.label, flex.Item{Shrink: 1})
	r.group.SetItem(&r.editor, flex.Item{Grow: 1, Shrink: 1})
	r.group.SetItem(&r.key, flex.Item{})
}
