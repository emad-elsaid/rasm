// SPDX-License-Identifier: GPL-3.0-or-later

// Color is one RGBA color in 0..1, as the theme and the widgets use it.
// It implements color.Color, so stdlib colors convert both ways.

package rasm

import (
	"image/color"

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
	af := scalar.ClampF(c[3], 0, 1)

	a = uint32(af*0xffff + 0.5)
	r = uint32(scalar.ClampF(c[0], 0, 1)*af*0xffff + 0.5)
	g = uint32(scalar.ClampF(c[1], 0, 1)*af*0xffff + 0.5)
	b = uint32(scalar.ClampF(c[2], 0, 1)*af*0xffff + 0.5)

	return r, g, b, a
}

// NRGBA is the straight-alpha 8-bit form.
func (c Color) NRGBA() color.NRGBA {
	f := func(v float32) uint8 { return uint8(scalar.ClampF(v, 0, 1)*255 + 0.5) }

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
	c[3] = scalar.ClampF(a, 0, 1)

	return c
}

func rgbaBytes(c [4]float32) [4]uint8 {
	var out [4]uint8

	for i, f := range c {
		if f < 0 {
			f = 0
		}

		if f > 1 {
			f = 1
		}

		out[i] = uint8(f*255 + 0.5)
	}

	return out
}

// RGBA converts byte color components to floats in [0, 1].
func RGBA(c [4]uint8) [4]float32 {
	return [4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, float32(c[3]) / 255}
}

// RGBAAlpha converts a byte color to floats and multiplies its opacity by alpha.
func RGBAAlpha(c [4]uint8, alpha float32) [4]float32 {
	out := RGBA(c)

	out[3] *= alpha

	return out
}

// ColorOver blends c over an opaque background and returns an opaque color.
func ColorOver(c, back [4]uint8) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(float32(back[k]) + float32(int(c[k])-int(back[k]))*float32(c[3])/255 + 0.5)
	}

	out[3] = 255

	return out
}

// ColorShade adds shade to each RGB channel with clamping and preserves alpha.
func ColorShade(c [4]uint8, shade int) (out [4]uint8) {
	for k := range 3 {
		out[k] = colorByte(int(c[k]) + shade)
	}

	out[3] = c[3]

	return out
}
