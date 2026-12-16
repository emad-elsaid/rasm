// Leaf widgets: button, checkbox, toggle and decorator, with
// the shared boolean value behavior. Faithful port of kit_widgets.c's
// progress and Button/Toggle/Checkbox/Decorator sections.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// buttonClick is button_click.
func (b *Button) click() {
	if b.Enabled() {
		if b.OnClick != nil {
			b.OnClick(&b.Base)
		}
		kit.Emit(&b.Base, kit.EvClick, nil, 0, 0)
	}
}

// -- button ------------------------------------------------------------

func buttonMeasure(rd *kit.Renderer, n *kit.Node, s string) (int, int) {
	if iw, ih, ok := kit.NodeImageSize(n); ok { // Tk Button(image=): the image replaces the text
		return iw + rd.Pad(), max(rd.Unit(), ih+rd.Pad()/2)
	}
	w := rd.Unit()
	if s != "" {
		w = max(int(rd.ContentWidth(s, n.Icon, false))+2*rd.Unit(), 3*rd.Unit())
	}
	return w, rd.Unit()
}

func (b *Button) Press(e *kit.InputEvent) int {
	b.Invalidate()
	return 1
}

func (b *Button) Release(e *kit.InputEvent) int {
	if e.Inside {
		b.click()
	}
	return 1
}

func (b *Button) Key(e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter") {
		b.click()
		return 1
	}
	return 0
}

func drawFlatOrEmbossed(rd *kit.Renderer, n *kit.Node, w *kit.WCol, r kit.Rect, st int) {
	// EmbossType::None draws no backdrop; hover shows in the icon's alpha
	if n.Flags&kit.NFEmboss != 0 {
		rd.WidgetBut(w, r, st, n.Corners)
	}
}

func (b *Button) Draw(rd *kit.Renderer) {
	n := b.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	if n.Pressed() {
		st = (st &^ kit.STHover) | kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Regular, st)
	drawFlatOrEmbossed(rd, n, &w, r, st)
	if kit.NodeHasImage(n) { // button_draw: the image path even before its size is known
		rd.DrawNodeImage(n, r, kit.AlphaOr(n, 1, 0.5))
		return
	}
	col := rd.Theme.Text
	if n.Flags&kit.NFEmboss != 0 {
		col = w.Text
	}
	rd.TextIcon(r, n.Text, n.Icon, col, kit.AlignCenter, n.Enabled())
}

// -- booleans ----------------------------------------------------------

func (b *boolWidget) ToText() (string, bool) {
	n := b.BaseWidget()
	if n.Value != 0 {
		return "True", true
	}
	return "False", true
}

func (b *boolWidget) FromText(s string) bool {
	n := b.BaseWidget()
	if kit.KeysymIs(s, "1") || kit.KeysymIs(s, "true") || kit.KeysymIs(s, "yes") || kit.KeysymIs(s, "on") {
		n.SetValue(1)
		return true
	}
	if kit.KeysymIs(s, "0") || kit.KeysymIs(s, "false") || kit.KeysymIs(s, "no") || kit.KeysymIs(s, "off") {
		n.SetValue(0)
		return true
	}
	return false
}

func boolToggle(n *kit.Node) {
	if n.Value != 0 {
		n.SetValue(0)
	} else {
		n.SetValue(1)
	}
}

func (b *boolWidget) StepBy(dir int) { boolToggle(b.BaseWidget()) }
func (b *boolWidget) Reset()         { n := b.BaseWidget(); n.SetValue(n.Defval) }

func (b *boolWidget) Press(e *kit.InputEvent) int {
	n := b.BaseWidget()
	if n.Flags&kit.NFHTML != 0 { // browsers toggle on click (release inside)
		kit.Invalidate(n)
		return 1
	}
	boolToggle(n)
	if ctx := n.Ctx(); ctx != nil {
		ctx.StartDragToggle(kit.DragGroupToggle, boolInt(n.Value != 0))
	}
	return 1
}

func (b *boolWidget) Release(e *kit.InputEvent) int {
	n := b.BaseWidget()
	if n.Flags&kit.NFHTML != 0 && e.Inside && n.Enabled() {
		boolToggle(n)
	}
	kit.Invalidate(n)
	return 1
}

