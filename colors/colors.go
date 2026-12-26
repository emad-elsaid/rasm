// SPDX-License-Identifier: GPL-3.0-or-later

// Package colors converts and blends straight-alpha UI colors.
package colors

import (
	"strings"

	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Clamp limits each straight-alpha RGBA component to [0, 1].
func Clamp(c [4]float32) [4]float32 {
	for i := range c {
		c[i] = scalar.ClampF(c[i], 0, 1)
	}

	return c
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

// Over blends c over an opaque background and returns an opaque color.
func Over(c, back [4]uint8) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(float32(back[k]) + float32(int(c[k])-int(back[k]))*float32(c[3])/255 + 0.5)
	}

	out[3] = 255

	return out
}

// Shade adds shade to each RGB channel with clamping and preserves alpha.
func Shade(c [4]uint8, shade int) (out [4]uint8) {
	for k := range 3 {
		out[k] = uint8(min(max(int(c[k])+shade, 0), 255))
	}

	out[3] = c[3]

	return out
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

	nr = scalar.ClampF(nr, 0, 1)
	nb = scalar.ClampF(nb, 0, 1)
	ng = scalar.ClampF(ng, 0, 1)

	chroma := (1 - scalar.FAbs(2*l-1)) * s

	return (nr-0.5)*chroma + l, (ng-0.5)*chroma + l, (nb-0.5)*chroma + l
}

// ARGB converts a packed 0xAARRGGBB color to normalized RGBA components.
func ARGB(c uint32) [4]float32 {
	return [4]float32{
		float32((c>>16)&0xff) / 255,
		float32((c>>8)&0xff) / 255,
		float32(c&0xff) / 255,
		float32(c>>24) / 255,
	}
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
		v[3] = byte(scalar.ClampF(alpha, 0, 1)*255 + 0.5)
	}

	return RGBA(v), true
}

// BlendRGB mixes the first three channels in place.
func BlendRGB(cp, cpstate *[3]uint8, fac float32) {
	if fac != 0 {
		for k := range 3 {
			cp[k] = uint8((1-fac)*float32(cp[k]) + fac*float32(cpstate[k]))
		}
	}
}

// Blend interpolates colors using the fixed-point theme weights.
func Blend(c1, c2 [4]uint8, fac float32) [4]uint8 {
	var r [4]uint8

	faci := int(scalar.ClampF(fac*255+0.5, 0, 255))

	facm := 255 - faci
	for k := range 4 {
		r[k] = uint8(min(255, max(0, (faci*int(c1[k])+facm*int(c2[k]))/256)))
	}

	return r
}
