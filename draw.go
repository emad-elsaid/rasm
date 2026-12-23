// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/gpu"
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
	STSelect        = 1 << 0
	STHover         = 1 << 1
	STDisabled      = 1 << 2
	STTextInput     = 1 << 3
	STHoverLeft     = 1 << 4
	STHoverRight    = 1 << 5
	STNoEmboss      = 1 << 6
	STAlignDown     = 1 << 7 // no emboss: stacked above another button
	STIndeterminate = 1 << 8
	STActiveDefault = 1 << 9
)

func colorBlendV3V3(cp, cpstate *[3]uint8, fac float32) {
	if fac != 0 {
		for k := range 3 {
			cp[k] = uint8((1-fac)*float32(cp[k]) + fac*float32(cpstate[k]))
		}
	}
}

func colorBlendV4V4V4(c1, c2 [4]uint8, fac float32) [4]uint8 {
	var r [4]uint8

	faci := int(scalar.ClampF(fac*255+0.5, 0, 255))

	facm := 255 - faci
	for k := range 4 {
		r[k] = colorByte((faci*int(c1[k]) + facm*int(c2[k])) / 256)
	}

	return r
}

func srgbToGrayscaleByte(c [3]uint8) int {
	return (54*int(c[0]) + 182*int(c[1]) + 19*int(c[2])) / 255
}

// RGBToHSL converts normalized RGB to HSL with hue measured in turns.
func RGBToHSL(r, g, b float32) (h, s, l float32) {
	cmax := max(r, g, b)
	cmin := min(r, g, b)

	l = min(1, (cmax+cmin)/2)

	if cmax == cmin {
		return 0, 0, l
	}

	d := cmax - cmin
	if l > 0.5 {
		s = d / (2 - cmax - cmin)
	} else {
		s = d / (cmax + cmin)
	}

	switch cmax {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}

	return h / 6, s, l
}

// HSLToRGB converts HSL with hue in turns to normalized RGB.
func HSLToRGB(h, s, l float32) (r, g, b float32) {
	nr := scalar.FAbs(h*6-3) - 1
	ng := 2 - scalar.FAbs(h*6-2)
	nb := 2 - scalar.FAbs(h*6-4)

	nr = scalar.ClampF(nr, 0, 1)
	nb = scalar.ClampF(nb, 0, 1)
	ng = scalar.ClampF(ng, 0, 1)

	chroma := (1 - scalar.FAbs(2*l-1)) * s

	return (nr-0.5)*chroma + l, (ng-0.5)*chroma + l, (nb-0.5)*chroma + l
}

