// SPDX-License-Identifier: GPL-3.0-or-later

package scalar

import (
	"cmp"
	"math"
)

// AbsInt returns the absolute value of v.
func AbsInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// FAbs returns the absolute value of a.
func FAbs(a float32) float32 {
	if a < 0 {
		return -a
	}

	return a
}

// Clamp applies the lower bound then the upper bound, leaving NaN unchanged.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if v < lo {
		v = lo
	}

	if v > hi {
		return hi
	}

	return v
}

// ClampBounds applies only the active bounds of a numeric control.
func ClampBounds(v, lo, hi float64, hasMin, hasMax bool) float64 {
	if !hasMin {
		lo = math.Inf(-1)
	}

	if !hasMax {
		hi = math.Inf(1)
	}

	return Clamp(v, lo, hi)
}

// ClampByte saturates an integer before converting it to a byte.
func ClampByte(v int) byte {
	return byte(min(max(v, 0), 255))
}

// IRound rounds to the nearest integer, breaking ties toward positive infinity.
func IRound(v float32) int {
	return int(FloorF(v + 0.5))
}

// FloorF returns the greatest integer no larger than v.
func FloorF(v float32) float32 {
	return float32(math.Floor(float64(v)))
}

// Ceil rounds a float up.
func Ceil(v float32) float32 {
	return float32(math.Ceil(float64(v)))
}

// SnapStep rounds to the nearest positive step relative to the lower bound.
func SnapStep(value, lo, step float64) float64 {
	return lo + math.Round((value-lo)/step)*step
}
