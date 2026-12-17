// Radio buttons (port of kit/intern/kit_frame.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// -- radio button ------------------------------------------------------

func radioPress(n *kit.Node) int {
	if n.Value == 0 {
		n.SetValue(1) // a radio only ever turns itself on
	}

	return 1
}

// Measure adds a unit for the indicator plus padding to the label width.
func (b *Radio) Measure(rd *kit.Renderer) (int, int) {
	n := b.BaseWidget()

	return rd.Unit() + int(rd.TextWidth(n.Label, false)) + rd.Pad(), rd.Unit()
}

// Draw uses a dot instead of a checkmark for the selected option.
func (b *Radio) Draw(rd *kit.Renderer) {
	n := b.BaseWidget()
	r := kit.NodeRect(n)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	} else if n.Hovered() {
		st = kit.STHover
	}
	if n.Value != 0 {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Option, st)
	w.Roundness = 0.5 // round option box
	box := r
	rd.WidgetOptionbut(&w, &box, st&^kit.STSelect) // no checkmark: a dot instead
	if n.Value != 0 {
		s := float32(r.H())
		cx := float32(r.Xmin) + s*0.5 - (s-2*rd.Px())/6
		cy := float32(r.Ymin) + s*0.5
		dot := kit.RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.14, 0, dot)
	}
	tc := rd.Theme.Option.Text
	if !n.Enabled() {
		tc[3] /= 2
	}
	box.Xmin -= rd.Pad() / 2
	rd.TextIn(box, n.Label, tc, kit.AlignLeft, false)
}

func radioToText(n *kit.Node) (string, bool) {
	if n.Value != 0 {
		return "1", true
	}

	return "0", true
}

// Radio selects an option without toggling it off on a second press.
type Radio struct{ kit.Base }

// WidgetInfo identifies an interactive radio option.
func (*Radio) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "radio", A11yRole: kit.RoleRadio, Flags: kit.ClsInteractive}
}

// Press sets an unselected option to one and leaves a selected one alone.
func (b *Radio) Press(e *kit.InputEvent) int {
	return radioPress(b.BaseWidget())
}

// ToText returns "1" for selected and "0" otherwise.
func (b *Radio) ToText() (string, bool) {
	return radioToText(b.BaseWidget())
}
