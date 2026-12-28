// SPDX-License-Identifier: GPL-3.0-or-later

// Package toggle provides buttons that stay pressed while selected.
package toggle

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Toggle displays a boolean value as a button with optional paired icons.
type Toggle struct {
	rasm.Base
	tooltip.Support
	checkbox.Boolean

	Label  text.Text
	Flat   bool
	IconOn icons.Icon
	Switch bool
}

// Init binds the toggle at its final address.
func (b *Toggle) Init() {
	if b.Widget() != nil {
		return
	}

	rasm.InitBase(b, &b.Boolean)
	b.Configure()
	b.Label.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Toggle) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (b *Toggle) Child(i int) rasm.Widget {
	if i == 0 {
		return &b.Label
	}

	return nil
}

// Embossed reports whether the toggle draws a raised background.
func (b *Toggle) Embossed() bool {
	return !b.Flat
}

// SetEmboss toggles the raised background.
func (b *Toggle) SetEmboss(on bool) {
	b.UpdateStyle(&b.Flat, !on, false)
}

// Arrange fits the caption to the control.
func (b *Toggle) Arrange(rd *rasm.Renderer) {
	b.Label.Fit(rd)
}

// Draw uses the alternate icon when on and dims only the icon when idle.
func (b *Toggle) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)
	on := b.Value != 0

	if on {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Toggle, st)
	if b.Switch {
		b.drawSwitch(rd, r, w, on)

		return
	}

	if !b.Flat {
		button.DrawBackground(rd, &w, r, st, b.Corners)
	}

	icon := &b.Label.Icon
	if on && !b.IconOn.IsZero() {
		icon = &b.IconOn
	}

	b.Label.Choice(r, icon, w.Text, rasm.AlignCenter, st)
}

// WidgetInfo exposes a value button in the toggle drag group.
func (*Toggle) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "toggle",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.ClsInteractive | rasm.ClsValue,
	}
}

// Measure uses the label for text sizing unless an image replaces it.
func (b *Toggle) Measure(rd *rasm.Renderer) (width, height float32) {
	if b.Switch {
		return 2*rd.LayoutUnit() + b.Label.Width(rd, b.Label.String), rd.LayoutUnit()
	}

	return button.Measure(rd, &b.Label)
}

// SetIconOn selects the active icon, or the zero value to reuse the normal icon.
func (b *Toggle) SetIconOn(id icons.Icon) {
	b.IconOn = id
	b.Invalidate()
}

// LabelValue returns the control's label.
func (b *Toggle) LabelValue() string {
	return b.Label.String
}

func (b *Toggle) drawSwitch(rd *rasm.Renderer, r image.Rectangle, w theme.WCol, on bool) {
	u := min(float32(rd.Unit()), float32(r.Dy()), float32(r.Dx())/1.6)
	rad := u * .36
	x, y := float32(r.Min.X), float32(r.Min.Y+r.Max.Y)/2
	f := rd.Tween("thumb", float32(scalar.Btoi(on)), rd.Theme.Motion.Switch)
	rd.RoundBox(x, y-rad, 1.6*u, 2*rad, rad, rasm.CnrAll, colors.RGBA(w.Inner))
	rd.R.Circle(x+rad+f*(1.6*u-2*rad), y, rad*.75, 0, colors.RGBA(w.Text))

	r.Min.X += scalar.IRound(1.6 * u)
	b.Label.PresentPadded(r, w.Text, rasm.AlignLeft, rd.Pad())
}
