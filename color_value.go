// SPDX-License-Identifier: GPL-3.0-or-later

// Color is one RGBA color in 0..1, as the theme and the widgets use it.
// It implements color.Color, so stdlib colors convert both ways.

package rasm

import (
	"image/color"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Color is RGBA in 0..1.
type Color [4]float32

// Color3 is an opaque RGB color.
func Color3(r, g, b float32) Color {
	return Color{r, g, b, 1}
}

// RGBA implements color.Color (alpha-premultiplied, 0..0xffff).
func (c Color) RGBA() (r, g, b, a uint32) {
	c = colors.Clamp(c)

	a = uint32(c[3]*0xffff + 0.5)
	r = uint32(c[0]*c[3]*0xffff + 0.5)
	g = uint32(c[1]*c[3]*0xffff + 0.5)
	b = uint32(c[2]*c[3]*0xffff + 0.5)

	return r, g, b, a
}

// NRGBA is the straight-alpha 8-bit form.
func (c Color) NRGBA() color.NRGBA {
	v := rgbaBytes(c)

	return color.NRGBA{R: v[0], G: v[1], B: v[2], A: v[3]}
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
	c[3] = scalar.Clamp(a, 0, 1)

	return c
}

func rgbaBytes(c [4]float32) [4]uint8 {
	var out [4]uint8

	for i, f := range colors.Clamp(c) {
		out[i] = uint8(f*255 + 0.5)
	}

	return out
}
