// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strings"

	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// ParseHex parses #rrggbb or #rrggbbaa, using alpha when the input omits it.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}

	v, ok := colorfield.DecodeHex(s)
	if !ok {
		return [4]float32{}, false
	}

	if len(s) == 6 {
		v[3] = byte(scalar.ClampF(alpha, 0, 1)*255 + 0.5)
	}

	return RGBA(v), true
}
