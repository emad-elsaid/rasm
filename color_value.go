// Color is one RGBA color in 0..1, as the theme and the widgets use it.
// It implements color.Color, so stdlib colors convert both ways.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image/color"

// Color is RGBA in 0..1.
type Color [4]float32

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color {
	return Color{r, g, b, 1}
}

// RGBA implements color.Color (alpha-premultiplied, 0..0xffff).
func (c Color) RGBA() (r, g, b, a uint32) {
	af := ClampF(c[3], 0, 1)

	a = uint32(af*0xffff + 0.5)
	r = uint32(ClampF(c[0], 0, 1)*af*0xffff + 0.5)
	g = uint32(ClampF(c[1], 0, 1)*af*0xffff + 0.5)
	b = uint32(ClampF(c[2], 0, 1)*af*0xffff + 0.5)

	return r, g, b, a
}

// NRGBA is the straight-alpha 8-bit form.
func (c Color) NRGBA() color.NRGBA {
	f := func(v float32) uint8 { return uint8(ClampF(v, 0, 1)*255 + 0.5) }

	return color.NRGBA{R: f(c[0]), G: f(c[1]), B: f(c[2]), A: f(c[3])}
}

// ColorOf converts any stdlib color to a Rasm Color (straight alpha).
func ColorOf(c color.Color) Color {
	if c == nil {
		return Color{}
	}

	n := color.NRGBAModel.Convert(c).(color.NRGBA)

	return Color{float32(n.R) / 255, float32(n.G) / 255, float32(n.B) / 255, float32(n.A) / 255}
}

// WithAlpha returns c with a new alpha.
func (c Color) WithAlpha(a float32) Color {
	c[3] = ClampF(a, 0, 1)

	return c
}
