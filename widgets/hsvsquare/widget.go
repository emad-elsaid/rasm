// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvsquare implements the saturation and value square.
package hsvsquare

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/hsvcontrol"
)

// HSVSquare maps horizontal position to saturation and height to value.
type HSVSquare struct {
	rasm.Base
	hsvcontrol.Control
}

// Picker reads and updates the shared hue, saturation and value.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// New connects the square to a picker.
func New(picker Picker) *HSVSquare {
	w := &HSVSquare{}

	w.Picker = picker
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair for saturation and value selection.
func (*HSVSquare) WidgetInfo() rasm.Metadata {
	return hsvcontrol.Info("hsv_square")
}

// Press sets saturation and value from the pointer within the square.
func (w *HSVSquare) Press(e *input.Event) int {
	return w.Drag(e)
}

// Drag updates saturation to the right and value upward.
func (n *HSVSquare) Drag(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	s := float32(e.X-n.X) / float32(max(1, n.W))
	v := 1 - float32(e.Y-n.Y)/float32(max(1, n.H))
	p.SetHSV(p.HSV()[0], s, v)

	return 1
}

// Draw paints the saturation and value gradient for the current hue.
func (n *HSVSquare) Draw(rd *rasm.Renderer) {
	p := n.Picker
	if p == nil {
		return
	}

	hsv := p.HSV()
	hue := colorfield.HSVRGBA(hsv[0], 1)
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 1}
	rd.R.Gradient(float32(n.X), float32(n.Y), float32(n.W), float32(n.H),
		white, hue, black, black)
	rd.OutlineRect(&n.Base)
	n.DrawCursor(rd, n.Pressed(), float32(n.X)+hsv[1]*float32(n.W),
		float32(n.Y)+(1-hsv[2])*float32(n.H))
}
