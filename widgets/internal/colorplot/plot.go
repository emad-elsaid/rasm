// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorplot shares channel colors and outlines between color editors.
package colorplot

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Channels contains the luma and RGB plot colors.
var Channels = [4][4]float32{
	{0.9, 0.9, 0.9, 1}, {0.95, 0.35, 0.35, 1}, {0.4, 0.85, 0.4, 1}, {0.45, 0.55, 1, 1},
} // shared: plots use consistent channel colors across editors.

// Outline draws a rectangle border in the supplied color.
func Outline(rd *rasm.Renderer, r rasm.Rect, c [4]uint8) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		Corners:   rasm.CnrAll,
		Outline:   rasm.RGBA(c),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}
