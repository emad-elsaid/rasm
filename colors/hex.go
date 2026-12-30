// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"encoding/hex"
	"image/color"
	"strings"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// DecodeHex accepts RGB or RGBA digits without a prefix, including shorthand.
func DecodeHex(s string) (color.NRGBA, bool) {
	var expanded [8]byte

	switch len(s) {
	case 3, 4:
		for i := range len(s) {
			expanded[2*i], expanded[2*i+1] = s[i], s[i]
		}

		s = string(expanded[:2*len(s)])
	case 6, 8:
	default:
		return color.NRGBA{}, false
	}

	out := [4]byte{3: 255}
	if _, err := hex.Decode(out[:], []byte(s)); err != nil {
		return color.NRGBA{}, false
	}

	return color.NRGBA{out[0], out[1], out[2], out[3]}, true
}

// ParseHex parses #rrggbb or #rrggbbaa, using alpha when the input omits it.
func ParseHex(s string, alpha float32) ([4]float32, bool) {
	s = strings.TrimLeft(s, " #")
	if len(s) != 6 && len(s) != 8 {
		return [4]float32{}, false
	}

	v, ok := DecodeHex(s)
	if !ok {
		return [4]float32{}, false
	}

	if len(s) == 6 {
		v.A = byte(scalar.Clamp(alpha, 0, 1)*255 + 0.5)
	}

	return RGBA(v), true
}
