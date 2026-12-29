// SPDX-License-Identifier: GPL-3.0-or-later

// Package colors converts and blends straight-alpha UI colors.
package colors

import (
	"image/color"
	"strings"

	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Clamp limits each straight-alpha RGBA component to [0, 1].
func Clamp(c [4]float32) [4]float32 {
	for i := range c {
		c[i] = scalar.Clamp(c[i], 0, 1)
	}

	return c
}

// RGBA converts byte color components to floats in [0, 1].
func RGBA(c color.NRGBA) [4]float32 {
	return [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
}

// RGBAAlpha converts a byte color to floats and multiplies its opacity by alpha.
func RGBAAlpha(c color.NRGBA, alpha float32) [4]float32 {
	out := RGBA(c)

	out[3] *= alpha

	return out
}

// Over blends c over an opaque background and returns an opaque color.
func Over(c, back color.NRGBA) color.NRGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float32(y) + float32(int(x)-int(y))*float32(c.A)/255 + 0.5)
	}

	return color.NRGBA{mix(c.R, back.R), mix(c.G, back.G), mix(c.B, back.B), 255}
}

// Shade adds shade to each RGB channel with clamping and preserves alpha.
func Shade(c color.NRGBA, shade int) color.NRGBA {
	c.R = scalar.ClampByte(int(c.R) + shade)
	c.G = scalar.ClampByte(int(c.G) + shade)
	c.B = scalar.ClampByte(int(c.B) + shade)

	return c
}

// RGBToHSL converts normalized RGB to HSL with hue measured in turns.
func RGBToHSL(r, g, b float32) (h, s, l float32) {
	cmax := max(r, g, b)
	cmin := min(r, g, b)

	l = min(1, (cmax+cmin)/2)

	if cmax == cmin {
		return 0, 0, l
	}

	d := cmax - cmin
	if l > 0.5 {
		s = d / (2 - cmax - cmin)
	} else {
		s = d / (cmax + cmin)
	}

	switch cmax {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}

	return h / 6, s, l
}

// HSLToRGB converts HSL with hue in turns to normalized RGB.
func HSLToRGB(h, s, l float32) (r, g, b float32) {
	nr := scalar.FAbs(h*6-3) - 1
	ng := 2 - scalar.FAbs(h*6-2)
	nb := 2 - scalar.FAbs(h*6-4)

	nr = scalar.Clamp(nr, 0, 1)
	nb = scalar.Clamp(nb, 0, 1)
	ng = scalar.Clamp(ng, 0, 1)

	chroma := (1 - scalar.FAbs(2*l-1)) * s

	return (nr-0.5)*chroma + l, (ng-0.5)*chroma + l, (nb-0.5)*chroma + l
}

// ARGB unpacks a straight-alpha 0xAARRGGBB color.
func ARGB(c uint32) color.NRGBA {
	return color.NRGBA{uint8(c >> 16 & 255), uint8(c >> 8 & 255), uint8(c & 255), uint8(c >> 24)}
}

// ParseHex parses #rrggbb or #rrggbbaa, using alpha when the input omits it.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}

	v, ok := colorfield.DecodeHex(s)
	if !ok {
		return [4]float32{}, false
	}

	if len(s) == 6 {
		v.A = byte(scalar.Clamp(alpha, 0, 1)*255 + 0.5)
	}

	return RGBA(v), true
}

// BlendRGB mixes the first three channels in place.
func BlendRGB(c, target *color.NRGBA, fac float32) {
	mix := func(x, y uint8) uint8 {
		return uint8((1-fac)*float32(x) + fac*float32(y))
	}

	c.R, c.G, c.B = mix(c.R, target.R), mix(c.G, target.G), mix(c.B, target.B)
}

// Blend interpolates colors using the fixed-point theme weights.
func Blend(c1, c2 color.NRGBA, fac float32) color.NRGBA {
	faci := int(scalar.Clamp(fac*255+0.5, 0, 255))
	facm := 255 - faci
	mix := func(x, y uint8) uint8 {
		return scalar.ClampByte((faci*int(x) + facm*int(y)) / 256)
	}

	return color.NRGBA{mix(c1.R, c2.R), mix(c1.G, c2.G), mix(c1.B, c2.B), mix(c1.A, c2.A)}
}