func colorMulHSL(ch *[3]uint8, hFactor, sFactor, lFactor float32) {
	h, s, l := RGBToHSL(float32(ch[0])/255, float32(ch[1])/255, float32(ch[2])/255)

	h *= hFactor
	s *= sFactor
	l *= lFactor

	r, g, b := HSLToRGB(h, s, l)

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
func WidgetActiveColor(w *WCol) {
	dark := srgbToGrayscaleByte(*(*[3]uint8)(w.Text[:3])) > srgbToGrayscaleByte(*(*[3]uint8)(w.Inner[:3]))
	lf := float32(1.1)

	if dark {
		lf = 1.2
	}

	colorMulHSL((*[3]uint8)(w.Inner[:3]), 1, 1.15, lf)

	w.Outline = colorBlendV4V4V4(w.Outline, w.OutlineSel, 0.5)
	colorMulHSL((*[3]uint8)(w.OutlineSel[:3]), 1, 1.15, 1.15)

	tf := float32(0.8)
	if dark {
		tf = 1.25
	}

	colorMulHSL((*[3]uint8)(w.Text[:3]), 1, 1.15, tf)
}

func widgetColorDisabled(w *WCol) {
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
func WidgetState(theme *WCol, state int) WCol {
	w := *theme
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

// WidgetStateMenuItem returns menu row colors adjusted for hover, selection and disabled state.
func WidgetStateMenuItem(theme *WCol, state int) WCol {
	w := *theme

	switch {
	case state&STDisabled != 0:
		w.Text[3] = 128
		if state&STHover != 0 {
			colorBlendV3V3((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.5)

			w.Inner[3] = 64
		}
	case state&(STActiveDefault|STSelect) != 0:
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		w.Text = w.TextSel
	case state&STHover != 0:
		colorBlendV3V3((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.2)
		colorBlendV3V3((*[3]uint8)(w.Outline[:3]), (*[3]uint8)(w.OutlineSel[:3]), 0.5)

		w.Text[0], w.Text[1], w.Text[2] = w.TextSel[0], w.TextSel[1], w.TextSel[2]
		w.Inner[3] = 255
		w.Text[3] = 255
	}

	return w
}

// WidgetRadius converts theme roundness to a corner radius in pixels.
func WidgetRadius(w *WCol) float32 {
	return w.Roundness * float32(Unit())
}

// -- widget base: shape presets ---------------------------------------

const (
	triaNone = iota
	triaArrows
	triaScroll
	triaMenu
	triaCheck
	triaDash
)

type widgetTrias struct {
	typ   int
	npoly int
	nv    [2]int
	v     [2][16][2]float32
}

type widgetBase struct {
	p           gpu.WidgetBase
	drawInner   bool
	drawOutline bool
	drawEmboss  bool
	tria1       widgetTrias
	tria2       widgetTrias
}

func roundBoxEdges(rd *Renderer, w *widgetBase, roundboxalign int, rect image.Rectangle, rad float32) {
	px := rd.Px()
	radi := rad - px
	hnum := 2

	if roundboxalign&(CnrTL|CnrTR) == (CnrTL|CnrTR) || roundboxalign&(CnrBR|CnrBL) == (CnrBR|CnrBL) {
		hnum = 1
	}

	vnum := 2
	if roundboxalign&(CnrTL|CnrBL) == (CnrTL|CnrBL) || roundboxalign&(CnrTR|CnrBR) == (CnrTR|CnrBR) {
		vnum = 1
	}

	minsize := min(rect.Dx()*hnum, rect.Dy()*vnum)
	if 2*rad > float32(minsize) {
		rad = 0.5 * float32(minsize)
	}

	if 2*(radi+1) > float32(minsize) {
		radi = 0.5*float32(minsize) - px
	}

	w.p.Rect = [4]float32{float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy())}
	w.p.Rad = rad
	w.p.Radi = max(0, radi)
	w.p.Corners = roundboxalign
}

func numberArrow(rect image.Rectangle, side byte) widgetTrias {
	h := float32(rect.Dy())
	cx := float32(rect.Min.X) + 0.4*h
	size := -0.3 * h

	if side == 'r' {
		cx = float32(rect.Max.X) - 0.4*h
		size = -size
	}

	return widgetChevron(triaArrows, cx, float32(rect.Min.Y)+0.5*h, size)
}

func menuChevron(rect image.Rectangle) widgetTrias {
	width, height := float32(rect.Dx()), float32(rect.Dy())
	if width/height < 0.5 {
		return widgetTrias{}
	}

	centx := float32(rect.Min.X) + 0.52*height
	centy := float32(rect.Max.Y) - 0.52*height

	if width > height*1.1 {
		centx = float32(rect.Max.X) - 0.32*height // wider buttons: align tighter right
	}

	return widgetChevron(triaMenu, centx, centy, 0.4*height*0.8)
}

// Use mirrored halves of the texture rectangle for the two triangles.
func widgetChevron(kind int, cx, cy, size float32) widgetTrias {
	t := widgetTrias{typ: kind, npoly: 2}

	uv := [5][2]float32{{0.05, 0.63}, {0.63, 0.63}, {0.79, 0.79}, {0.79, 0.8}, {0.05, 0.8}}
	for k, sign := range [2]float32{-1, 1} {
		t.nv[k] = len(uv)
		for i, p := range uv {
			x := -0.6 + (0.6/0.85)*(p[0]+p[1])
			y := sign * (0.6 / 0.85) * (p[1] - p[0])

			if kind == triaMenu {
				x, y = y-0.05, x
			}

			t.v[k][i] = [2]float32{cx + x*size, cy + y*size}
		}
	}

	return t
}

func checkmarkTrias(rect image.Rectangle) widgetTrias {
	t := widgetTrias{typ: triaCheck, npoly: 2}
	h := float32(rect.Dy())
	centx := float32(rect.Min.X) + 0.5*h
	centy := float32(rect.Max.Y) - 0.5*h
	size := 0.5 * h * 1.7

	shiftX := [2]float32{0.08, 0.4}
	for k := range 2 {
		uvcX, uvcY := -shiftX[k], float32(-0.65)
		cut := uvcX - uvcY
		uv := [4][2]float32{{0, 0}, {cut, 0}, {cut + 0.14, 0.14}, {0, 0.14}}

		t.nv[k] = 4

		for a := range 4 {
			du := uv[a][0] - uvcX
			dv := uv[a][1] - uvcY
			px := -0.6 + 0.70588*(du+dv)
			py := 0.70588 * (dv - du)

			if k == 1 {
				py = -py // mirrored
			}

			rx := px*0.0872 + py*0.996 - 0.1
			ry := px*-0.996 + py*0.0872 + 0.2

			t.v[k][a][0] = centx + rx*size
			t.v[k][a][1] = centy - ry*size // y-up to y-down
		}
	}

	return t
}

func dashTrias(rect image.Rectangle) widgetTrias {
	h := float32(rect.Dy())
	cx := float32(rect.Min.X) + 0.5*h
	cy := float32(rect.Min.Y) + 0.5*h
	s := 0.5 * h
	hw, hh := 0.5*s, 0.1*s

	t := widgetTrias{typ: triaDash, npoly: 1}

	t.nv[0] = 4
	t.v[0] = [16][2]float32{
		{cx - hw, cy - hh}, {cx + hw, cy - hh}, {cx + hw, cy + hh}, {cx - hw, cy + hh},
	}

	return t
}

const numButPaddingFactor = 0.425

func swapShade(w *WCol) {
	w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
}

func listHover(w *WCol, state int) {
	if state&STHover != 0 {
		colorBlendV3V3((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.2)

		if state&STSelect != 0 {
			w.Inner[3] = 255
		} else {
			w.Inner[3] = 20
		}
	}
}

// ARGB converts a packed 0xAARRGGBB color to normalized RGBA components.
func ARGB(c uint32) [4]float32 {
	return [4]float32{
		float32((c>>16)&0xff) / 255,
		float32((c>>8)&0xff) / 255,
		float32(c&0xff) / 255,
		float32(c>>24) / 255,
	}
}
