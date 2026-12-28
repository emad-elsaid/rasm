// SPDX-License-Identifier: GPL-3.0-or-later

// Package radio provides single-selection radio buttons.
package radio

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Radio selects an option without toggling it off on a second press.
type Radio struct {
	rasm.Base
	rasm.ChangeHook
	caption text.Text
	Value   float64
	NoUndo  bool
}

// Init binds the radio at its final address.
func (b *Radio) Init() {
	if b.Widget() != nil {
		return
	}

	rasm.InitBase(b)
	b.caption.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Radio) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (b *Radio) Child(i int) rasm.Widget {
	if i == 0 {
		return &b.caption
	}

	return nil
}

// ScalarValue returns the current value, where zero means unselected.
func (b *Radio) ScalarValue() float64 {
	return b.Value
}

// SetValueSilent updates the selection without notifying listeners.
func (b *Radio) SetValueSilent(value float64) {
	rasm.StoreScalar(&b.Base, &b.Value, value, false, b.NoUndo)
}

// SetValue notifies listeners when the value changes.
func (b *Radio) SetValue(value float64) {
	rasm.StoreScalar(&b.Base, &b.Value, value, true, b.NoUndo)
}

// Measure adds a unit for the indicator plus padding to the label width.
func (b *Radio) Measure(rd *rasm.Renderer) (width, height float32) {
	return rd.LayoutUnit() + text.PlainWidth(rd, b.caption.Text) + rd.LayoutPad(), rd.LayoutUnit()
}

// Arrange fits the caption to the control.
func (b *Radio) Arrange(rd *rasm.Renderer) {
	b.caption.Fit(rd)
}

// Draw uses a dot instead of a checkmark for the selected option.
func (b *Radio) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := 0

	if !b.Enabled() {
		st = rasm.STDisabled
	} else if b.Hovered() {
		st = rasm.STHover
	}

	if b.Value != 0 {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Option, st)

	w.Roundness = 0.5 // round option box

	box := r
	checkbox.DrawOption(rd, &w, &box, st&^rasm.STSelect, 0) // no checkmark: a dot instead

	if dotSize := rd.Tween("dot", float32(scalar.Btof(b.Value != 0)), rd.Theme.Motion.Selection); dotSize > 0 {
		s := float32(r.Dy())
		cx := float32(r.Min.X) + s*0.5 - (s-2*rd.Px())/6
		cy := float32(r.Min.Y) + s*0.5
		dot := colors.RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.14*dotSize, 0, dot)
	}

	tc := rd.Theme.Option.Text
	if !b.Enabled() {
		tc[3] /= 2
	}

	box.Min.X -= rd.Pad() / 2
	b.caption.Plain(box, b.caption.Text, tc, rasm.AlignLeft, rd.Pad())
}

// WidgetInfo identifies an interactive radio option.
func (*Radio) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "radio", A11yRole: a11y.RoleRadio, Flags: rasm.ClsInteractive}
}

// Press sets an unselected option to one and leaves a selected one alone.
func (b *Radio) Press(e *input.Event) int {
	if b.Value == 0 {
		b.SetValue(1) // a radio only ever turns itself on
	}

	return 1
}

// ToText returns "1" for selected and "0" otherwise.
func (b *Radio) ToText() (string, bool) {
	if b.Value != 0 {
		return "1", true
	}

	return "0", true
}

// LabelValue returns the control's label.
func (b *Radio) LabelValue() string {
	return b.caption.Text
}

// SetLabel sets the control's label.
func (b *Radio) SetLabel(s string) {
	b.caption.SetText(s)
}
