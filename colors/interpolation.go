// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import "image/color"

// Lerp interpolates straight RGBA channels without clamping.
func Lerp(a, b [4]float32, t float32) [4]float32 {
	var c [4]float32

	for k := range 4 {
		c[k] = a[k] + float32((b[k]-a[k])*t)
	}

	return c
}

// LerpNRGBA interpolates straight RGBA bytes, rounding to the nearest byte for t in [0, 1].
func LerpNRGBA(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5)
	}

	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), mix(a.A, b.A)}
}
