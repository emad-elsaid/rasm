// Text layout math shared by the browser and the tests: the CSS font string
// and the metric fallbacks when a browser reports no font box.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// textPad is the blank border around a string texture, in pixels, so
// antialiasing is not clipped at the texture edge.
const textPad = 1

// defaultFamily is the CSS family when the toolkit sets none.
const defaultFamily = "sans-serif"

// cssFont builds the Canvas2D font shorthand for a family list and flags.
func cssFont(family string, flags int, size float32) string {
	var s strings.Builder
	if flags&gpu.FontItalic != 0 {
		s.WriteString("italic ")
	}
	if flags&gpu.FontBold != 0 {
		s.WriteString("bold ")
	}
	s.WriteString(strconv.FormatFloat(float64(size), 'f', -1, 32))
	s.WriteString("px ")
	if family == "" {
		s.WriteString(defaultFamily)
	} else {
		s.WriteString(family)
	}
	return s.String()
}

// fontBox returns the ascent and descent of a text size, using the
// browser's font box when it reported one and size-proportional fallbacks
// otherwise. A string with no ink (spaces) reports zero bounds.
func fontBox(ascent, descent float64, size float32) (float32, float32) {
	up, down := float32(ascent), float32(descent)
	if !(up > 0) {
		up = size * 0.8
	}
	if !(down > 0) {
		down = size * 0.2
	}
	return up, down
}
