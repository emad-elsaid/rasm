// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/colorfield"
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

// FAbs returns the absolute value of a.
func FAbs(a float32) float32 {
	if a < 0 {
		return -a
	}

	return a
}

// ClampI limits v to the inclusive range [lo, hi].
func ClampI(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

func colorBlendV3V3(cp, cpstate *[3]uint8, fac float32) {
	if fac != 0 {
		for k := range 3 {
			cp[k] = uint8((1-fac)*float32(cp[k]) + fac*float32(cpstate[k]))
		}
	}
}

func colorBlendV4V4V4(c1, c2 [4]uint8, fac float32) [4]uint8 {
	var r [4]uint8

	faci := int(ClampF(fac*255+0.5, 0, 255))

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
	nr := FAbs(h*6-3) - 1
	ng := 2 - FAbs(h*6-2)
	nb := 2 - FAbs(h*6-4)

	nr = ClampF(nr, 0, 1)
	nb = ClampF(nb, 0, 1)
	ng = ClampF(ng, 0, 1)

	chroma := (1 - FAbs(2*l-1)) * s

	return (nr-0.5)*chroma + l, (ng-0.5)*chroma + l, (nb-0.5)*chroma + l
}

func colorMulHSL(ch *[3]uint8, hFactor, sFactor, lFactor float32) {
	h, s, l := RGBToHSL(float32(ch[0])/255, float32(ch[1])/255, float32(ch[2])/255)

	h *= hFactor
	s *= sFactor
	l *= lFactor

	r, g, b := HSLToRGB(h, s, l)

	ch[0] = uint8(ClampF(r*255+0.5, 0, 255))
	ch[1] = uint8(ClampF(g*255+0.5, 0, 255))
	ch[2] = uint8(ClampF(b*255+0.5, 0, 255))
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

func (rd *Renderer) newWidgetBase() widgetBase {
	return widgetBase{
		p:           gpu.WidgetBase{Pixelsize: rd.Px()},
		drawInner:   true,
		drawOutline: true,
		drawEmboss:  true,
	}
}

func roundBoxEdges(rd *Renderer, w *widgetBase, roundboxalign int, rect Rect, rad float32) {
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

	minsize := min(rect.W()*hnum, rect.H()*vnum)
	if 2*rad > float32(minsize) {
		rad = 0.5 * float32(minsize)
	}

	if 2*(radi+1) > float32(minsize) {
		radi = 0.5*float32(minsize) - px
	}

	w.p.Rect = [4]float32{float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H())}
	w.p.Rad = rad
	w.p.Radi = max(0, radi)
	w.p.Corners = roundboxalign
}

func numberArrow(rect Rect, side byte) widgetTrias {
	h := float32(rect.H())
	cx := float32(rect.Xmin) + 0.4*h
	size := -0.3 * h

	if side == 'r' {
		cx = float32(rect.Xmax) - 0.4*h
		size = -size
	}

	return widgetChevron(triaArrows, cx, float32(rect.Ymin)+0.5*h, size)
}

func menuChevron(rect Rect) widgetTrias {
	width, height := float32(rect.W()), float32(rect.H())
	if width/height < 0.5 {
		return widgetTrias{}
	}

	centx := float32(rect.Xmin) + 0.52*height
	centy := float32(rect.Ymax) - 0.52*height

	if width > height*1.1 {
		centx = float32(rect.Xmax) - 0.32*height // wider buttons: align tighter right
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

func checkmarkTrias(rect Rect) widgetTrias {
	t := widgetTrias{typ: triaCheck, npoly: 2}
	h := float32(rect.H())
	centx := float32(rect.Xmin) + 0.5*h
	centy := float32(rect.Ymax) - 0.5*h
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

func dashTrias(rect Rect) widgetTrias {
	h := float32(rect.H())
	cx := float32(rect.Xmin) + 0.5*h
	cy := float32(rect.Ymin) + 0.5*h
	s := 0.5 * h
	hw, hh := 0.5*s, 0.1*s

	t := widgetTrias{typ: triaDash, npoly: 1}

	t.nv[0] = 4
	t.v[0] = [16][2]float32{
		{cx - hw, cy - hh}, {cx + hw, cy - hh}, {cx + hw, cy + hh}, {cx - hw, cy + hh},
	}

	return t
}

func (rd *Renderer) drawTrias(t *widgetTrias, color [4]float32) {
	for k := range t.npoly {
		if t.nv[k] >= 3 {
			pts := make([][2]float32, t.nv[k])
			copy(pts, t.v[k][:t.nv[k]])
			rd.R.Polygon(pts, color)
		}
	}
}

func (rd *Renderer) widgetbaseDrawEx(wtb *widgetBase, w *WCol, colorOverride *[4]float32, alphaChecker bool) {
	p := &wtb.p

	p.Inner1 = [4]float32{}
	p.Inner2 = [4]float32{}
	p.Outline = [4]float32{}
	p.Emboss = [4]float32{}

	if colorOverride != nil {
		p.Inner1 = *colorOverride
		p.Inner2 = *colorOverride
	} else if wtb.drawInner {
		if w.Shaded == 0 {
			p.Inner1 = RGBA(w.Inner)
			p.Inner2 = RGBA(w.Inner)
		} else {
			top, down := shadeColors4(w.Inner, w.Shadetop, w.Shadedown)

			p.Inner1 = RGBA(top)
			p.Inner2 = RGBA(down)
		}
	}

	if wtb.drawOutline && w.BorderExtra > -1 {
		p.Outline = RGBA(w.Outline)
	}

	// Emboss only if the outline is not fully transparent (it looks like a gap).
	if wtb.drawEmboss && w.Outline[3] != 0 && w.NoEmboss == 0 {
		p.Emboss = RGBA(rd.Theme.Emboss)
	}

	// The theme's own options: a wider outline, corners kept square.
	p.Corners &^= int(w.SquareCorners)
	if w.BorderExtra != 0 {
		width := ClampF(1+w.BorderExtra, 0, 16)
		if width > 0 {
			p.Pixelsize = rd.Px() * width
		} else {
			p.Pixelsize = 0.01
		}

		p.Radi = max(0, p.Rad-p.Pixelsize)
	}

	p.AlphaChecker = alphaChecker
	rd.R.WidgetBase(p)

	if wtb.tria1.typ != triaNone || wtb.tria2.npoly != 0 {
		tc := RGBA(w.Item)
		rd.drawTrias(&wtb.tria1, tc)
		rd.drawTrias(&wtb.tria2, tc)
	}
}

func (rd *Renderer) widgetbaseDraw(wtb *widgetBase, w *WCol) {
	rd.widgetbaseDrawEx(wtb, w, nil, false)
}

const numButPaddingFactor = 0.425

func swapShade(w *WCol) {
	w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
}

// WidgetBut draws a button background, omitting idle flat buttons.
func (rd *Renderer) WidgetBut(w *WCol, rect Rect, state, corners int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))

	wtb.drawEmboss = state&STAlignDown == 0
	if state&STNoEmboss != 0 {
		wtb.drawOutline, wtb.drawEmboss = false, false
		if state&(STHover|STSelect) == 0 {
			wtb.drawInner = false
		}
	}

	rd.widgetbaseDraw(&wtb, w)
}

// WidgetNumbut draws a number field and trims rect for its text.
func (rd *Renderer) WidgetNumbut(w *WCol, rect *Rect, state, corners int) {
	rad := rd.WidgetRadius(w)
	if state&STSelect != 0 {
		swapShade(w)
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, *rect, rad)

	if state&STHover != 0 && state&STTextInput == 0 {
		rd.numberZones(*w, *rect, state, corners, rad)

		wtb.drawInner = false
	}

	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)

	if state&STTextInput == 0 {
		textPadding := int(numButPaddingFactor * float32(rect.H()))

		rect.Xmin += textPadding

		rect.Xmax -= textPadding
	}
}

func (rd *Renderer) numberZones(w WCol, rect Rect, state, corners int, rad float32) {
	px := int(rd.Px())
	width := min(rect.W()/3, int(float32(rect.H())*0.7))

	copy(w.Item[:3], w.Text[:3])

	draw := func(r Rect, mask int, radius float32, side byte, hover bool) {
		zone := rd.newWidgetBase()

		zone.drawOutline, zone.drawEmboss = false, false

		color := w

		if hover {
			WidgetActiveColor(&color)
		}

		roundBoxEdges(rd, &zone, mask, r, radius)

		if side != 0 {
			zone.tria1 = numberArrow(r, side)
		}

		rd.widgetbaseDraw(&zone, &color)
	}

	left := rect

	left.Xmax = rect.Xmin + width + px
	draw(left, corners&^(CnrTR|CnrBR), rad, 'l', state&STHoverLeft != 0)

	right := rect

	right.Xmin = rect.Xmax - width - px
	draw(right, corners&^(CnrTL|CnrBL), rad, 'r', state&STHoverRight != 0)

	rect.Xmin += width - px

	rect.Xmax -= width - px
	draw(rect, 0, 0, 0, state&(STHoverLeft|STHoverRight) == 0)
}

// WidgetNumslider draws a slider filled to factor and trims rect for its text.
func (rd *Renderer) WidgetNumslider(w *WCol, rect *Rect, state, corners int, factor float32) {
	wtb := rd.newWidgetBase()
	rad := rd.WidgetRadius(w)
	roundBoxEdges(rd, &wtb, corners, *rect, rad)

	wtb.drawOutline = false
	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)

	if state&STTextInput == 0 {
		copy(w.Inner[:3], w.Item[:3])

		fill := *w
		copy(fill.Outline[:3], w.Item[:3])

		if state&STSelect == 0 {
			swapShade(&fill)
		}

		rd.sliderFill(&fill, *rect, corners, factor, rad)
	}

	// outline
	wtb.drawOutline = true
	wtb.drawInner = false
	wtb.drawEmboss = false
	rd.widgetbaseDraw(&wtb, w)

	if state&STTextInput == 0 {
		textPadding := int(numButPaddingFactor * float32(rect.H()))

		rect.Xmax -= textPadding

		rect.Xmin += textPadding
	}
}

