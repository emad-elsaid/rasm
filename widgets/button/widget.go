// SPDX-License-Identifier: GPL-3.0-or-later

// Package button provides clickable buttons with text, icons or images.
package button

import (
	"image"
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/theme"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Button fires a click on release inside its bounds or on Enter.
type Button struct {
	rasm.Base
	tooltip.Support
	rasm.ImageData
	text.Text

	Icon          icons.Icon
	Label         string
	OnClick       rasm.ClickAction
	art           rasm.ChildList
	Flat          bool
	PassEnter     bool
	activeDefault bool
}

// Init binds the button and its decorative caption at their final addresses.
func (b *Button) Init() {
	rasm.InitBase(b, &b.ImageData, &b.OnClick, &b.art)
	b.Text.Meta.SetDecorative()

	b.Align = rasm.AlignCenter
	b.Padding = text.ThemePadding
	b.InvalidateContent()
}

// InvalidateContent adds a leading image when the button first receives an icon.
func (b *Button) InvalidateContent() {
	if !b.Icon.IsZero() && b.art.ChildCount() == 0 {
		icon := &picture.Image{Icon: b.Icon}
		if b.art.Add(icon) {
			icon.Meta.SetDecorative()
		}
	} else if icon := rasm.As[*picture.Image](b.art.Child(0)); icon != nil {
		icon.Icon = b.Icon
	}
}

// ChildCount includes the caption even when an image covers it.
func (b *Button) ChildCount() int {
	return 1 + b.art.ChildCount()
}

// Child returns the button's permanent caption at index zero.
func (b *Button) Child(i int) rasm.Widget {
	if i == 0 {
		return &b.Text
	}

	return b.art.Child(i - 1)
}

// Embossed reports whether the button draws a raised background.
func (b *Button) Embossed() bool {
	return !b.Flat
}

// SetEmboss toggles the raised background.
func (b *Button) SetEmboss(on bool) {
	b.UpdateStyle(&b.Flat, !on, false)
}

// LabelValue returns the accessible label separate from the caption.
func (b *Button) LabelValue() string {
	return b.Label
}

// SetColor sets the shared foreground of the caption and leading icon.
func (b *Button) SetColor(c color.NRGBA) {
	b.Text.SetColor(c)
	b.art.ChildBase(0).Invalidate()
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

// Release fires a click only when the button is still under the pointer.
func (b *Button) Release(e *input.Event) int {
	if e.Inside {
		if ctx := b.Ctx(); ctx != nil && ctx.Grab == &b.Base && ctx.GrabHitAt(e.X, e.Y) != &b.Base {
			return 1
		}

		b.click()
	}

	return 1
}

// Key fires a click on Return or keypad Enter.
func (b *Button) Key(e *input.Event) int {
	if b.PassEnter {
		return 0
	}

	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "KP_Enter") {
		b.click()

		return 1
	}

	return 0
}

// DrawRow paints the caption on a list row supplied by the parent.
func (b *Button) DrawRow(rd *rasm.Renderer, ink color.NRGBA) {
	r := picture.DrawIcon(rd, rasm.NodeRect(b).Add(rd.Offset()), b.Icon, b.String, ink, rasm.AlphaOr(b, 1, 0.5))
	b.DrawIn(rd, r, ink, rasm.AlignLeft, rd.Pad())
}

// DrawCaption paints the button's centered caption on a shared toolbar background.
func (b *Button) DrawCaption(rd *rasm.Renderer, ink color.NRGBA) {
	b.DrawIn(rd, rasm.NodeRect(&b.Text).Add(rd.Offset()), ink, rasm.AlignCenter, 0)
}

// Draw paints the button surface and selects the caption and icon color.
func (b *Button) Draw(rd *rasm.Renderer) {
	r := rd.Bounds.Pixels()
	st := rasm.StateOf(b)

	if b.Pressed() {
		st = (st &^ rasm.STHover) | rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Regular, st)
	if b.Embossed() {
		rd.Background = w.Inner
		DrawBackground(rd, &w, r, st, rd.Bounds.Corners)
	}

	if b.HasImage() {
		rd.DrawNodeImage(&b.ImageData, r, rasm.AlphaOr(b, 1, 0.5))

		return
	}

	rd.Foreground = w.Text

	switch {
	case b.Color != nil:
		rd.Foreground = *b.Color
	case st&rasm.STDisabled != 0 && b.Flat:
		rd.Foreground = rd.Theme.Text
	case st&rasm.STDisabled != 0:
		rd.Foreground = rasm.WidgetState(&rd.Theme.Regular, st&^rasm.STDisabled).Text
	}
}

// Metadata identifies a clickable button without a value.
func (*Button) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "button", A11yRole: a11y.RoleButton, Flags: rasm.ClsInteractive}
}

// Layout sizes to the image if present, otherwise to the button text.
func (b *Button) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	width, height = Measure(rd, &b.Text, b.Icon)
	if iw, ih, ok := b.ImageSize(); ok {
		width, height = float32(iw)+rd.LayoutPad(), max(rd.LayoutUnit(), float32(ih)+rd.LayoutPad()/2)
	}

	cw, ch := c.Clamp(width, height)
	if b.HasImage() {
		cw, ch = 0, 0
	}

	left := float32(0)

	if icon := rasm.As[*picture.Image](b.art.Child(0)); icon != nil && icon.Parent() == &b.Base {
		size := float32(rd.IconSize())
		if b.Icon.IsZero() || cw <= 0 || ch <= 0 || !b.Text.Visible() {
			size = 0
		}

		x := picture.IconCX(rd, rasm.R(0, 0, cw, ch).Snap(), b.String)
		rd.Place(rasm.Layout(icon, rd, rasm.Tight(size, ch)), x-size/2, 0)

		if size > 0 && b.String != "" {
			left = float32(picture.LabelInset(rd))
		}
	}

	rd.Place(rasm.Layout(&b.Text, rd, rasm.Tight(max(0, cw-left), ch)), left, 0)

	return width, height
}

func (b *Button) click() {
	if b.Ctx() == nil {
		rasm.Click(b)

		return
	}

	if b.Enabled() {
		rasm.Emit(&b.Base, rasm.EvClick, nil, 0, 0)
	}
}

// Measure sizes a button or toggle to its label and icon.
func Measure(rd *rasm.Renderer, caption *text.Text, icon icons.Icon) (width, height float32) {
	width, height = rd.LayoutUnit(), rd.LayoutUnit()
	if caption.Visible() && caption.String != "" {
		height = max(height, rd.LineHeight())
		width = max(
			caption.Width(rd, caption.String)+picture.IconWidth(rd, icon, caption.String)+2*rd.LayoutUnit(),
			3*rd.LayoutUnit(),
		)
	}

	return width, height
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
