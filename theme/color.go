// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import "github.com/emad-elsaid/rasm/internal/colorfield"

// ParseColor accepts #rgb, #rgba, #rrggbb and #rrggbbaa.
func ParseColor(s string) ([4]uint8, bool) {
	if len(s) == 0 || s[0] != '#' {
		return [4]byte{}, false
	}

	return colorfield.DecodeHex(s[1:])
}
