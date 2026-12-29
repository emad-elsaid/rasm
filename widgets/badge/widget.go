// SPDX-License-Identifier: GPL-3.0-or-later

// Package badge displays short status labels.
package badge

import (
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Badge displays a short status label.
type Badge struct {
	rasm.Base
	tooltip.Support
	text.Text

	BackgroundColor *color.NRGBA // Nil uses the theme fill.
}

// Init binds the badge at its final address.
func (n *Badge) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)
	n.Text.Meta.SetDecorative()

	n.Align = rasm.AlignCenter
}

// ChildCount reports the number of inline controls.
func (*Badge) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Badge) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.Text
	}

	return nil
}

// SetBackgroundColor overrides the pill fill or restores the theme with nil.
func (n *Badge) SetBackgroundColor(c *color.NRGBA) {
	n.BackgroundColor = c
	n.Invalidate()
}

// Metadata exposes the status role to accessibility clients.
func (*Badge) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "badge", A11yRole: a11y.RoleStatus}
}

// Layout reserves space for the text and both rounded ends.
func (n *Badge) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	pad := rd.LayoutPad()

	height = max(rd.LayoutUnit(), rd.LineHeight())
	width = max(n.Width(rd, n.TextValue())+2*pad, height)

	if !rd.Probing() && !n.Text.Borrowed() {
		cw, ch := c.Clamp(width, height)

		rasm.Layout(&n.Text, rd, rasm.Tight(max(0, cw-2*pad), ch))
		rd.Position(&n.Text, pad, 0)
		rasm.AllowScrollTranslation(n)
	}

	return width, height
}

// Placed synchronizes the caption scale for painting.
func (n *Badge) Placed(*rasm.Renderer) {
	if !n.Text.Borrowed() {
		n.Text.FontScale = n.FontScale
	}
}

// Draw paints the pill and its centered text, dimming both when disabled.
func (n *Badge) Draw(rd *rasm.Renderer) {
	if n.W <= 0 || n.H <= 0 {
		return
	}

	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}

	rd.Background = rd.Theme.Progress.Item
	if n.BackgroundColor != nil {
		rd.Background = *n.BackgroundColor
	}

	bg := colors.RGBA(rd.Background)
	if !n.Enabled() {
		bg[3] *= 0.5
	}

	rad := float32(n.H) * 0.5
	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rad, rasm.CnrAll, bg)
}
