// SPDX-License-Identifier: GPL-3.0-or-later

// Package pickerpart shares HSV math and input between color picker controls.
package pickerpart

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Picker links interactive controls to the same HSV color.
type Picker interface {
	HSV() [3]float32
	SetHSV(h, s, v float32)
}

// Part provides shared wheel input and cursor drawing for picker controls.
type Part struct {
	kit.Base
	Picker Picker
}

// Wheel adjusts HSV value by 0.05 per notch.
func (part *Part) Wheel(e *kit.InputEvent) int {
	p := part.Picker
	if p == nil {
		return 0
	}
	hsv := p.HSV()
	p.SetHSV(hsv[0], hsv[1], hsv[2]+0.05*float32(e.Delta))

	return 1
}

// DrawCursor marks the selection with a disc of the current color.
func (part *Part) DrawCursor(rd *kit.Renderer, x, y float32) {
	// The disc shows the current color and its outline follows the value.
	hsv := part.Picker.HSV()
	r, g, b := HSVToRGB(hsv[0], hsv[1], hsv[2])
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
func Info(name string) kit.Metadata {
	return kit.Metadata{Name: name, Flags: kit.ClsInteractive, Cursor: kit.CursorCrosshair}
}

// HSVToRGB converts HSV to RGB with hue in turns and no automatic wrapping.
func HSVToRGB(h, s, v float32) (r, g, b float32) {
	nr := kit.FAbs(h*6-3) - 1
	ng := 2 - kit.FAbs(h*6-2)
	nb := 2 - kit.FAbs(h*6-4)
	nr = kit.ClampF(nr, 0, 1)
	nb = kit.ClampF(nb, 0, 1)
	ng = kit.ClampF(ng, 0, 1)

	return ((nr-1)*s + 1) * v, ((ng-1)*s + 1) * v, ((nb-1)*s + 1) * v
}

// RGBToHSV converts RGB to HSV with hue in turns.
func RGBToHSV(r, g, b float32) (h, s, v float32) {
	k := float32(0)
	if g < b {
		g, b = b, g
		k = -1
	}
	minGB := b
	if r < g {
		r, g = g, r
		k = -2.0/6.0 - k
		minGB = min(g, b)
	}
	chroma := r - minGB
	h = kit.FAbs(k + (g-b)/(6*chroma+1e-20))
	s = chroma / (r + 1e-20)
	v = r

	return h, s, v
}

// HSVRGBA wraps the hue and returns an opaque color at full brightness.
func HSVRGBA(h, s float32) [4]float32 {
	r, g, b := HSVToRGB(h-kit.FloorF(h), s, 1)

	return [4]float32{r, g, b, 1}
}
