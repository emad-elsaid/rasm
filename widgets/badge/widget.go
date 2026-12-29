// SPDX-License-Identifier: GPL-3.0-or-later

// Package badge displays short status labels.
package badge

import (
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

	BackgroundColor *colors.Color // Nil uses the theme fill.
}

// Init binds the badge at its final address.
func (n *Badge) Init() {
	rasm.InitBase(n)
	n.Decorate()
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
func (n *Badge) SetBackgroundColor(c *colors.Color) {
	n.BackgroundColor = c
	n.Invalidate()
}

// WidgetInfo exposes the status role to accessibility clients.
func (*Badge) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "badge", A11yRole: a11y.RoleStatus}
}

// LayoutWidget reserves space for the text and both rounded ends.
func (n *Badge) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		n.Fit(rd)
		rasm.AllowScrollTranslation(n)

		return 0, 0
	}

	h := max(rd.LayoutUnit(), rd.LineHeight())
	pad := rd.LayoutPad()
	w := n.Width(rd, n.DisplayText()) + 2*pad

	return max(w, h), h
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

	bg := colors.RGBA(rd.Theme.Progress.Item)
	if n.BackgroundColor != nil {
		bg = *n.BackgroundColor
	}

	ink := rd.Theme.Text

	if !n.Enabled() {
		bg[3], ink[3] = bg[3]*0.5, ink[3]/2
	}

	rad := float32(n.H) * 0.5
	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rad, rasm.CnrAll, bg)
	n.PresentPadded(r, ink, rasm.AlignCenter, rd.Pad())
}
