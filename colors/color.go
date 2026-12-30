// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"image/color"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Color stores straight-alpha RGBA components in [0, 1].
type Color [4]float32

// Color3 returns an opaque RGB color.
func Color3(r, g, b float32) Color {
	return Color{r, g, b, 1}
}

// ColorOf converts a standard library color to straight alpha, treating nil as transparent black.
func ColorOf(c color.Color) Color {
	if c == nil {
		return Color{}
	}

	n, ok := color.NRGBAModel.Convert(c).(color.NRGBA)
	if !ok {
		return Color{}
	}

	return RGBA(n)
}

// RGBA implements color.Color (alpha-premultiplied, 0..0xffff).
func (c Color) RGBA() (r, g, b, a uint32) {
	c = Clamp(c)

	a = uint32(c[3]*0xffff + 0.5)
	r = uint32(c[0]*c[3]*0xffff + 0.5)
	g = uint32(c[1]*c[3]*0xffff + 0.5)
	b = uint32(c[2]*c[3]*0xffff + 0.5)

	return r, g, b, a
}

// NRGBA is the straight-alpha 8-bit form.
func (c Color) NRGBA() color.NRGBA {
	c = Clamp(c)

	return color.NRGBA{
		R: uint8(c[0]*255 + 0.5), G: uint8(c[1]*255 + 0.5),
		B: uint8(c[2]*255 + 0.5), A: uint8(c[3]*255 + 0.5),
	}
}

// WithAlpha returns c with a new alpha.
func (c Color) WithAlpha(a float32) Color {
	c[3] = scalar.Clamp(a, 0, 1)

	return c
}

// Hex returns #RRGGBB, ignoring alpha.
func (c Color) Hex() string {
	const digits = "0123456789ABCDEF"

	n := c.NRGBA()

	return string(
		[]byte{'#', digits[n.R>>4], digits[n.R&15], digits[n.G>>4], digits[n.G&15], digits[n.B>>4], digits[n.B&15]},
	)
}
