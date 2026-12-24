// SPDX-License-Identifier: GPL-3.0-or-later

// Package huestrip implements the horizontal hue selector.
package huestrip

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/hsvcontrol"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// HueStrip selects hue along the horizontal axis of the square picker.
type HueStrip struct {
	rasm.Base
	hsvcontrol.Control
}

// Picker reads and updates the shared hue, saturation and value.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// New connects the hue strip to a picker.
func New(picker Picker) *HueStrip {
	w := &HueStrip{}

	w.Picker = picker
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair over the hue gradient.
func (*HueStrip) WidgetInfo() rasm.Metadata {
	return hsvcontrol.Info("hue_strip")
}

// Press selects a hue from left to right.
func (w *HueStrip) Press(e *input.Event) int {
	return w.Drag(e)
}

// Drag limits the hue to 0.9999 at the right edge.
func (n *HueStrip) Drag(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()
	h := scalar.ClampF(float32(e.X-n.X)/float32(max(1, n.W)), 0, 0.9999)
	p.SetHSV(h, hsv[1], hsv[2])

	return 1
}

// Draw paints six hue intervals and the current hue marker.
func (n *HueStrip) Draw(rd *rasm.Renderer) {
	p := n.Picker
	if p == nil {
		return
	}

	hsv := p.HSV()
	seg := float32(n.W) / 6

	for i := range 6 {
		a := colorfield.HSVRGBA(float32(i)/6, 1)
		b := colorfield.HSVRGBA(float32(i+1)/6, 1)
		x0 := scalar.IRound(float32(n.X) + float32(i)*seg)
		x1 := scalar.IRound(float32(n.X) + float32(i+1)*seg)
		rd.R.Gradient(float32(x0), float32(n.Y), float32(x1-x0), float32(n.H), a, b, b, a)
	}

	rd.OutlineRect(&n.Base)
	n.DrawCursor(rd, n.Pressed(), float32(n.X)+hsv[0]*float32(n.W),
		float32(n.Y)+float32(n.H)*0.5)
}
