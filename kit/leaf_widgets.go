// Leaf widgets: progress, button, checkbox, toggle and decorator, with
// the shared boolean value behavior. Faithful port of kit_widgets.c's
// progress and Button/Toggle/Checkbox/Decorator sections.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// stateOf is state_of: the theme state flags for a widget.
func stateOf(n *Node) int {
	st := 0
	if !n.Enabled() {
		st |= STDisabled
	} else if n.Hovered() {
		st |= STHover
	}
	if n.Flags&NFEmboss == 0 {
		st |= STNoEmboss
	}
	if n.Flags&(NFSelected|NFSelect) != 0 {
		st = (st &^ STHover) | STSelect // part of a multi-drag, or held
	}
	if n.Flags&NFActiveDefault != 0 {
		st |= STActiveDefault
	}
	// aligned column: only the bottom button draws the emboss
	if n.Parent != nil && n.Parent.Flags&NFAlign != 0 && n.Corners&(CnrBL|CnrBR) == 0 &&
		sameClass(n.Parent, columnClass) {
		st |= STAlignDown
	}
	return st
}

// buttonClick is button_click.
func buttonClick(n *Node) {
	if n.Enabled() {
		if n.OnClick != nil {
			n.OnClick(n)
		}
		emit(n, EvClick, nil, 0, 0)
	}
}

// -- progress ----------------------------------------------------------

func (rd *Renderer) progressMeasure(n *Node) (int, int) { return 6 * Unit(), Unit() }

func (rd *Renderer) progressDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	st := 0
	if !n.Enabled() {
		st = STDisabled
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Progress, st)
	rd.WidgetProgress(&w, r, n.Corners, float32(n.Factor))
	if n.Text != "" {
		rd.TextIn(r, n.Text, w.Text, AlignCenter, false)
	}
}

// -- button ------------------------------------------------------------

func (rd *Renderer) buttonMeasure(n *Node) (int, int) {
	if iw, ih, ok := nodeImageSize(n); ok { // Tk Button(image=): the image replaces the text
		return iw + Pad(), max(Unit(), ih+Pad()/2)
	}
	s := n.Label
	if sameClass(n, buttonClass) {
		s = n.Text
	}
	w := Unit()
	if s != "" {
		w = max(int(rd.ContentWidth(s, n.Icon, false))+2*Unit(), 3*Unit())
	}
	return w, Unit()
}

func buttonPress(n *Node, e *InputEvent) int {
	invalidate(n) // pressed look
	return 1
}

func buttonRelease(n *Node, e *InputEvent) int {
	if e.Inside {
		buttonClick(n)
	}
	return 1
}

func buttonKey(n *Node, e *InputEvent) int {
	if keysymIs(e.Keysym, "Return") || keysymIs(e.Keysym, "KP_Enter") {
		buttonClick(n)
		return 1
	}
	return 0
}

func (rd *Renderer) drawFlatOrEmbossed(n *Node, w *WCol, r Rect, st int) {
	// EmbossType::None draws no backdrop; hover shows in the icon's alpha
	if n.Flags&NFEmboss != 0 {
		rd.WidgetBut(w, r, st, n.Corners)
	}
}

func (rd *Renderer) buttonDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	st := stateOf(n)
	if n.Pressed() {
		st = (st &^ STHover) | STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Regular, st)
	rd.drawFlatOrEmbossed(n, &w, r, st)
	if nodeImageRef(n) != nil { // button_draw: the image path even before its size is known
		rd.nodeImageDraw(n, r, alphaOr(n, 1, 0.5))
		return
	}
	col := rd.Theme.Text
	if n.Flags&NFEmboss != 0 {
		col = w.Text
	}
	rd.TextIcon(r, n.Text, n.Icon, col, AlignCenter, n.Enabled())
}

func alphaOr(n *Node, on, off float32) float32 {
	if n.Enabled() {
		return on
	}
	return off
}

