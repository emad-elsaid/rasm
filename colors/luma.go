// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import "image/color"

// Grayscale returns the integer-weighted UI gray level in [0, 255].
func Grayscale(c color.NRGBA) int {
	return (54*int(c.R) + 182*int(c.G) + 19*int(c.B)) / 255
}

// Luma returns full-range Rec. 709 luma for nonlinear RGB components.
func Luma[T ~float32 | ~float64](r, g, b T) T {
	return 0.2126*r + 0.7152*g + 0.0722*b
}
