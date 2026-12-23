// SPDX-License-Identifier: GPL-3.0-or-later

package scalar

import "math"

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

// ClampI limits v to the inclusive range [lo, hi].
func ClampI(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

// ClampF limits v to the inclusive range [lo, hi].
func ClampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
}

// ClampD limits v to [lo, hi], leaving a NaN value unchanged.
func ClampD(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}

	if v > hi {
		return hi
	}

	return v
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
