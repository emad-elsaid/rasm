// SPDX-License-Identifier: GPL-3.0-or-later

// Package colorfield defines color conventions shared by rasterizers and controls.
package colorfield

import "math"

// CheckerSize is the unscaled cell width in pixels.
const CheckerSize = 8

// Checker returns the opaque gray for one transparency cell.
func Checker(light bool) [4]float32 {
	g := float32(100) / 255
	if light {
		g = float32(160) / 255
	}

	return [4]float32{g, g, g, 1}
}

// Hue maps a rightward and upward displacement to turns, with red at the bottom.
func Hue(right, up float32) float32 {
	angle := float32(math.Atan2(float64(right), float64(up)))
	h := float32(angle*(1/(2*math.Pi))) + 0.5

	return h - float32(math.Floor(float64(h)))
}

// Offset returns the screen displacement for a wheel hue and radius.
func Offset(hue, radius float32) (float32, float32) {
	a := 2*float32(math.Pi)*hue + float32(math.Pi/2)

	return float32(math.Cos(float64(-a))) * radius, -float32(math.Sin(float64(-a))) * radius
}

// RGB converts HSV to RGB without wrapping the hue.
func RGB(h, s, v float32) (float32, float32, float32) {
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
	r, g, b := RGB(h-float32(math.Floor(float64(h))), s, 1)

	return [4]float32{r, g, b, 1}
}
