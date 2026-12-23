// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvcontrol shares wheel input and cursor painting across HSV controls.
package hsvcontrol

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
)

// Control shares picker state, wheel input and cursor painting across HSV controls.
type Control struct {
	Picker Picker
}

// Picker links interactive controls to the same HSV color.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// Wheel adjusts HSV value by 0.05 per notch.
func (part *Control) Wheel(e *input.Event) int {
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
	return rasm.Metadata{Name: name, Flags: rasm.ClsInteractive, Cursor: input.CursorCrosshair}
}