func (rd *Renderer) sliderFill(w *WCol, rect Rect, corners int, factor, rad float32) {
	factorDiscard := float32(1)

	factor = ClampF(factor, 0, 1)

	width := float32(rect.W())
	factorUI := factor * width
	minWidth := 2 * rad

	switch {
	case factorUI > width-rad:
		factorDiscard = factor // left + middle + right
	case factorUI > minWidth:
		corners &^= CnrTR | CnrBR // left + middle

		rect.Xmax = rect.Xmin + int(factorUI)
	default:
		corners &^= CnrTR | CnrBR // left part

		rect.Xmax = rect.Xmin + int(minWidth)
		factorDiscard = factorUI / minWidth
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rad)

	wtb.drawOutline, wtb.drawEmboss = false, false

	// Keep only the left fraction of the rounded fill.
	rd.ClipPush(rect.Xmin, rect.Ymin-1, int(math.Ceil(float64(float32(rect.W())*factorDiscard))), rect.H()+2)
	rd.widgetbaseDraw(&wtb, w)
	rd.ClipPop()
}

// WidgetTextbut draws a text field background with selection shading.
func (rd *Renderer) WidgetTextbut(w *WCol, rect Rect, state, corners int) {
	if state&STSelect != 0 {
		swapShade(w)
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))

	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetMenubut draws a menu button and trims rect to leave room for the arrows.