// -- booleans ----------------------------------------------------------

func boolToText(n *Node) (string, bool) {
	if n.Value != 0 {
		return "True", true
	}
	return "False", true
}

func boolFromText(n *Node, s string) bool {
	if keysymIs(s, "1") || keysymIs(s, "true") || keysymIs(s, "yes") || keysymIs(s, "on") {
		n.SetValue(1)
		return true
	}
	if keysymIs(s, "0") || keysymIs(s, "false") || keysymIs(s, "no") || keysymIs(s, "off") {
		n.SetValue(0)
		return true
	}
	return false
}

func boolToggle(n *Node) {
	if n.Value != 0 {
		n.SetValue(0)
	} else {
		n.SetValue(1)
	}
}

func boolStep(n *Node, dir int) { boolToggle(n) }
func boolReset(n *Node)         { n.SetValue(n.Defval) }

func boolPress(n *Node, e *InputEvent) int {
	if n.Flags&NFHTML != 0 { // browsers toggle on click (release inside)
		invalidate(n)
		return 1
	}
	boolToggle(n)
	if ctx := n.Ctx(); ctx != nil {
		ctx.StartDragToggle(DragGroupToggle, btoi(n.Value != 0))
	}
	return 1
}

func boolRelease(n *Node, e *InputEvent) int {
	if n.Flags&NFHTML != 0 && e.Inside && n.Enabled() {
		boolToggle(n)
	}
	invalidate(n)
	return 1
}

func (rd *Renderer) checkboxMeasure(n *Node) (int, int) {
	w := iround(0.7 * float32(Unit())) // the box alone
	if n.Label != "" {
		w = Unit() + int(rd.TextWidth(n.Label, false)) + Pad()
	}
	return w, Unit()
}

func (rd *Renderer) checkboxDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	st := stateOf(n)
	if n.Value != 0 {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Option, st)
	rd.WidgetOptionbut(&w, &r, st)
	tc := w.Text // widget_state: text_sel when checked
	if !n.Enabled() {
		tc[3] /= 2
	}
	// widget_optionbut set the text space; BUT_NO_TEXT_PADDING: nothing more
	rd.TextInPad(r, n.Label, tc, AlignLeft, false, 0)
}

func (rd *Renderer) toggleDraw(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	st := stateOf(n)
	on := n.Value != 0
	if on && n.Flags&NFEmboss != 0 {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Toggle, st)
	rd.drawFlatOrEmbossed(n, &w, r, st)
	icon := n.Icon
	if on && n.IconOn != 0 {
		icon = n.IconOn
	}
	tc := rd.Theme.Text
	if n.Flags&NFEmboss != 0 {
		tc = w.Text
	}
	// widget_draw_icon: toggles not selected and not hovered draw at alpha 0.75
	dim := !on && st&STHover == 0 && n.IconOn == 0
	if dim {
		tc[3] = uint8(float32(tc[3]) * 0.75)
	}
	alpha := alphaOr(n, 1, 0.5)
	if icon != 0 && n.Label == "" {
		if dim {
			rd.Icon(icon, float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5, &tc, alpha, 0)
		} else {
			rd.Icon(icon, float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
		}
	} else {
		rd.TextIcon(r, n.Label, icon, tc, AlignCenter, n.Enabled())
	}
}

func (rd *Renderer) decoratorMeasure(n *Node) (int, int) { return Unit(), Unit() }

func (rd *Renderer) decoratorDraw(n *Node) {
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
		rd.Icon(IconsLookup(name), float32(n.X)+float32(n.W)*0.5, float32(n.Y)+float32(n.H)*0.5, nil,
			alphaOr(n, 1, 0.5), 0)
	} else {
		rd.Icon(IconsLookup(name), float32(n.X)+float32(n.W)*0.5, float32(n.Y)+float32(n.H)*0.5, &c,
			alphaOr(n, 1, 0.5), 0)
	}
}

