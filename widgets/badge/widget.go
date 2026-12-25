// SPDX-License-Identifier: GPL-3.0-or-later

// Package badge displays short status labels.
package badge

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/textline"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Badge displays a short status label.
type Badge struct {
	rasm.Base
	tooltip.Support
	caption *label.Label
	frame.Background
	textline.Caption
	label.TextTint
}

// New creates a compact status pill with centered text.
func New(text string, o Opt) *Badge {
	w := &Badge{}
	rasm.InitBase(w, &w.Background, &w.Caption, &w.TextTint)

	w.caption = label.New("", label.Opt{CaptionOf: &w.Base})
	o.Apply(w)
	w.SetTooltip(o.Tooltip)
	w.SetText(text)

	if o.Color != nil {
		w.SetBG([4]float32(*o.Color))
	}

	if o.TextColor != nil {
		w.SetTextColorF(*o.TextColor)
	}

	return w
}

// WidgetInfo exposes the status role to accessibility clients.
func (*Badge) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "badge", A11yRole: rasm.RoleStatus}
}

// Measure reserves space for the text and both rounded ends.
func (n *Badge) Measure(rd *rasm.Renderer) (float32, float32) {
	h := max(rd.LayoutUnit(), rd.LineHeight())
	pad := rd.LayoutPad()
	w := label.TextWidth(rd, n.Text) + 2*pad

	return max(w, h), h
}

// Arrange fits the captions to the control.
func (n *Badge) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)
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
	if n.HasColorText {
		tc = n.ColorText
	}

	if !n.Enabled() {
		tc[3] /= 2
	}

	n.caption.Plain(r, n.Text, tc, rasm.AlignCenter, rd.Pad())
}
