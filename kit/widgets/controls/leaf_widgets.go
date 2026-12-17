// Leaf widgets: button, checkbox, toggle and decorator, with
// the shared boolean value behavior. Faithful port of kit_widgets.c's
// progress and Button/Toggle/Checkbox/Decorator sections.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package controls

import "github.com/emad-elsaid/bui-go/kit"

// -- button ------------------------------------------------------------

func buttonMeasure(rd *kit.Renderer, s string, icon int) (int, int) {
	w := rd.Unit()
	if s != "" {
		w = max(int(rd.ContentWidth(s, icon, false))+2*rd.Unit(), 3*rd.Unit())
	}

	return w, rd.Unit()
}

// SetActiveDefault highlights the button as the default action.
func (b *Button) SetActiveDefault(on bool) {
	if b.activeDefault == on {
		return
	}
	b.activeDefault = on
	b.Invalidate()
}

// IsActiveDefault reports whether the button is the default action.
func (b *Button) IsActiveDefault() bool {
	return b.activeDefault
}

// Press requests a redraw to show the pressed state.
func (b *Button) Press(e *kit.InputEvent) int {
	b.Invalidate()

	return 1
}

// Release fires a click only if the pointer is still inside.
func (b *Button) Release(e *kit.InputEvent) int {
	if e.Inside {
		b.click()
	}

	return 1
}

// Key fires a click on Return or keypad Enter.
func (b *Button) Key(e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "KP_Enter") {
		b.click()

		return 1
	}

	return 0
}

// Draw paints the button with an image in preference to text.
func (b *Button) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := kit.StateOf(b)
	if b.Pressed() {
		st = (st &^ kit.STHover) | kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Regular, st)
	if b.Emboss {
		rd.WidgetBut(&w, r, st, b.Corners)
	}
	if kit.NodeHasImage(b) { // button_draw: the image path even before its size is known
		rd.DrawNodeImage(&b.Base, r, kit.AlphaOr(b, 1, 0.5))

		return
	}
	col := rd.Theme.Text
	if b.Emboss {
		col = w.Text
	} else if !b.Enabled() {
		col[3] /= 2
	}
	rd.TextIcon(r, b.Text, b.Icon, col, kit.AlignCenter, b.Enabled())
}

// -- booleans ----------------------------------------------------------

// ToText formats the value as True or False.
func (b *boolWidget) ToText() (string, bool) {
	if b.Value != 0 {
		return "True", true
	}

	return "False", true
}

// FromText recognizes 1/0, true/false, yes/no and on/off.
func (b *boolWidget) FromText(s string) bool {
	if kit.KeysymIs(s, "1") || kit.KeysymIs(s, "true") || kit.KeysymIs(s, "yes") || kit.KeysymIs(s, "on") {
		b.SetValue(1)

		return true
	}
	if kit.KeysymIs(s, "0") || kit.KeysymIs(s, "false") || kit.KeysymIs(s, "no") || kit.KeysymIs(s, "off") {
		b.SetValue(0)

		return true
	}

	return false
}

// StepBy toggles the value regardless of step direction.
func (b *boolWidget) StepBy(dir int) {
	b.Activate()
}

// Reset restores the configured default value.
func (b *boolWidget) Reset() {
	b.SetValue(b.Defval)
}

// HTMLMode reports whether the change waits for a click inside the control.
func (b *boolWidget) HTMLMode() bool {
	return b.HTML
}

// SetHTML switches between toggling on press and toggling on release.
func (b *boolWidget) SetHTML(on bool) {
	if b.HTML == on {
		return
	}
	b.HTML = on
	b.Stale()
	b.Relayout()
	b.Invalidate()
}

// Press starts drag toggling unless HTML mode defers the change to release.
func (b *boolWidget) Press(e *kit.InputEvent) int {
	if b.HTML {
		b.Invalidate()

		return 1
	}
	b.Activate()
	if ctx := b.Ctx(); ctx != nil {
		ctx.StartDragToggle(kit.DragGroupToggle, kit.Btoi(b.Value != 0))
	}

	return 1
}

// Release toggles an enabled HTML control when released inside.
func (b *boolWidget) Release(e *kit.InputEvent) int {
	if b.HTML && e.Inside && b.Enabled() {
		b.Activate()
	}
	b.Invalidate()

	return 1
}

// Measure reserves 0.7 units for an unlabeled box.
func (b *Checkbox) Measure(rd *kit.Renderer) (int, int) {
	w := kit.IRound(0.7 * float32(rd.Unit())) // the box alone
	if b.Label != "" {
		w = rd.Unit() + int(rd.TextWidth(b.Label, false)) + rd.Pad()
	}

	return w, rd.Unit()
}

