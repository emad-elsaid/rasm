//go:build !noanim

// Shared number helpers for the animation engine (anim_intern.h).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"strconv"
	"strings"
)

func clampd(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func mind(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxd(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func isFinite64(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func isFinite32(x float32) bool { return !math.IsNaN(float64(x)) && !math.IsInf(float64(x), 0) }

// finiteOr32 is anim_intern.h's finite_or.
func finiteOr32(x, fallback float32) float32 {
	if isFinite32(x) {
		return x
	}
	return fallback
}

func asciiLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

// scanFloatPrefix reads a strtof-style number prefix: value, the rest after it.
func scanFloatPrefix(s string) (float64, string, bool) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '\f' || s[i] == '\v') {
		i++
	}
	start := i
	sign := 1.0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}
	low := strings.ToLower(s[i:])
	if strings.HasPrefix(low, "infinity") {
		return sign * math.Inf(1), s[i+8:], true
	}
	if strings.HasPrefix(low, "inf") {
		return sign * math.Inf(1), s[i+3:], true
	}
	if strings.HasPrefix(low, "nan") {
		return math.NaN(), s[i+3:], true
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, s, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			i = j
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				i++
			}
		}
	}
	v, _ := strconv.ParseFloat(s[start:i], 32)
	return v, s[i:], true
}
