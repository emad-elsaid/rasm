// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"image/color"

	"github.com/emad-elsaid/rasm/internal/colorfield"
)

// ParseColor accepts #rgb, #rgba, #rrggbb and #rrggbbaa.
func ParseColor(s string) (color.NRGBA, bool) {
	if len(s) == 0 || s[0] != '#' {
		return color.NRGBA{}, false
	}

	return colorfield.DecodeHex(s[1:])
}
