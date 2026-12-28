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
	TextColor    colors.Color
	HasTextColor bool
	Text         string
	rasm.Base
	tooltip.Support
	caption text.Text
	BG      [4]float32
	HasBG   bool
}

// Init binds the badge at its final address.
func (n *Badge) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)
	n.caption.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Badge) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Badge) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.caption
	}

	return nil
}

// SetBG sets the pill fill, restoring the theme color for zero alpha.
func (n *Badge) SetBG(c [4]float32) {
	n.BG = c
	n.HasBG = c[3] > 0
	n.Invalidate()
}

// DisplayText returns the status caption.
func (n *Badge) DisplayText() string {
	return n.Text
}

// SetText replaces the status caption and requests layout.
func (n *Badge) SetText(s string) {
	n.Text = s
	n.Relayout()
	n.Invalidate()
}

// SetTextColorF overrides the status caption's foreground color.
func (n *Badge) SetTextColorF(c colors.Color) {
	n.TextColor, n.HasTextColor = c, true
	n.Invalidate()
}

// WidgetInfo exposes the status role to accessibility clients.
func (*Badge) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "badge", A11yRole: a11y.RoleStatus}
}

// Measure reserves space for the text and both rounded ends.
func (n *Badge) Measure(rd *rasm.Renderer) (width, height float32) {
	h := max(rd.LayoutUnit(), rd.LineHeight())
	pad := rd.LayoutPad()
	w := text.PlainWidth(rd, n.Text) + 2*pad

	return max(w, h), h
}

// Arrange fits the captions to the control.
func (n *Badge) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)

	if n.ChildCount() == 1 && n.ChildBase(0) == &n.caption.Base {
		rasm.AllowScrollTranslation(n)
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

	bg := colors.RGBA(rd.Theme.Progress.Item)
	if n.HasBG {
		bg = n.BG
	}

	if !n.Enabled() {
		bg[3] *= 0.5
	}

	rad := float32(n.H) * 0.5
	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), rad, rasm.CnrAll, bg)

	tc := rd.Theme.Text
	if n.HasTextColor {
		tc = n.TextColor.Bytes()
	}

	if !n.Enabled() {
		tc[3] /= 2
	}

	n.caption.Plain(r, n.Text, tc, rasm.AlignCenter, rd.Pad())
}
