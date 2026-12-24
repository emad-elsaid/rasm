// SPDX-License-Identifier: GPL-3.0-or-later

// Package valuestrip implements the vertical brightness selector.
package valuestrip

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/hsvcontrol"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
)

// ValueStrip adjusts brightness vertically beside the color wheel.
type ValueStrip struct {
	hsvcontrol.Control
}

// New connects the value strip to a picker.
func New(picker hsvcontrol.Picker) *ValueStrip {
	w := &ValueStrip{}

	w.Picker = picker
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair over the brightness gradient.
func (*ValueStrip) WidgetInfo() rasm.Metadata {
	return hsvcontrol.Info("value_strip")
}

// Drag changes brightness without changing hue or saturation.
func (n *ValueStrip) Drag(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()
	v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
	p.SetHSV(hsv[0], hsv[1], v)

	return 1
}

// Draw shades the current color down to black and marks its value.
func (n *ValueStrip) Draw(rd *rasm.Renderer) {
	p := n.Picker
	if p == nil {
		return
	}

	hsv := p.HSV()
	top := colorfield.HSVRGBA(hsv[0], hsv[1])
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		top, top, black, black)
	rd.OutlineRect(&n.Base)
	n.DrawCursor(rd, hsv, float32(n.X)+float32(n.W)*0.5,
		float32(n.Y)+(1-hsv[2])*float32(n.H))
}
