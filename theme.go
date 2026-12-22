// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
)

type (
	// WCol defines colors and shading for one widget family.
	WCol = theme.WCol
	// Theme groups widget styles and editor colors.
	Theme = theme.Theme
)

// DefaultTheme returns a private copy of the dark preset.
func DefaultTheme() *Theme {
	t := theme.DarkTheme()

	return &t
}

// themeFromName accepts case-insensitive dark and light names with an optional Blender prefix.
func themeFromName(name string) int {
	s := strings.ToLower(name)
	if strings.HasPrefix(s, "blender") {
		s = strings.TrimLeft(s[len("blender"):], " _-")
	}

	switch s {
	case "dark", "default":
		return 0
	case "light":
		return 1
	}

	return -1
}

// DefaultTextMode aligns glyphs to pixels with grayscale coverage.
const DefaultTextMode = gpu.TextSnap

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

// Px returns the default stroke width in pixels.
func Px() float32 {
	return 1
}

// Unit returns the default widget height in pixels.
func Unit() int {
	return 20
}

// Pad returns the horizontal text margin in pixels.
func Pad() int {
	return int(FloorF(0.4*float32(Unit()) + 0.5))
}

// IRound rounds to the nearest integer, breaking ties toward positive infinity.
func IRound(v float32) int {
	return int(FloorF(v + 0.5))
}

// FloorF returns the greatest integer no larger than v.
func FloorF(v float32) float32 {
	return float32(math.Floor(float64(v)))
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

// IconSize scales the 16-pixel icon slot independently of widget borders.
func IconSize() int {
	return 16
}

// Label alignment options.
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)
