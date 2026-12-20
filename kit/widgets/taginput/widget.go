// SPDX-License-Identifier: GPL-3.0-or-later

// Package taginput edits an ordered set of tags as removable chips.
package taginput

import (
	"slices"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// TagInput wraps removable chips and a single-line editor onto successive lines.
type TagInput struct {
	kit.Base
	field    *text.Text
	tags     []string
	onChange func([]string)
}

// New trims the initial tags and drops blanks and exact duplicates.
func New(tags []string, o Opt) *TagInput {
	if o.Placeholder == "" {
		o.Placeholder = "Add tag"
	}
	w := &TagInput{}
	kit.InitBase(w)
	o.Apply(w)
	w.field = text.New("", "", text.Opt{
		Events: true, Disabled: o.Disabled, Placeholder: o.Placeholder,
	})
	kit.On(w.field, kit.Handlers{Key: w.key})
	add := button.New("", button.Opt{
		Fixed: true, Desc: "Add tag", Disabled: o.Disabled,
		Icon: "ADD", OnClick: w.submit,
	})
	w.Add(row.New(row.Opt{Align: true}, w.field, add))

	for _, tag := range tags {
		w.AddTag(tag)
	}
	w.onChange = o.OnChange

	return w
}

// WidgetInfo identifies the chip editor container.
func (*TagInput) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "taginput"}
}

// Tags returns a copy in display order.
func (w *TagInput) Tags() []string {
	return slices.Clone(w.tags)
}

// SetEnabled toggles editing and chip removal together.
func (w *TagInput) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	for _, child := range w.Kids {
		child.SetEnabled(on)
	}

	for _, child := range w.field.Parent.Kids {
		child.SetEnabled(on)
	}
}

// AddTag appends a trimmed, nonempty tag unless it already exists.
func (w *TagInput) AddTag(tag string) bool {
	tag = strings.TrimSpace(tag)
	if tag == "" || slices.Contains(w.tags, tag) {
		return false
	}
	chip := button.New(tag, button.Opt{
		Desc: "Remove " + tag, Disabled: !w.Enabled(),
		Icon: "X", OnClick: func() {
			if w.Enabled() {
				w.RemoveTag(tag)
			}
		},
	})
	w.AddAt(chip, len(w.tags))
	w.tags = append(w.tags, tag)
	w.changed()

	return true
}

// RemoveTag removes an exact match and reports whether the set changed.
func (w *TagInput) RemoveTag(tag string) bool {
	i := slices.Index(w.tags, tag)
	if i < 0 {
		return false
	}
	w.Kids[i].Free()
	w.tags = slices.Delete(w.tags, i, i+1)
	w.changed()

	return true
}

// Measure computes the wrapped height at the last placed width.
func (w *TagInput) Measure(rd *kit.Renderer) (int, int) {
	width := w.W
	if ctx := w.Ctx(); width <= 0 && ctx != nil {
		width = ctx.WinW
	}

	return w.layout(rd, width, false)
}

// Arrange lets the editor fill the remaining space on its line.
func (w *TagInput) Arrange(rd *kit.Renderer) {
	w.layout(rd, w.W, true)
}

// Frame remeasures the parent when a width change alters the line count.
func (w *TagInput) Frame() {
	if w.field.Y+w.field.H-w.Y != w.NatH {
		w.Relayout()
	}
}

func (w *TagInput) layout(rd *kit.Renderer, width int, place bool) (int, int) {
	x, y, natural := 0, 0, 0

	for i, child := range w.Kids {
		size := kit.NaturalW(child, rd)
		if x > 0 && width > 0 && x+size > width {
			x = 0
			y += rd.Unit() + rd.SpaceY()
		}
		natural = max(natural, x+size)
		if place {
			size = min(width, size)
			if i == len(w.tags) {
				size = width - x
			}
			kit.Arrange(child, w.X+x, w.Y+y, size, rd.Unit(), rd)
		}
		x += size + rd.SpaceX()
	}

	return natural, y + rd.Unit()
}

func (w *TagInput) key(_ kit.Widget, _, key string, mods int) {
	ctx := w.Ctx()
	if mods != 0 || w.field.Edit == nil || ctx.ImeComposing() || !w.Enabled() {
		return
	}

	switch {
	case kit.KeysymIs(key, "Return"), kit.KeysymIs(key, "KP_Enter"):
		ctx.KeyTaken()
		w.submit()
	case kit.KeysymIs(key, "BackSpace") && len(w.tags) > 0 && w.field.Edit.Text == "":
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
	if w.onChange != nil {
		w.onChange(w.Tags())
	}
}
