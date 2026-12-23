// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
)

// IconImage rasterizes an SVG icon, returning nil for an absent or primitive icon.
func IconImage(icon icons.Icon, size int, color [4]float32) *gpu.Pixmap {
	return icon.SVGBitmapWithBorder(size, color, 0)
}

func textIconLeftCX(rd *Renderer, r image.Rectangle) float32 {
	return float32(r.Min.X) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
}

// TextIconCX returns the icon center along the x-axis, centering unlabeled icons in r.
func TextIconCX(r image.Rectangle, label string) float32 {
	if label != "" {
		return float32(r.Min.X) + 0.2*float32(Unit()) + float32(IconSize())*0.5
	}

	return float32(r.Min.X) + float32(r.Dx())*0.5
}

// TextLabelX returns the left edge of the label after the icon and its padding.
func TextLabelX(r image.Rectangle) int {
	return r.Min.X + IconSize() + 2
}
