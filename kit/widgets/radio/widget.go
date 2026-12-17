// SPDX-License-Identifier: GPL-3.0-or-later

// Package radio provides single-selection radio buttons.
package radio

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Radio selects an option without toggling it off on a second press.
type Radio struct {
	kit.Base
	kit.LabelText
	kit.Scalar
}

// New creates a Radio node.
func New() *Radio {
	w := &Radio{}
	kit.InitBase(w, &w.LabelText, &w.Scalar)

	return w
}

// Measure adds a unit for the indicator plus padding to the label width.
func (b *Radio) Measure(rd *kit.Renderer) (int, int) {
	return rd.Unit() + int(rd.TextWidth(b.Label, false)) + rd.Pad(), rd.Unit()
}

// Draw uses a dot instead of a checkmark for the selected option.
func (b *Radio) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := 0
	if !b.Enabled() {
		st = kit.STDisabled
	} else if b.Hovered() {
		st = kit.STHover
	}
	if b.Value != 0 {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Option, st)
	w.Roundness = 0.5 // round option box
	box := r
	rd.WidgetOptionbut(&w, &box, st&^kit.STSelect) // no checkmark: a dot instead
	if b.Value != 0 {
		s := float32(r.H())
		cx := float32(r.Xmin) + s*0.5 - (s-2*rd.Px())/6
		cy := float32(r.Ymin) + s*0.5
		dot := kit.RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.14, 0, dot)
	}
	tc := rd.Theme.Option.Text
	if !b.Enabled() {
		tc[3] /= 2
	}
	box.Xmin -= rd.Pad() / 2
	rd.TextIn(box, b.Label, tc, kit.AlignLeft, false)
}

// WidgetInfo identifies an interactive radio option.
func (*Radio) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "radio", A11yRole: kit.RoleRadio, Flags: kit.ClsInteractive}
}

// Press sets an unselected option to one and leaves a selected one alone.
func (b *Radio) Press(e *kit.InputEvent) int {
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
