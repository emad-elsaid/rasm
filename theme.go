// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/scalar"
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
	return int(scalar.FloorF(0.4*float32(Unit()) + 0.5))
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
	AlignStart  = 3
	AlignEnd    = 4
)
