// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvcontrol edits a shared HSV color with a wheel, square or strip.
package hsvcontrol

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// HSVControl selects one or two channels of a picker's color.
type HSVControl struct {
	rasm.Base

	Picker Picker
	Mode   Mode
}

// Picker shares a color and must clamp saturation and value to [0, 1] in SetHSV.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// Mode selects which HSV channels the pointer controls.
type Mode uint8

// Circle and Square select two channels; each strip selects one.
const (
	Circle     Mode = iota // Hue by angle, saturation by radius.
	Square                 // Saturation across, value upward.
	HueStrip               // Hue across.
	ValueStrip             // Value upward.
)

// Init binds the hsvcontrol at its final address.
func (n *HSVControl) Init() {
	if n.Widget() != nil {
		return
	}

	if n.Picker == nil {
		panic("hsvcontrol: missing Picker")
	}

	rasm.InitBase(n)
}

// Metadata requests a crosshair for color selection.
func (*HSVControl) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "hsv_control", Flags: rasm.ClsInteractive, Cursor: input.CursorCrosshair}
}

// Press selects the initial color using the drag mapping.
func (n *HSVControl) Press(e *input.Event) int {
	return n.Drag(e)
}

// Drag updates the channels selected by the control's mode.
func (n *HSVControl) Drag(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()

	switch n.Mode {
	case Square:
		hsv[1] = float32(e.X-n.Box().X) / float32(max(1, n.Box().W))
		hsv[2] = 1 - float32(e.Y-n.Box().Y)/float32(max(1, n.Box().H))
	case HueStrip:
		hsv[0] = scalar.Clamp(float32(e.X-n.Box().X)/float32(max(1, n.Box().W)), 0, 0.9999)
	case ValueStrip:
		hsv[2] = 1 - float32(e.Y-n.Box().Y)/float32(max(1, n.Box().H))
	default:
		cx, cy, r := circleGeom(n.Box())
		dx, dy := float32(e.X)-cx, cy-float32(e.Y)

		hsv[0] = colorfield.Hue(dx, dy)
		hsv[1] = min(1, float32(math.Sqrt(float64(dx*dx+dy*dy)))/max(1, r))
	}

	p.SetHSV(hsv[0], hsv[1], hsv[2])

	return 1
}

// Wheel adjusts HSV value by 0.05 per notch.
func (n *HSVControl) Wheel(e *input.Event) int {
	p := n.Picker
	if p == nil {
		return 0
	}

	hsv := p.HSV()
	p.SetHSV(hsv[0], hsv[1], hsv[2]+0.05*float32(e.Delta))

	return 1
}

// Draw paints the color field and marks the current selection.
func (n *HSVControl) Draw(rd *rasm.Renderer) {
	if n.Picker == nil {
		return
	}

	hsv := n.Picker.HSV()
	x, y, w, h := float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H)
	black := [4]float32{0, 0, 0, 1}

	switch n.Mode {
	case Square:
		hue := colorfield.HSVRGBA(hsv[0], 1)
		white := [4]float32{1, 1, 1, 1}
		rd.R.Gradient(x, y, w, h, white, hue, black, black)

		x += hsv[1] * w
		y += (1 - hsv[2]) * h
	case HueStrip:
		seg := w / 6

		for i := range 6 {
			a := colorfield.HSVRGBA(float32(i)/6, 1)
			b := colorfield.HSVRGBA(float32(i+1)/6, 1)
			x0 := scalar.IRound(x + float32(i)*seg)
			x1 := scalar.IRound(x + float32(i+1)*seg)
			rd.R.Gradient(float32(x0), y, float32(x1-x0), h, a, b, b, a)
		}

		x += hsv[0] * w
		y += h * 0.5
	case ValueStrip:
		top := colorfield.HSVRGBA(hsv[0], hsv[1])
		rd.R.Gradient(x, y, w, h, top, top, black, black)

		x += w * 0.5
		y += (1 - hsv[2]) * h
	default:
		cx, cy, r := circleGeom(rd.Bounds)
		rd.R.HSVCircle(cx, cy, r, hsv[2])
		rd.R.Ellipse(cx, cy, r, r, 1, colors.RGBA(rd.Theme.Regular.Outline))

		dx, dy := colorfield.Offset(hsv[0], scalar.Clamp(hsv[1], 0, 1)*r)
		n.drawCursor(rd, hsv, cx+dx, cy+dy)

		return
	}

	rd.OutlineRect()
	n.drawCursor(rd, hsv, x, y)
}

func circleGeom(b rasm.Bounds) (cx, cy, r float32) {
	r = float32(min(b.W, b.H))*0.5 - 1
	cx = float32(b.X) + float32(b.W)*0.5
	cy = float32(b.Y) + float32(b.H)*0.5

	return cx, cy, r
}

func (n *HSVControl) drawCursor(rd *rasm.Renderer, hsv [3]float32, x, y float32) {
	// The disc shows the current color and its outline follows the value.
	r, g, b := colorfield.RGB(hsv[0], hsv[1], hsv[2])
	radius := ((12.0 * rd.Scale()) + rd.Px()) * 0.5

	if n.Pressed() {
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