func (rd *Renderer) WidgetMenubut(w *WCol, rect *Rect, state, corners int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, *rect, rd.WidgetRadius(w))

	wtb.tria1 = menuChevron(*rect)
	if state&STNoEmboss != 0 {
		wtb.drawInner, wtb.drawOutline, wtb.drawEmboss = false, false, false
	}

	wtb.drawEmboss = wtb.drawEmboss && state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)

	// text space, arrows are about 0.6 height of button
	rect.Xmax -= (6 * rect.H()) / 10
}

func (rd *Renderer) optionRect(rect Rect) (Rect, int) {
	delta := int((float32(rect.H()) - 2*rd.Px()) / 6)

	rect.Xmax = rect.Xmin + rect.H() - 2*delta

	rect.Ymin += delta

	rect.Ymax -= delta

	return rect, rect.Xmax + int(float32(delta)*0.9)
}

// WidgetOptionbut draws a checkbox and moves the left edge of rect past it.
func (rd *Renderer) WidgetOptionbut(w *WCol, rect *Rect, state int) {
	rd.WidgetCheck(w, rect, state, float32(Btoi(state&STSelect != 0)))
}

// WidgetCheck draws an option box with a checkmark scaled from zero to one.
func (rd *Renderer) WidgetCheck(w *WCol, rect *Rect, state int, check float32) {
	rt, textX := rd.optionRect(*rect)
	wtb := rd.newWidgetBase()

	if state&STIndeterminate != 0 {
		w.Inner = colorBlendV4V4V4(w.Inner, w.InnerSel, 0.75)
	}

	rad := w.Roundness * float32(rt.H())
	roundBoxEdges(rd, &wtb, CnrAll, rt, rad)

	if state&STIndeterminate != 0 {
		wtb.tria1 = dashTrias(rt)
	} else if check > 0 {
		wtb.tria1 = checkmarkTrias(rt)
		if check < 1 {
			mark := &wtb.tria1
			cx, cy := float32(rt.Xmin+rt.Xmax)/2, float32(rt.Ymin+rt.Ymax)/2

			for i := range mark.npoly {
				for j := range mark.nv[i] {
					p := &mark.v[i][j]

					p[0], p[1] = lerpPaint(cx, p[0], check), lerpPaint(cy, p[1], check)
				}
			}
		}
	}

	rd.widgetbaseDraw(&wtb, w)

	rect.Xmin = textX
}

