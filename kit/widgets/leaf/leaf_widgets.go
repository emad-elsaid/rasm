// Leaf widgets: progress, button, checkbox, toggle and decorator, with
// the shared boolean value behavior. Faithful port of kit_widgets.c's
// progress and Button/Toggle/Checkbox/Decorator sections.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package leaf

import "github.com/emad-elsaid/bui-go/kit"

// buttonClick is button_click.
func buttonClick(n *kit.Node) {
	if n.Enabled() {
		if n.OnClick != nil {
			n.OnClick(n)
		}
		kit.Emit(n, kit.EvClick, nil, 0, 0)
	}
}

// -- progress ----------------------------------------------------------

func progressMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return 6 * kit.Unit(), kit.Unit() }

func progressDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Progress, st)
	rd.WidgetProgress(&w, r, n.Corners, float32(n.Factor))
	if n.Text != "" {
		rd.TextIn(r, n.Text, w.Text, kit.AlignCenter, false)
	}
}

// -- button ------------------------------------------------------------

func buttonMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if iw, ih, ok := kit.NodeImageSize(n); ok { // Tk Button(image=): the image replaces the text
		return iw + kit.Pad(), max(kit.Unit(), ih+kit.Pad()/2)
	}
	s := n.Label
	if n.Has(kit.CapButtonText) {
		s = n.Text
	}
	w := kit.Unit()
	if s != "" {
		w = max(int(rd.ContentWidth(s, n.Icon, false))+2*kit.Unit(), 3*kit.Unit())
	}
	return w, kit.Unit()
}

func buttonPress(n *kit.Node, e *kit.InputEvent) int {
	kit.Invalidate(n) // pressed look
	return 1
}

func buttonRelease(n *kit.Node, e *kit.InputEvent) int {
	if e.Inside {
		buttonClick(n)
	}
	return 1
}

func buttonKey(n *kit.Node, e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter") {
		buttonClick(n)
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

func buttonDraw(rd *kit.Renderer, n *kit.Node) {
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

func boolToText(n *kit.Node) (string, bool) {
	if n.Value != 0 {
		return "True", true
	}
	return "False", true
}

func boolFromText(n *kit.Node, s string) bool {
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

func boolStep(n *kit.Node, dir int) { boolToggle(n) }
func boolReset(n *kit.Node)         { n.SetValue(n.Defval) }

func boolPress(n *kit.Node, e *kit.InputEvent) int {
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

func boolRelease(n *kit.Node, e *kit.InputEvent) int {
	if n.Flags&kit.NFHTML != 0 && e.Inside && n.Enabled() {
		boolToggle(n)
	}
	kit.Invalidate(n)
	return 1
}

func checkboxMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	w := kit.IRound(0.7 * float32(kit.Unit())) // the box alone
	if n.Label != "" {
		w = kit.Unit() + int(rd.TextWidth(n.Label, false)) + kit.Pad()
	}
	return w, kit.Unit()
}

func checkboxDraw(rd *kit.Renderer, n *kit.Node) {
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

func toggleDraw(rd *kit.Renderer, n *kit.Node) {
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

func decoratorMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return kit.Unit(), kit.Unit() }

func decoratorDraw(rd *kit.Renderer, n *kit.Node) {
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

// boolBehaviour is the shared boolean value hooks.
type boolBehaviour struct{}

func (boolBehaviour) Press(n *kit.Node, e *kit.InputEvent) int   { return boolPress(n, e) }
func (boolBehaviour) Release(n *kit.Node, e *kit.InputEvent) int { return boolRelease(n, e) }
func (boolBehaviour) ToText(n *kit.Node) (string, bool)          { return boolToText(n) }
func (boolBehaviour) FromText(n *kit.Node, s string) bool        { return boolFromText(n, s) }
func (boolBehaviour) Step(n *kit.Node, dir int)                  { boolStep(n, dir) }
func (boolBehaviour) Reset(n *kit.Node)                          { boolReset(n) }
func (boolBehaviour) Activate(n *kit.Node)                       { boolToggle(n) }

// progressBehaviour is the progress class.
type progressBehaviour struct{}

func (progressBehaviour) ClassName() string { return "progress" }
func (progressBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return progressMeasure(rd, n)
}
func (progressBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { progressDraw(rd, n) }

// buttonBehaviour is the button class.
type buttonBehaviour struct{}

func (buttonBehaviour) ClassName() string { return "button" }
func (buttonBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return buttonMeasure(rd, n)
}
func (buttonBehaviour) Draw(rd *kit.Renderer, n *kit.Node)         { buttonDraw(rd, n) }
func (buttonBehaviour) Press(n *kit.Node, e *kit.InputEvent) int   { return buttonPress(n, e) }
func (buttonBehaviour) Release(n *kit.Node, e *kit.InputEvent) int { return buttonRelease(n, e) }
func (buttonBehaviour) Key(n *kit.Node, e *kit.InputEvent) int     { return buttonKey(n, e) }

// checkboxBehaviour is the checkbox class.
type checkboxBehaviour struct{ boolBehaviour }

func (checkboxBehaviour) ClassName() string { return "checkbox" }
func (checkboxBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return checkboxMeasure(rd, n)
}
func (checkboxBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { checkboxDraw(rd, n) }

// toggleBehaviour is the toggle class.
type toggleBehaviour struct{ boolBehaviour }

func (toggleBehaviour) ClassName() string { return "toggle" }
func (toggleBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return buttonMeasure(rd, n)
}
func (toggleBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { toggleDraw(rd, n) }

// decoratorBehaviour is the decorator class.
type decoratorBehaviour struct{ boolBehaviour }

func (decoratorBehaviour) ClassName() string { return "decorator" }
func (decoratorBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return decoratorMeasure(rd, n)
}
func (decoratorBehaviour) Draw(rd *kit.Renderer, n *kit.Node)      { decoratorDraw(rd, n) }
func (decoratorBehaviour) ContextItems(n *kit.Node) []kit.MenuItem { return nil }

var (
	progressClass = kit.NewClass(progressBehaviour{}, kit.ClassMeta{Name: "progress", A11yRole: kit.RoleProgress})
	buttonClass   = kit.NewClass(buttonBehaviour{}, kit.ClassMeta{
		Name: "button", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive, Caps: kit.CapButtonText,
	})
	checkboxClass = kit.NewClass(checkboxBehaviour{}, kit.ClassMeta{
		Name: "checkbox", A11yRole: kit.RoleCheckbox, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle,
	})
	toggleClass = kit.NewClass(toggleBehaviour{}, kit.ClassMeta{
		Name: "toggle", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle,
	})
	decoratorClass = kit.NewClass(decoratorBehaviour{}, kit.ClassMeta{
		Name: "decorator", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive | kit.ClsValue, DragGroup: kit.DragGroupToggle,
	})
)
