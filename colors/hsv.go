// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import "math"

// HSVToRGB converts HSV to RGB without wrapping the hue.
func HSVToRGB(h, s, v float32) (red, green, blue float32) {
	h = float32(h * 6)

	r := float32(math.Abs(float64(h-3))) - 1
	g := 2 - float32(math.Abs(float64(h-2)))
	b := 2 - float32(math.Abs(float64(h-4)))
	channel := func(c float32) float32 {
		return ((min(max(c, 0), 1)-1)*s + 1) * v
	}

	return channel(r), channel(g), channel(b)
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

	h = float32(math.Abs(float64(k + (g-b)/(6*chroma+1e-20))))
	s = chroma / (r + 1e-20)
	v = r

	return h, s, v
}

// HSVRGBA wraps the hue and returns an opaque color at full brightness.
func HSVRGBA(h, s float32) [4]float32 {
	r, g, b := HSVToRGB(h-float32(math.Floor(float64(h))), s, 1)

	return [4]float32{r, g, b, 1}
}