// Draw checks the box for nonzero values and dims disabled text.
func (b *Checkbox) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := kit.StateOf(b)
	if b.Value != 0 {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Option, st)
	rd.WidgetOptionbut(&w, &r, st)
	// widget_optionbut set the text space; BUT_NO_TEXT_PADDING: nothing more
	rd.TextInPad(r, b.Label, w.Text, kit.AlignLeft, false, 0)
}

// Draw uses the alternate icon when on and dims only the icon when idle.
func (b *Toggle) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := kit.StateOf(b)
	on := b.Value != 0
	if on {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Toggle, st)
	if b.Emboss {
		rd.WidgetBut(&w, r, st, b.Corners)
	}
	icon := b.Icon
	if on && b.IconOn != 0 {
		icon = b.IconOn
	}
	tc := rd.Theme.Text
	if b.Emboss {
		tc = w.Text
	} else if !b.Enabled() {
		tc[3] /= 2
	}
	rd.ChoiceTextIcon(r, b.Label, icon, tc, kit.AlignCenter, st)
}

// Measure reserves a one-unit square for the keyframe icon.
func (b *Decorator) Measure(rd *kit.Renderer) (int, int) {
	return rd.Unit(), rd.Unit()
}

// Draw shows a keyframe for nonzero values and a dim placeholder otherwise.
func (b *Decorator) Draw(rd *kit.Renderer) {
	name := "DECORATE"
	if b.Value != 0 {
		name = "DECORATE_KEYFRAME"
	}
	c := rd.Theme.Text
	if b.Hovered() {
		c[3] = uint8(255 * 0.6)
	} else {
		c[3] = uint8(255 * 0.4)
	}
	if b.Value != 0 {
		rd.Icon(kit.IconsLookup(name), float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, nil,
			kit.AlphaOr(b, 1, 0.5), 0)
	} else {
		rd.Icon(kit.IconsLookup(name), float32(b.X)+float32(b.W)*0.5, float32(b.Y)+float32(b.H)*0.5, &c,
			kit.AlphaOr(b, 1, 0.5), 0)
	}
}

// ContextItems provides no additional keyframe menu actions.
func (*Decorator) ContextItems() []kit.MenuItem {
	return nil
}

type (
	// Button fires a click on release inside its bounds or on Enter.
	Button struct {
		kit.Base
		kit.ImageData
		kit.LabelText
		kit.Caption
		kit.LeadingIcon
		kit.Relief
		OnClick       func()
		activeDefault bool
	}
	boolWidget struct {
		kit.Base
		kit.Scalar
		HTML bool
	}
	// Checkbox shows a boolean value beside an optional label.
	Checkbox struct {
		boolWidget
		kit.LabelText
	}
	// Toggle displays a boolean value as a button with optional paired icons.
	Toggle struct {
		boolWidget
		kit.LabelText
		kit.LeadingIcon
		kit.Relief
		IconOn int
	}
	// Decorator uses a keyframe icon as a boolean control.
	Decorator struct{ boolWidget }
)

// WidgetInfo identifies a clickable button without a value.
func (*Button) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "button", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive}
}

// WidgetInfo places the checkbox in the shared toggle drag group.
func (*Checkbox) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "checkbox",
		A11yRole:  kit.RoleCheckbox,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}

// WidgetInfo exposes a value button in the toggle drag group.
func (*Toggle) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "toggle",
		A11yRole:  kit.RoleButton,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}

// WidgetInfo groups the keyframe button with other draggable toggles.
func (*Decorator) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "decorator",
		A11yRole:  kit.RoleButton,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}

// Measure sizes to the image if present, otherwise to the button text.
func (b *Button) Measure(rd *kit.Renderer) (int, int) {
	if iw, ih, ok := b.ImageSize(); ok { // Tk Button(image=): the image replaces the text
		return iw + rd.Pad(), max(rd.Unit(), ih+rd.Pad()/2)
	}

	return buttonMeasure(rd, b.Text, b.Icon)
}

// buttonClick is button_click.
func (b *Button) click() {
	if b.Enabled() {
		if b.OnClick != nil {
			b.OnClick()
		}
		kit.Emit(&b.Base, kit.EvClick, nil, 0, 0)
	}
}

// Measure uses the label for text sizing unless an image replaces it.
func (b *Toggle) Measure(rd *kit.Renderer) (int, int) {
	return buttonMeasure(rd, b.Label, b.Icon)
}

// Activate flips the current boolean value.
func (b *boolWidget) Activate() {
	b.SetValue(kit.Btof(b.Value == 0))
}

// SetIconOnName looks up the icon shown when the toggle is active.
func (b *Toggle) SetIconOnName(name string) {
	b.Stale()
	b.SetIconOn(kit.IconsLookup(name))
}

// SetIconOn selects the active icon, or zero to reuse the normal icon.
func (b *Toggle) SetIconOn(id int) {
	b.IconOn = id
	b.Invalidate()
}
