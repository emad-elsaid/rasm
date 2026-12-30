// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"image/color"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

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

// MulHSL scales hue, saturation and lightness in place, preserving alpha.
func MulHSL(ch *color.NRGBA, hFactor, sFactor, lFactor float32) {
	h, s, l := RGBToHSL(float32(ch.R)/255, float32(ch.G)/255, float32(ch.B)/255)

	h *= hFactor
	s *= sFactor
	l *= lFactor

	r, g, b := HSLToRGB(h, s, l)

	ch.R = uint8(scalar.Clamp(r*255+0.5, 0, 255))
	ch.G = uint8(scalar.Clamp(g*255+0.5, 0, 255))
	ch.B = uint8(scalar.Clamp(b*255+0.5, 0, 255))
}
