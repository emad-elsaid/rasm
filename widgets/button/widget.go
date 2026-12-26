// SPDX-License-Identifier: GPL-3.0-or-later

// Package button provides clickable buttons with text, icons or images.
package button

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Button fires a click on release inside its bounds or on Enter.
type Button struct {
	rasm.Base
	tooltip.Support
	caption text.Text
	rasm.ImageData
	Relief
	Label         string
	Icon          icons.Icon
	OnClick       func()
	activeDefault bool
	passEnter     bool
}

// New runs OnClick when released over the button.
func New(title string, o Opt) *Button {
	n := &Button{Icon: o.Icon, passEnter: o.PassEnter}
	rasm.InitBase(n, &n.ImageData, &n.Relief)

	n.caption.InitCaption(&n.Base)
	n.SetText(title)
	o.Apply(n)
	n.SetTooltip(o.Tooltip)

	if o.Flat {
		n.SetEmboss(false)
	}

	if o.OnClick != nil {
		rasm.On(n, rasm.Handlers{Click: o.OnClick})
	}

	return n
}

// DisplayText returns the button caption.
func (b *Button) DisplayText() string {
	return b.caption.Text
}

// SetText replaces the caption and requests layout.
func (b *Button) SetText(s string) {
	b.caption.SetText(s)
}

// SetIcon selects the leading icon.
func (b *Button) SetIcon(icon icons.Icon) {
	b.Icon = icon
	b.Relayout()
	b.Invalidate()
}

// LabelValue returns the accessible label separate from the caption.
func (b *Button) LabelValue() string {
	return b.Label
}

// SetLabel sets the accessible label without changing the displayed caption.
func (b *Button) SetLabel(s string) {
	b.Label = s
	b.Relayout()
	b.Invalidate()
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
func (b *Button) Press(e *input.Event) int {
	b.Invalidate()

	return 1
}

// Release fires a click only if the pointer is still inside.
func (b *Button) Release(e *input.Event) int {
	if e.Inside {
		b.click()
	}

	return 1
}

// Key fires a click on Return or keypad Enter.
func (b *Button) Key(e *input.Event) int {
	if b.passEnter {
		return 0
	}

	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter") {
		b.click()

		return 1
	}

	return 0
}

// Arrange fits the caption to the control.
func (b *Button) Arrange(rd *rasm.Renderer) {
	b.caption.Fit(rd)
}

// DrawRow paints the caption on a list row supplied by the parent.
func (b *Button) DrawRow(rd *rasm.Renderer, ink [4]uint8) {
	b.caption.Present(rasm.NodeRect(b), b.caption.Text, b.Icon, ink, rasm.AlignLeft)
	rasm.DrawTree(&b.caption, rd)
}

// DrawCaption paints the button's centered caption on a shared toolbar background.
func (b *Button) DrawCaption(rd *rasm.Renderer, ink [4]uint8) {
	b.caption.Paint(rd, rasm.NodeRect(b), b.caption.Text, ink, rasm.AlignCenter, 0)
}

// Draw paints the button with an image in preference to text.
func (b *Button) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)

	if b.Pressed() {
		st = (st &^ rasm.STHover) | rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Regular, st)
	if b.Emboss {
		DrawBackground(rd, &w, r, st, b.Corners)
	}

	if rasm.NodeHasImage(b) { // Use the image even before its size is known.
		rd.DrawNodeImage(&b.Base, r, rasm.AlphaOr(b, 1, 0.5))

		r = image.Rectangle{}
	}

	b.caption.Present(r, b.caption.Text, b.Icon, w.Text, rasm.AlignCenter)
}

// WidgetInfo identifies a clickable button without a value.
func (*Button) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "button", A11yRole: rasm.RoleButton, Flags: rasm.ClsInteractive}
}

// Measure sizes to the image if present, otherwise to the button text.
func (b *Button) Measure(rd *rasm.Renderer) (float32, float32) {
	if iw, ih, ok := b.ImageSize(); ok { // The image replaces the text.
		return float32(iw) + rd.LayoutPad(), max(rd.LayoutUnit(), float32(ih)+rd.LayoutPad()/2)
	}

	return Measure(rd, b.caption.Text, b.Icon)
}

func (b *Button) click() {
	if b.Enabled() {
		if b.OnClick != nil {
			b.OnClick()
		}

		rasm.Emit(&b.Base, rasm.EvClick, nil, 0, 0)
	}
}

// Measure sizes a button or toggle to its label and icon.
func Measure(rd *rasm.Renderer, s string, icon icons.Icon) (float32, float32) {
	w := rd.LayoutUnit()
	if s != "" {
		w = max(text.Width(rd, s, icon)+2*rd.LayoutUnit(), 3*rd.LayoutUnit())
	}

	return w, rd.LayoutUnit()
}

// Embossed reports whether the button draws a raised background.
func (v *Relief) Embossed() bool {
	return v.Emboss
}

// Relief controls the raised background on buttons and toggles.
type Relief struct {
	rasm.Binding
	Emboss bool
}

// SetEmboss toggles the raised or recessed control background.
func (v *Relief) SetEmboss(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Emboss, on, false)
}

// AttachTo initializes the component when its owner is constructed.
func (v *Relief) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	v.Emboss = true
}

// DrawBackground paints the button surface and omits idle flat buttons.
func DrawBackground(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, state, corners int) {
	p := rd.Shape(rect, corners, rd.WidgetRadius(w), w)

	if state&rasm.STNoEmboss != 0 {
		if state&(rasm.STHover|rasm.STSelect) == 0 {
			return
		}

		p.Outline = [4]float32{}
	}

	if state&(rasm.STAlignDown|rasm.STNoEmboss) != 0 {
		p.Emboss = [4]float32{}
	}

	rd.R.WidgetBase(&p)
}