// WidgetPulldownbut draws the hover highlight for a pulldown button.
func (rd *Renderer) WidgetPulldownbut(w *WCol, rect Rect, state, corners int) {
	if state&STHover != 0 {
		w.Inner = w.InnerSel
		copy(w.Text[:3], w.TextSel[:3])

		wtb := rd.newWidgetBase()
		roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))
		rd.widgetbaseDraw(&wtb, w)
	}
}

// WidgetMenuItemBut draws a menu row and insets rect for its contents.
func (rd *Renderer) WidgetMenuItemBut(w *WCol, rect *Rect) {
	wtb := rd.newWidgetBase()
	padding := int(0.125 * float32(rd.Unit()))

	rect.Xmin += padding

	rect.Xmax -= padding
	roundBoxEdges(rd, &wtb, CnrAll, *rect, rd.WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetListItemBut draws a list row with hover and selection shading.
func (rd *Renderer) WidgetListItemBut(w *WCol, rect Rect, state int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, CnrAll, rect, rd.WidgetRadius(w))
	listHover(w, state)
	rd.widgetbaseDraw(&wtb, w)
}

// ListItem paints a transitioning row and returns its current text color.
func (rd *Renderer) ListItem(key any, rect Rect, state int) [4]uint8 {
	w := WidgetState(&rd.Theme.ListItem, state&STSelect)
	listHover(&w, state)

	if state&STSelect != 0 {
		w.Text = w.TextSel
	}

	if state&STDisabled != 0 {
		w.Text[3] /= 2
	}

	w = rd.ItemState(key, w, state)
	rd.WidgetListItemBut(&w, rect, 0)

	return w.Text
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

// WidgetBox draws a box using the theme fill unless color supplies a nontransparent override.
func (rd *Renderer) WidgetBox(w *WCol, rect Rect, corners int, color *[4]uint8) {
	wtb := rd.newWidgetBase()
	wc := *w

	if color != nil && color[3] != 0 {
		wc.Inner = *color
	}

	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(&wc))
	rd.widgetbaseDraw(&wtb, &wc)
}

// WidgetProgress draws a progress bar with factor clamped to [0, 1].
func (rd *Renderer) WidgetProgress(w *WCol, rect Rect, corners int, factor float32) {
	rad := rd.WidgetRadius(w)
	width := ClampF(factor, 0, 1) * float32(rect.W())

	barRect := rect

	barRect.Xmax = rect.Xmin + int(max(width, rad))

	track := rd.newWidgetBase()
	roundBoxEdges(rd, &track, corners, rect, rad)
	rd.widgetbaseDraw(&track, w)

	bar := rd.newWidgetBase()
	roundBoxEdges(rd, &bar, corners, barRect, rad)

	color := *w
	copy(color.Inner[:3], color.Item[:3])
	rd.widgetbaseDraw(&bar, &color)
}

// WidgetSwatch draws a color over a checkerboard when the color is translucent.
func (rd *Renderer) WidgetSwatch(w *WCol, rect Rect, state, corners int, colIn [4]float32) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))

	col := colIn
	showAlphaCheckers := col[3] < 1

	if state&STDisabled != 0 {
		col[3] *= 0.5
	}

	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDrawEx(&wtb, w, &col, showAlphaCheckers)
}

