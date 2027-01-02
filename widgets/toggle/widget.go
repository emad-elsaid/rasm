// SPDX-License-Identifier: GPL-3.0-or-later

// Package toggle provides buttons that stay pressed while selected.
package toggle

import (
	"image"
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	picture "github.com/emad-elsaid/rasm/widgets/image"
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
	Icon   icons.Icon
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
	b.Label.Meta.SetDecorative()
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

// DrawTree uses the alternate icon when on and dims only the icon when idle.
func (b *Toggle) DrawTree(rd *rasm.Renderer) {
	defer b.Label.UseScale(rd)()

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

	icon := b.Icon
	if on && !b.IconOn.IsZero() {
		icon = b.IconOn
	}

	if b.Label.Visible() {
		r = picture.DrawIcon(rd, r, icon, b.Label.String, w.Text, picture.ChoiceAlpha(icon, st))
	}

	b.drawLabel(rd, r.Min.X-b.X, w.Text, rasm.AlignCenter)
}

// Metadata exposes a value button in the toggle drag group.
func (*Toggle) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "toggle",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.FlagInteractive | rasm.FlagBoundedTree,
	}
}

// Layout reserves space for the label and its icon or switch.
func (b *Toggle) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	defer b.Label.UseScale(rd)()

	if !b.Switch {
		return button.Measure(rd, &b.Label, b.Icon)
	}

	width, height = b.Label.CaptionSize(rd)

	unit := rd.LayoutUnit()
	if width == 0 {
		return 2 * unit, unit
	}

	track := scalar.IRound(1.6 * float32(rd.Unit()))

	return float32(track+2*rd.Pad()) + width, max(unit, height)
}

// Placed reserves damage for either icon when the control is squeezed.
func (b *Toggle) Placed(rd *rasm.Renderer) {
	defer b.Label.UseScale(rd)()

	b.Meta.Overhang = picture.IconOverhang(rd, b.W, b.H)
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

	b.drawLabel(rd, scalar.IRound(1.6*u), w.Text, rasm.AlignLeft)
}

func (b *Toggle) drawLabel(rd *rasm.Renderer, offset int, ink color.NRGBA, align int) {
	pad := rd.Pad()
	box := rasm.Pixels(b.X+pad+offset, b.Y, b.W-2*pad-offset, b.H)
	b.Label.DrawIn(rd, box, ink, align, 0)
}
