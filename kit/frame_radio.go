// Radio buttons (port of kit/intern/kit_frame.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// -- radio button ------------------------------------------------------

func radioPress(n *Node, e *InputEvent) int {
	if n.Value == 0 {
		n.SetValue(1) // a radio only ever turns itself on
	}
	return 1
}

func (rd *Renderer) radioMeasure(n *Node) (int, int) {
	return Unit() + int(rd.TextWidth(n.Label, false)) + Pad(), Unit()
}

func (rd *Renderer) radioDraw(n *Node) {
	r := NodeRect(n)
	st := 0
	if !n.Enabled() {
		st = STDisabled
	} else if n.Hovered() {
		st = STHover
	}
	if n.Value != 0 {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Option, st)
	w.Roundness = 0.5 // round option box
	box := r
	rd.WidgetOptionbut(&w, &box, st&^STSelect) // no checkmark: a dot instead
	if n.Value != 0 {
		s := float32(r.H())
		cx := float32(r.Xmin) + s*0.5 - (s-2*Px())/6
		cy := float32(r.Ymin) + s*0.5
		dot := RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.14, 0, dot)
	}
	tc := rd.Theme.Option.Text
	if !n.Enabled() {
		tc[3] /= 2
	}
	box.Xmin -= Pad() / 2
	rd.TextIn(box, n.Label, tc, AlignLeft, false)
}

func radioToText(n *Node) (string, bool) {
	if n.Value != 0 {
		return "1", true
	}
	return "0", true
}

// radioBehaviour is the radio class.
type radioBehaviour struct{}

func (radioBehaviour) ClassName() string { return "radio" }
func (radioBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.radioMeasure(n)
}
func (radioBehaviour) Draw(rd *Renderer, n *Node)       { rd.radioDraw(n) }
func (radioBehaviour) Press(n *Node, e *InputEvent) int { return radioPress(n, e) }
func (radioBehaviour) ToText(n *Node) (string, bool)    { return radioToText(n) }

var radioClass = NewClass(radioBehaviour{}, ClassMeta{A11yRole: RoleRadio, Flags: ClsInteractive})
