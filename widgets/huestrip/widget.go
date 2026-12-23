// SPDX-License-Identifier: GPL-3.0-or-later

// Package huestrip implements the horizontal hue selector.
package huestrip

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// HueStrip selects hue along the horizontal axis of the square picker.
type HueStrip struct {
	rasm.Base
	Control
}

// Control shares picker state, wheel input and cursor painting across HSV controls.
type Control struct {
	Picker Picker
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
	return Info("hue_strip")
}

// Press selects a hue from left to right.
func (w *HueStrip) Press(e *rasm.InputEvent) int {
	return w.Drag(e)
}

// Drag limits the hue to 0.9999 at the right edge.
func (n *HueStrip) Drag(e *rasm.InputEvent) int {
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

// Picker links interactive controls to the same HSV color.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// Wheel adjusts HSV value by 0.05 per notch.
func (part *Control) Wheel(e *rasm.InputEvent) int {
	p := part.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()
	p.SetHSV(hsv[0], hsv[1], hsv[2]+0.05*float32(e.Delta))

	return 1
}

// DrawCursor marks the selection with a disc of the current color.
func (part *Control) DrawCursor(rd *rasm.Renderer, pressed bool, x, y float32) {
	// The disc shows the current color and its outline follows the value.
	hsv := part.Picker.HSV()
	r, g, b := colorfield.RGB(hsv[0], hsv[1], hsv[2])
	radius := ((12.0 * rd.Scale()) + rd.Px()) * 0.5

	if pressed {
		radius = ((20.0 * rd.Scale()) + rd.Px()) * 0.5
	}

	v := hsv[2]
	bg := [4]float32{0, 0, 0, v / 2}
	fg := [4]float32{1, 1, 1, min(1-v+0.2, 0.8)}
	col := [4]float32{r, g, b, 1}

	rd.R.Circle(x, y, radius+1, 0, bg)
	rd.R.Circle(x, y, radius, 0, fg)
	rd.R.Circle(x, y, radius-1, 0, col)
}

// Info requests the crosshair used by interactive picker controls.
func Info(name string) rasm.Metadata {
	return rasm.Metadata{Name: name, Flags: rasm.ClsInteractive, Cursor: rasm.CursorCrosshair}
}
