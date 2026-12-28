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
	Caption text.Text
	BG      *colors.Color // Nil uses the theme fill.
}

// Init binds the badge at its final address.
func (n *Badge) Init() {
	rasm.InitBase(n)
	n.Caption.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Badge) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Badge) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.Caption
	}

	return nil
}

// SetBG overrides the pill fill or restores the theme with nil.
func (n *Badge) SetBG(c *colors.Color) {
	n.BG = c
	n.Invalidate()
}

// DisplayText returns the status caption.
func (n *Badge) DisplayText() string {
	return n.Caption.Text
}

// WidgetInfo exposes the status role to accessibility clients.
func (*Badge) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "badge", A11yRole: a11y.RoleStatus}
}

// Measure reserves space for the text and both rounded ends.
func (n *Badge) Measure(rd *rasm.Renderer) (width, height float32) {
	h := max(rd.LayoutUnit(), rd.LineHeight())
	pad := rd.LayoutPad()
	w := n.Caption.Width(rd, n.Caption.Text) + 2*pad

	return max(w, h), h
}

// Arrange fits the caption to the control.
func (n *Badge) Arrange(rd *rasm.Renderer) {
	n.Caption.Fit(rd)
	rasm.AllowScrollTranslation(n)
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
	if n.BG != nil {
		bg = *n.BG
	}

	ink := rd.Theme.Text

	if !n.Enabled() {
		bg[3], ink[3] = bg[3]*0.5, ink[3]/2
	}

	rad := float32(n.H) * 0.5
	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rad, rasm.CnrAll, bg)
	n.Caption.Place(r, ink, rasm.AlignCenter, rd.Pad())
}