// boolBehaviour is the shared boolean value hooks.
type boolBehaviour struct{}

func (boolBehaviour) Press(n *Node, e *InputEvent) int   { return boolPress(n, e) }
func (boolBehaviour) Release(n *Node, e *InputEvent) int { return boolRelease(n, e) }
func (boolBehaviour) ToText(n *Node) (string, bool)      { return boolToText(n) }
func (boolBehaviour) FromText(n *Node, s string) bool    { return boolFromText(n, s) }
func (boolBehaviour) Step(n *Node, dir int)              { boolStep(n, dir) }
func (boolBehaviour) Reset(n *Node)                      { boolReset(n) }
func (boolBehaviour) Activate(n *Node)                   { boolToggle(n) }

// progressBehaviour is the progress class.
type progressBehaviour struct{}

func (progressBehaviour) ClassName() string { return "progress" }
func (progressBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.progressMeasure(n)
}
func (progressBehaviour) Draw(rd *Renderer, n *Node) { rd.progressDraw(n) }

// buttonBehaviour is the button class.
type buttonBehaviour struct{}

func (buttonBehaviour) ClassName() string { return "button" }
func (buttonBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.buttonMeasure(n)
}
func (buttonBehaviour) Draw(rd *Renderer, n *Node)         { rd.buttonDraw(n) }
func (buttonBehaviour) Press(n *Node, e *InputEvent) int   { return buttonPress(n, e) }
func (buttonBehaviour) Release(n *Node, e *InputEvent) int { return buttonRelease(n, e) }
func (buttonBehaviour) Key(n *Node, e *InputEvent) int     { return buttonKey(n, e) }

// checkboxBehaviour is the checkbox class.
type checkboxBehaviour struct{ boolBehaviour }

func (checkboxBehaviour) ClassName() string { return "checkbox" }
func (checkboxBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.checkboxMeasure(n)
}
func (checkboxBehaviour) Draw(rd *Renderer, n *Node) { rd.checkboxDraw(n) }

// toggleBehaviour is the toggle class.
type toggleBehaviour struct{ boolBehaviour }

func (toggleBehaviour) ClassName() string { return "toggle" }
func (toggleBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.buttonMeasure(n)
}
func (toggleBehaviour) Draw(rd *Renderer, n *Node) { rd.toggleDraw(n) }

// decoratorBehaviour is the decorator class.
type decoratorBehaviour struct{ boolBehaviour }

func (decoratorBehaviour) ClassName() string { return "decorator" }
func (decoratorBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.decoratorMeasure(n)
}
func (decoratorBehaviour) Draw(rd *Renderer, n *Node)      { rd.decoratorDraw(n) }
func (decoratorBehaviour) ContextItems(n *Node) []MenuItem { return nil }

var (
	progressClass = NewClass(progressBehaviour{}, ClassMeta{Name: "progress", A11yRole: RoleProgress})
	buttonClass   = NewClass(buttonBehaviour{}, ClassMeta{
		Name: "button", A11yRole: RoleButton, Flags: ClsInteractive,
	})
	checkboxClass = NewClass(checkboxBehaviour{}, ClassMeta{
		Name: "checkbox", A11yRole: RoleCheckbox, Flags: ClsInteractive | ClsValue, DragGroup: DragGroupToggle,
	})
	toggleClass = NewClass(toggleBehaviour{}, ClassMeta{
		Name: "toggle", A11yRole: RoleButton, Flags: ClsInteractive | ClsValue, DragGroup: DragGroupToggle,
	})
	decoratorClass = NewClass(decoratorBehaviour{}, ClassMeta{
		Name: "decorator", A11yRole: RoleButton, Flags: ClsInteractive | ClsValue, DragGroup: DragGroupToggle,
	})
)

func init() {
	RegisterClass(progressClass)
	RegisterClass(buttonClass)
	RegisterClass(checkboxClass)
	RegisterClass(toggleClass)
	RegisterClass(decoratorClass)
}
