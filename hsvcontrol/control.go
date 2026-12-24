// SPDX-License-Identifier: GPL-3.0-or-later

// Package hsvcontrol shares color selection and cursor painting across HSV widgets.
package hsvcontrol

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/colorfield"
)

// Control binds an HSV widget to a picker. Embed it in a widget that implements rasm.Dragger.
type Control struct {
	rasm.Base
	Picker Picker
}

// Picker links interactive controls to the same HSV color.
// SetHSV must clamp saturation and value to [0, 1] for out-of-bounds drags and wheel input.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// Press selects the initial color with the same mapping as subsequent drags.
func (part *Control) Press(e *input.Event) int {
	dragger, ok := part.Widget.(rasm.Dragger)
	if !ok {
		return 0
	}

	return dragger.Drag(e)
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
func (part *Control) DrawCursor(rd *rasm.Renderer, hsv [3]float32, x, y float32) {
	// The disc shows the current color and its outline follows the value.
	r, g, b := colorfield.RGB(hsv[0], hsv[1], hsv[2])
	radius := ((12.0 * rd.Scale()) + rd.Px()) * 0.5

	if part.Pressed() {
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
