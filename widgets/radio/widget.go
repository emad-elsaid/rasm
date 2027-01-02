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

	Label  text.Text
	Value  float64
	NoUndo bool
}

// Init binds the radio at its final address.
func (b *Radio) Init() {
	rasm.InitBase(b)
	b.Label.Meta.SetDecorative()
}

// ChildCount reports the number of inline controls.
func (*Radio) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (b *Radio) Child(i int) rasm.Widget {
	if i == 0 {
		return &b.Label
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

// Layout reserves a square indicator and padding before the label.
func (b *Radio) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	defer b.Label.UseScale(rd)()

	if b.Label.Visible() {
		width, height = rasm.NaturalAtWidth(&b.Label, rd, 0)
	}

	height = max(rd.LayoutUnit(), height)

	return rd.LayoutUnit() + width + rd.LayoutPad(), height
}

// Placed reserves room for the radio indicator.
func (b *Radio) Placed(rd *rasm.Renderer) {
	checkbox.PlaceLabel(rd, &b.Base, &b.Label)
}

// Draw uses a dot instead of a checkmark for the selected option.
func (b *Radio) Draw(rd *rasm.Renderer) {
	defer b.Label.UseScale(rd)()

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

	box := checkbox.DrawOption(rd, &w, &r, st&^rasm.STSelect, 0)

	if dotSize := rd.Tween("dot", float32(scalar.Btof(b.Value != 0)), rd.Theme.Motion.Selection); dotSize > 0 {
		s := float32(box.Dy())
		cx := float32(box.Min.X+box.Max.X) / 2
		cy := float32(box.Min.Y+box.Max.Y) / 2
		dot := colors.RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.21*dotSize, 0, dot)
	}

	rd.Foreground = rd.Theme.Option.Text
}

// Metadata identifies an interactive radio option.
func (*Radio) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "radio", A11yRole: a11y.RoleRadio, Flags: rasm.FlagInteractive}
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
	return b.Label.String
}
