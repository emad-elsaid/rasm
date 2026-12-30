// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image/color"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/theme"
)

// Corner flags use screen coordinates, with top at the smaller y value.
const (
	CnrTL  = theme.CornerTopLeft
	CnrTR  = theme.CornerTopRight
	CnrBR  = theme.CornerBottomRight
	CnrBL  = theme.CornerBottomLeft
	CnrAll = CnrTL | CnrTR | CnrBR | CnrBL
)

// Widget state flags.
const (
	STSelect    = 1 << 0
	STHover     = 1 << 1
	STDisabled  = 1 << 2
	STTextInput = 1 << 3

	STNoEmboss  = 1 << 6
	STAlignDown = 1 << 7 // no emboss: stacked above another button

	STActiveDefault = 1 << 9
)

// WidgetActiveColor adjusts fill, outline and text colors in place for an active widget.
func WidgetActiveColor(w *theme.WCol) {
	dark := colors.Grayscale(w.Text) > colors.Grayscale(w.Inner)
	lf := float32(1.1)

	if dark {
		lf = 1.2
	}

	colors.MulHSL(&w.Inner, 1, 1.15, lf)

	w.Outline = colors.Blend(w.Outline, w.OutlineSel, 0.5)
	colors.MulHSL(&w.OutlineSel, 1, 1.15, 1.15)

	tf := float32(0.8)
	if dark {
		tf = 1.25
	}

	colors.MulHSL(&w.Text, 1, 1.15, tf)
}

// WidgetState returns state colors immediately without animation; use [Renderer.WidgetState] when drawing a widget.
func WidgetState(palette *theme.WCol, state int) theme.WCol {
	w := *palette
	if state&STDisabled != 0 {
		widgetColorDisabled(&w)
	}

	if state&STSelect != 0 {
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		colors.CopyRGB(&w.Text, w.TextSel)
		swapShade(&w)

		return w
	}

	if state&STActiveDefault != 0 {
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		w.Text = w.TextSel
	}

	if state&STHover != 0 {
		WidgetActiveColor(&w)
	}

	return w
}

// WidgetRadius converts theme roundness to a corner radius in pixels.
func WidgetRadius(w *theme.WCol) float32 {
	return w.Roundness * float32(Unit())
}

func shadeColors4(ink color.NRGBA, shadetop, shadedown int16) (top, down color.NRGBA) {
	return colors.Shade(ink, int(shadetop)), colors.Shade(ink, int(shadedown))
}

func widgetColorDisabled(w *theme.WCol) {
	colors.ScaleAlpha(0.5, &w.Outline, &w.OutlineSel, &w.Inner, &w.InnerSel, &w.Item, &w.Text, &w.TextSel)
}

func swapShade(w *theme.WCol) {
	w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
}