func (b *Checkbox) Measure(rd *kit.Renderer) (int, int) {
	n := b.BaseWidget()
	w := kit.IRound(0.7 * float32(rd.Unit())) // the box alone
	if n.Label != "" {
		w = rd.Unit() + int(rd.TextWidth(n.Label, false)) + rd.Pad()
	}
	return w, rd.Unit()
}

func (b *Checkbox) Draw(rd *kit.Renderer) {
	n := b.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	if n.Value != 0 {
		st |= kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Option, st)
	rd.WidgetOptionbut(&w, &r, st)
	tc := w.Text // widget_state: text_sel when checked
	if !n.Enabled() {
		tc[3] /= 2
	}
	// widget_optionbut set the text space; BUT_NO_TEXT_PADDING: nothing more
	rd.TextInPad(r, n.Label, tc, kit.AlignLeft, false, 0)
}

func (b *Toggle) Draw(rd *kit.Renderer) {
	n := b.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := kit.StateOf(n)
	on := n.Value != 0
	if on && n.Flags&kit.NFEmboss != 0 {
		st |= kit.STSelect
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Toggle, st)
	drawFlatOrEmbossed(rd, n, &w, r, st)
	icon := n.Icon
	if on && n.IconOn != 0 {
		icon = n.IconOn
	}
	tc := rd.Theme.Text
	if n.Flags&kit.NFEmboss != 0 {
		tc = w.Text
	}
	// widget_draw_icon: toggles not selected and not hovered draw at alpha 0.75
	dim := !on && st&kit.STHover == 0 && n.IconOn == 0
	if dim {
		tc[3] = uint8(float32(tc[3]) * 0.75)
	}
	alpha := kit.AlphaOr(n, 1, 0.5)
	if icon != 0 && n.Label == "" {
		if dim {
			rd.Icon(icon, float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5, &tc, alpha, 0)
		} else {
			rd.Icon(icon, float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
		}
	} else {
		rd.TextIcon(r, n.Label, icon, tc, kit.AlignCenter, n.Enabled())
	}
}

func (b *Decorator) Measure(rd *kit.Renderer) (int, int) {
	return rd.Unit(), rd.Unit()
}

func (b *Decorator) Draw(rd *kit.Renderer) {
	n := b.BaseWidget()
	name := "DECORATE"
	if n.Value != 0 {
		name = "DECORATE_KEYFRAME"
	}
	c := rd.Theme.Text
	if n.Hovered() {
		c[3] = uint8(255 * 0.6)
	} else {
		c[3] = uint8(255 * 0.4)
	}
	if n.Value != 0 {
		rd.Icon(kit.IconsLookup(name), float32(n.X)+float32(n.W)*0.5, float32(n.Y)+float32(n.H)*0.5, nil,
			kit.AlphaOr(n, 1, 0.5), 0)
	} else {
		rd.Icon(kit.IconsLookup(name), float32(n.X)+float32(n.W)*0.5, float32(n.Y)+float32(n.H)*0.5, &c,
			kit.AlphaOr(n, 1, 0.5), 0)
	}
}

// boolInt is the kernel's btoi.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (*Decorator) ContextItems() []kit.MenuItem { return nil }

type Button struct{ kit.Base }
type boolWidget struct{ kit.Base }
type Checkbox struct{ boolWidget }
type Toggle struct{ boolWidget }
type Decorator struct{ boolWidget }

func (*Button) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "button", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive}
}
func (*Checkbox) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "checkbox", A11yRole: kit.RoleCheckbox, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle}
}
func (*Toggle) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "toggle", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle}
}
func (*Decorator) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "decorator", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle}
}
func (b *Button) Measure(rd *kit.Renderer) (int, int) { return buttonMeasure(rd, &b.Base, b.Text) }
func (b *Toggle) Measure(rd *kit.Renderer) (int, int) { return buttonMeasure(rd, &b.Base, b.Label) }
func (b *boolWidget) Activate()                       { boolToggle(b.BaseWidget()) }
