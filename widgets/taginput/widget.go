// SPDX-License-Identifier: GPL-3.0-or-later

// Package taginput edits an ordered set of tags as removable chips.
package taginput

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// TagInput wraps removable chips and a single-line editor onto successive lines.
type TagInput struct {
	Initial     []string
	Placeholder string
	OnChange    func([]string)
	rasm.Base
	layout flex.Layout
	chips  rasm.ChildList
	tags   map[*rasm.Base]string
	editor row.Row
	field  textfield.TextField
	add    button.Button
}

// Init binds the taginput at its final address.
func (w *TagInput) Init() {
	if w.Widget() != nil {
		return
	}

	if w.Placeholder == "" {
		w.Placeholder = "Add tag"
	}

	w.field.Events = true
	w.field.Disabled = w.Disabled
	w.field.Placeholder = w.Placeholder

	w.add.Tooltip = tooltip.Text("Add tag")
	w.add.Disabled = w.Disabled
	w.add.Caption.Icon = icons.Add()
	w.add.OnClick = w.submit
	w.editor.InitFixed(2, func(i int) rasm.Widget {
		return [...]rasm.Widget{&w.field, &w.add}[i]
	})

	w.layout = flex.Layout{Wrap: flex.Wrap, AlignContent: flex.Start, DefaultItem: flex.Item{Shrink: 1}}
	w.layout.Bind(w, nil, &w.chips)

	w.editor.Align = true
	w.editor.SetItem(&w.add, flex.Item{})
	w.layout.SetItem(&w.editor, flex.Item{Grow: 1, Shrink: 1})
	rasm.On(&w.field, rasm.Handlers{Key: w.key})

	w.tags = make(map[*rasm.Base]string, len(w.Initial))
	for _, tag := range w.Initial {
		w.insertTag(tag)
	}

	w.Initial = nil
}

// ChildCount includes all chips and the permanent editor.
func (w *TagInput) ChildCount() int {
	return w.chips.ChildCount() + 1
}

// Child returns the chips in insertion order followed by the editor.
func (w *TagInput) Child(i int) rasm.Widget {
	if i == w.chips.ChildCount() {
		return &w.editor
	}

	return w.chips.Child(i)
}

// Measure returns the preferred size of the controls.
func (w *TagInput) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *TagInput) Arrange(rd *rasm.Renderer) {
	w.field.Placeholder = w.Placeholder
	w.layout.Arrange(rd)
}

// Detached drops a removed chip's value and layout rules.
func (w *TagInput) Detached(child *rasm.Base) {
	delete(w.tags, child)
	w.layout.Detached(child)
}

// Destroy releases the tag values when the whole input is freed.
func (w *TagInput) Destroy() {
	w.tags = nil
}

// WidgetInfo identifies the chip editor container.
func (*TagInput) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "taginput"}
}

// Tags returns a copy in display order.
func (w *TagInput) Tags() []string {
	tags := make([]string, w.chips.ChildCount())
	for i := range tags {
		tags[i] = w.tags[w.chips.ChildBase(i)]
	}

	return tags
}

// SetEnabled toggles editing and chip removal together.
func (w *TagInput) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for i := range w.chips.ChildCount() {
		w.chips.ChildBase(i).SetEnabled(on)
	}

	w.editor.SetEnabled(on)
	w.field.SetEnabled(on)
	w.add.SetEnabled(on)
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
	return w.removeChip(w.findChip(tag))
}

func (w *TagInput) findChip(tag string) *rasm.Base {
	for i := range w.chips.ChildCount() {
		if chip := w.chips.ChildBase(i); w.tags[chip] == tag {
			return chip
		}
	}

	return nil
}

func (w *TagInput) removeChip(chip *rasm.Base) bool {
	if chip == nil || w.ChildIndex(chip) < 0 {
		return false
	}

	if w.chips.Remove(chip) {
		chip.Free()
	} else if w.ChildIndex(chip) >= 0 {
		return false
	}

	w.changed()

	return true
}

func (w *TagInput) insertTag(tag string) bool {
	tag = strings.TrimSpace(tag)
	if tag == "" || w.findChip(tag) != nil {
		return false
	}

	chip := &button.Button{
		Caption: text.Text{Text: tag, Icon: icons.X()},
		Tooltip: tooltip.Text("Remove " + tag), Disabled: !w.Enabled(),
	}

	chip.OnClick = func() {
		if w.Enabled() {
			w.removeChip(&chip.Base)
		}
	}

	if !w.chips.Add(chip) {
		return false
	}

	w.tags[&chip.Base] = tag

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
	case input.KeysymIs(key, "BackSpace") && w.chips.ChildCount() > 0 && w.field.Edit.Text == "":
		ctx.KeyTaken()
		w.removeChip(w.chips.ChildBase(w.chips.ChildCount() - 1))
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

	if ctx := w.Ctx(); ctx != nil {
		ctx.FocusNode(&w.field)
	}

	w.AddTag(tag)
}

func (w *TagInput) changed() {
	if w.OnChange != nil {
		w.OnChange(w.Tags())
	}
}
