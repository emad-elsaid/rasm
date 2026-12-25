// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/internal/scalar"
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

func srgbToGrayscaleByte(c [3]uint8) int {
	return (54*int(c[0]) + 182*int(c[1]) + 19*int(c[2])) / 255
}

func colorMulHSL(ch *[3]uint8, hFactor, sFactor, lFactor float32) {
	h, s, l := colors.RGBToHSL(float32(ch[0])/255, float32(ch[1])/255, float32(ch[2])/255)

	h *= hFactor
	s *= sFactor
	l *= lFactor

	r, g, b := colors.HSLToRGB(h, s, l)

	ch[0] = uint8(scalar.ClampF(r*255+0.5, 0, 255))
	ch[1] = uint8(scalar.ClampF(g*255+0.5, 0, 255))
	ch[2] = uint8(scalar.ClampF(b*255+0.5, 0, 255))
}

func colorByte(v int) uint8 {
	return uint8(min(max(v, 0), 255))
}

func shadeColors4(color [4]uint8, shadetop, shadedown int16) (top, down [4]uint8) {
	for k := range 3 {
		top[k] = colorByte(int(color[k]) + int(shadetop))
		down[k] = colorByte(int(color[k]) + int(shadedown))
	}

	top[3], down[3] = color[3], color[3]

	return top, down
}

// WidgetActiveColor adjusts fill, outline and text colors in place for an active widget.
func WidgetActiveColor(w *theme.WCol) {
	dark := srgbToGrayscaleByte(*(*[3]uint8)(w.Text[:3])) > srgbToGrayscaleByte(*(*[3]uint8)(w.Inner[:3]))
	lf := float32(1.1)

	if dark {
		lf = 1.2
	}

	colorMulHSL((*[3]uint8)(w.Inner[:3]), 1, 1.15, lf)

	w.Outline = colors.Blend(w.Outline, w.OutlineSel, 0.5)
	colorMulHSL((*[3]uint8)(w.OutlineSel[:3]), 1, 1.15, 1.15)

	tf := float32(0.8)
	if dark {
		tf = 1.25
	}

	colorMulHSL((*[3]uint8)(w.Text[:3]), 1, 1.15, tf)
}

func widgetColorDisabled(w *theme.WCol) {
	const f = 0.5

	w.Outline[3] = uint8(float32(w.Outline[3]) * f)
	w.OutlineSel[3] = uint8(float32(w.OutlineSel[3]) * f)
	w.Inner[3] = uint8(float32(w.Inner[3]) * f)
	w.InnerSel[3] = uint8(float32(w.InnerSel[3]) * f)
	w.Item[3] = uint8(float32(w.Item[3]) * f)
	w.Text[3] = uint8(float32(w.Text[3]) * f)
	w.TextSel[3] = uint8(float32(w.TextSel[3]) * f)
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
		copy(w.Text[:3], w.TextSel[:3])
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

func swapShade(w *theme.WCol) {
	w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
}
