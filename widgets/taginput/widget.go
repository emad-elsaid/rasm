// SPDX-License-Identifier: GPL-3.0-or-later

// Package taginput edits an ordered set of tags as removable chips.
package taginput

import (
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// TagInput wraps removable chips and a single-line editor onto successive lines.
type TagInput struct {
	Initial     []string
	Placeholder string
	rasm.Base
	layout   flex.Layout
	field    *textfield.TextField
	tags     []string
	OnChange func([]string)
}

// Init binds the taginput at its final address.
func (w *TagInput) Init() {
	if w.Widget() != nil {
		return
	}

	if w.Placeholder == "" {
		w.Placeholder = "Add tag"
	}

	layout := flex.Layout{Wrap: flex.Wrap, AlignContent: flex.Start, DefaultItem: flex.Item{Shrink: 1}}

	w.layout = layout
	w.layout.Bind(w, nil)

	w.field = rasm.Init(&textfield.TextField{Events: true, Disabled: w.Disabled, Placeholder: w.Placeholder})
	rasm.On(w.field, rasm.Handlers{Key: w.key})

	add := rasm.Init(&button.Button{
		Tooltip:  tooltip.Text("Add tag"),
		Disabled: w.Disabled,
		Icon:     icons.Add(),
		OnClick:  w.submit,
	})
	editor := rasm.Init(&row.Row{
		Items:   []flex.Item{flex.Portion(1), {}},
		Align:   true,
		Content: []rasm.Widget{w.field, add},
	})
	w.layout.Add(editor)
	w.layout.SetItem(editor, flex.Item{Grow: 1, Shrink: 1})

	for _, tag := range w.Initial {
		w.insertTag(tag)
	}

	w.Initial = nil
}

// Measure returns the preferred size of the controls.
func (w *TagInput) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *TagInput) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
}

// Detached clears the removed control's layout rules and cached size.
func (w *TagInput) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the chip editor container.
func (*TagInput) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "taginput"}
}

// Tags returns a copy in display order.
func (w *TagInput) Tags() []string {
	return slices.Clone(w.tags)
}

// SetEnabled toggles editing and chip removal together.
func (w *TagInput) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for _, child := range w.ChildBases() {
		child.SetEnabled(on)
	}

	for _, child := range w.field.Parent().ChildBases() {
		child.SetEnabled(on)
	}
}

// AddTag appends a trimmed, nonempty tag unless it already exists.
func (w *TagInput) AddTag(tag string) bool {
	if !w.insertTag(tag) {
		return false
	}

	w.changed()

	return true
}

// RemoveTag removes an exact match and reports whether the set changed.
func (w *TagInput) RemoveTag(tag string) bool {
	i := slices.Index(w.tags, tag)
	if i < 0 {
		return false
	}

	w.ChildBase(i).Free()

	w.tags = slices.Delete(w.tags, i, i+1)
	w.changed()

	return true
}

func (w *TagInput) insertTag(tag string) bool {
	tag = strings.TrimSpace(tag)
	if tag == "" || slices.Contains(w.tags, tag) {
		return false
	}

	chip := rasm.Init(&button.Button{
		Caption:  text.Text{Text: tag},
		Tooltip:  tooltip.Text("Remove " + tag),
		Disabled: !w.Enabled(),
		Icon:     icons.X(),
		OnClick: func() {
			if w.Enabled() {
				w.RemoveTag(tag)
			}
		},
	})
	w.layout.AddAt(chip, len(w.tags))

	w.tags = append(w.tags, tag)

	return true
}

func (w *TagInput) key(_ rasm.Widget, _, key string, mods int) {
	ctx := w.Ctx()
	if mods != 0 || w.field.Edit == nil || ctx.IME.Composing() || !w.Enabled() {
		return
	}

	switch {
	case input.KeysymIs(key, "Return"), input.KeysymIs(key, "KP_Enter"):
		ctx.KeyTaken()
		w.submit()
	case input.KeysymIs(key, "BackSpace") && len(w.tags) > 0 && w.field.Edit.Text == "":
		ctx.KeyTaken()
		w.RemoveTag(w.tags[len(w.tags)-1])
	}
}

func (w *TagInput) submit() {
	if !w.Enabled() {
		return
	}

	tag := w.field.Text
	if w.field.Edit != nil {
		tag = w.field.Edit.Text
	}

	w.field.SetTextValue("")
	w.Ctx().FocusNode(w.field)
	w.AddTag(tag)
}

func (w *TagInput) changed() {
	if w.OnChange != nil {
		w.OnChange(w.Tags())
	}
}
