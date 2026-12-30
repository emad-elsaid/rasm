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
func Offset(hue, radius float32) (dx, dy float32) {
	a := 2*float32(math.Pi)*hue + float32(math.Pi/2)

	return float32(math.Cos(float64(-a))) * radius, -float32(math.Sin(float64(-a))) * radius
}
