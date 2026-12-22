// SPDX-License-Identifier: GPL-3.0-or-later

// Context-local theme and scale settings.

package rasm

import "github.com/emad-elsaid/rasm/gpu"

type contextStyle struct {
	fallback      *Theme
	fallbackLight bool
	light         bool
	shadow        *bool
	fontFamily    *string
	fontPoints    float32
	textMode      *gpu.TextMode
	text          *themeDef
	palette       *Theme
	scale         float32
}

func unitForScale(scale float32) int {
	dpi := int(72*scale + 1e-4)
	px := max(1, dpi/64)

	return IRound(18*(float32(dpi)/72)) + 2*px
}

func pxForScale(scale float32) float32 {
	dpi := int(72*scale + 1e-4)

	return float32(max(1, dpi/64))
}
