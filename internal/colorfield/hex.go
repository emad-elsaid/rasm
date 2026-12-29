// SPDX-License-Identifier: GPL-3.0-or-later

package colorfield

import (
	"encoding/hex"
	"image/color"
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
