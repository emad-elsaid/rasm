// SPDX-License-Identifier: GPL-3.0-or-later

// Context-local theme and scale settings.

package rasm

import (
	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
)

type contextStyle struct {
	fallback      *theme.Theme
	fallbackLight bool
	light         bool
	shadow        *bool
	fontFamily    *string
	fontPoints    float32
	fontGen       *text.Generation
	textMode      *text.Mode
	text          *theme.Definition
	palette       *theme.Theme
	scale         float32
}

const defaultFontSize = 16

func layoutUnit(points, scale float32) float32 {
	return 1.625*points*scale + 2*pxForScale(scale)
}

func unitForScale(points, scale float32) int {
	return scalar.IRound(layoutUnit(points, scale))
}

func iconSize(unit int, scale float32) int {
	return max(1, min(scalar.IRound(16*scale), unit-2*int(pxForScale(scale))))
}

func pxForScale(scale float32) float32 {
	dpi := int(72*scale + 1e-4)

	return float32(max(1, dpi/64))
}