// WidgetScroll draws a scrollbar track and thumb, inferring orientation from rect.
func (rd *Renderer) WidgetScroll(w *WCol, rect, slider Rect, pressed bool) {
	wtb := rd.newWidgetBase()
	horizontal := rect.W() > rect.H()
	rad := w.Roundness * float32(rect.H())

	if !horizontal {
		rad = w.Roundness * float32(rect.W())
	}

	wtb.p.ShadeHorizontal = !horizontal
	if horizontal {
		swapShade(w)
	}

	roundBoxEdges(rd, &wtb, CnrAll, rect, rad)
	rd.widgetbaseDraw(&wtb, w)

	if slider.W() < 2 || slider.H() < 2 {
		return
	}

	swapShade(w)

	w.Inner = w.Item
	if w.Shadetop > w.Shadedown {
		w.Shadetop += 20
	} else {
		w.Shadedown += 20
	}

	if pressed {
		for k := range 3 {
			if w.Inner[k] >= 250 {
				w.Inner[k] = 255
			} else {
				w.Inner[k] += 5
			}
		}
	}

	wtb.drawEmboss = false
	roundBoxEdges(rd, &wtb, CnrAll, slider, rad)
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetTab draws a tab background with the specified rounded corners.
func (rd *Renderer) WidgetTab(w *WCol, rect Rect, state, corners int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

func (rd *Renderer) drawMenuBackground(w *WCol, rect Rect, corners int) {
	wtb := rd.newWidgetBase()
	radius := rd.WidgetRadius(w)
	rd.ShadowRect(rect, radius)
	roundBoxEdges(rd, &wtb, corners, rect, radius)

	wtb.drawEmboss = false
	rd.widgetbaseDraw(&wtb, w)
}

func (rd *Renderer) popupProgress(timing Transition) float32 {
	if rd.painting == nil || rd.Ctx == nil || rd.Ctx.PopupIndex(rd.painting) < 0 {
		return 1
	}

	tracks := rd.tracks()
	if tracks == nil {
		return 1
	}

	type popupEntrance struct{}

	t := paintChannel(&tracks.values, popupEntrance{}, float32(0))

	return t.sample(rd, 1, timing, lerpPaint)
}

// WidgetMenuBack draws the themed menu background and shadow.
func (rd *Renderer) WidgetMenuBack(rect Rect, corners int) {
	w := rd.Theme.MenuBack
	f := rd.popupProgress(rd.Theme.Motion.Color)
	inset := min(rect.H()/4, IRound((1-f)*rd.Scale()*3))

	rect.Ymin += inset

	rect.Ymax -= inset

	w.Inner[3] = uint8(float32(w.Inner[3]) * (.75 + .25*f))
	rd.drawMenuBackground(&w, rect, corners)
}

// RevealMenu draws a menu from its anchor edge and returns the visible content bounds.
func (rd *Renderer) RevealMenu(rect Rect, pl *PopupPlacement) Rect {
	f := rd.popupProgress(rd.Theme.Motion.Expansion)
	if f < 1 {
		owner := rd.painting.Parent
		dx := IRound(float32(rect.W()) * .85 * (1 - f))
		dy := IRound(float32(rect.H()) * .85 * (1 - f))

		switch {
		case pl.SideX != PlaceNone:
			if rect.Xmin < pl.SideX {
				rect.Xmin += dx
			} else {
				rect.Xmax -= dx
			}
		case pl.AtY != PlaceNone && rect.Ymin < pl.AtY:
			rect.Ymin += dy
		case pl.AtY == PlaceNone && owner != nil && rect.Ymax <= owner.Y:
			rect.Ymin += dy
		default:
			rect.Ymax -= dy
		}
	}

	w := rd.Theme.MenuBack

	w.Inner[3] = uint8(float32(w.Inner[3]) * (.75 + .25*f))
	rd.drawMenuBackground(&w, rect, CnrAll)

	return rect
}

// WidgetTooltipBack draws the themed tooltip background and shadow.
func (rd *Renderer) WidgetTooltipBack(rect Rect) {
	rd.drawMenuBackground(&rd.Theme.Tooltip, rect, CnrAll)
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

// HTMLBox draws a bordered box with a radius capped at half its shorter side.
func (rd *Renderer) HTMLBox(x, y, w, h, rad float32, fill, border [4]float32, bw float32) {
	rad = min(rad, 0.5*min(w, h))
	rd.R.Widget(x, y, w, h, rad, CnrAll, &fill, &fill, &border, bw, nil)
}

// HTMLPolyline connects consecutive points with straight segments and round joins.
func (rd *Renderer) HTMLPolyline(pts [][2]float32, c [4]float32, width float32) {
	for i := 0; i+1 < len(pts); i++ {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], width, c)
	}

	for i := 1; i+1 < len(pts); i++ { // round joins
		rd.R.Circle(pts[i][0], pts[i][1], width*0.5, 0, c)
	}
}

// ShadowRect draws a soft shadow using the theme's menu shadow settings.
func (rd *Renderer) ShadowRect(rect Rect, rad float32) {
	px := rd.Px()
	rd.R.Shadow(float32(rect.Xmin)+px, float32(rect.Ymin)+px,
		float32(rect.W())-2*px, float32(rect.H())-2*px, rad,
		float32(rd.Theme.MenuShadowWidth)*rd.Scale(), rd.Theme.MenuShadowFac)
}

// Checker draws a scaled gray checkerboard with cells at least one pixel wide.
func (rd *Renderer) Checker(x, y, w, h float32) {
	dark, light := colorfield.Checker(false), colorfield.Checker(true)
	cell := max(1, FloorF(colorfield.CheckerSize*rd.Scale()+0.5))
	rd.R.FillRect(x, y, w, h, dark)

	right := min(x+w, float32(rd.R.Width()))
	bottom := min(y+h, float32(rd.R.Height()))
	// Skip invisible pairs of cells without changing the checker phase.
	if x < 0 {
		x = float32(math.Mod(float64(x), 2*float64(cell)))
	}

	if y < 0 {
		y = float32(math.Mod(float64(y), 2*float64(cell)))
	}

	if !(right > x && bottom > y) {
		return
	}

	rows := int(math.Ceil(float64(bottom-y) / float64(cell)))
	cols := int(math.Ceil(float64(right-x) / float64(cell)))

	for row := range rows {
		yy := y + float32(row)*cell
		for col := row & 1; col < cols; col += 2 {
			xx := x + float32(col)*cell
			rd.R.FillRect(xx, yy, min(cell, right-xx), min(cell, bottom-yy), light)
		}
	}
}
