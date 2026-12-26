// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

// IconImage rasterizes an SVG icon, returning nil for an absent or primitive icon.
func IconImage(icon icons.Icon, size int, color [4]float32) *gpu.Pixmap {
	return icon.SVGBitmapWithBorder(size, color, 0)
}
