// Widget drawing: the color state math, the widget base with its
// shape presets, and every widget primitive (button, number, slider,
// text, menu, option, progress, swatch, scroll, tab, menu back).
// Faithful port of upstream kit/intern/kit_draw.c's color utilities,
// WidgetBase section and widget types; the HSL conversion is
// math_color.c's rgb_to_hsl/hsl_to_rgb.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
)

// Widget state flags (ST_*).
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

func fminf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func fmaxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func fAbs(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}

func fmin3(a, b, c float32) float32 { return fminf(a, fminf(b, c)) }
func fmax3(a, b, c float32) float32 { return fmaxf(a, fmaxf(b, c)) }

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// -- color utilities (interface_widgets.cc) ---------------------------

func colorBlendV3V3(cp, cpstate *[3]uint8, fac float32) {
	if fac != 0 {
		for k := 0; k < 3; k++ {
			cp[k] = uint8((1-fac)*float32(cp[k]) + fac*float32(cpstate[k]))
		}
	}
}

func colorBlendV4V4V4(r *[4]uint8, c1, c2 [4]uint8, fac float32) {
	faci := int(clampf(fac*255+0.5, 0, 255))
	facm := 255 - faci
	for k := 0; k < 4; k++ {
		r[k] = uint8((faci*int(c1[k]) + facm*int(c2[k])) / 256)
	}
}

func srgbToGrayscaleByte(c [3]uint8) int {
	return (54*int(c[0]) + 182*int(c[1]) + 19*int(c[2])) / 255
}

// rgbToHSL is math_color.c's rgb_to_hsl.
func rgbToHSL(r, g, b float32) (h, s, l float32) {
	cmax := fmax3(r, g, b)
	cmin := fmin3(r, g, b)
	l = fminf(1, (cmax+cmin)/2)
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

// hslToRGB is math_color.c's hsl_to_rgb.
func hslToRGB(h, s, l float32) (r, g, b float32) {
	nr := fAbs(h*6-3) - 1
	ng := 2 - fAbs(h*6-2)
	nb := 2 - fAbs(h*6-4)
	nr = clampf(nr, 0, 1)
	nb = clampf(nb, 0, 1)
	ng = clampf(ng, 0, 1)
	chroma := (1 - fAbs(2*l-1)) * s
	return (nr-0.5)*chroma + l, (ng-0.5)*chroma + l, (nb-0.5)*chroma + l
}

func colorMulHSL(ch *[3]uint8, hFactor, sFactor, lFactor float32) {
	h, s, l := rgbToHSL(float32(ch[0])/255, float32(ch[1])/255, float32(ch[2])/255)
	h *= hFactor
	s *= sFactor
	l *= lFactor
	r, g, b := hslToRGB(h, s, l)
	ch[0] = uint8(clampf(r*255+0.5, 0, 255))
	ch[1] = uint8(clampf(g*255+0.5, 0, 255))
	ch[2] = uint8(clampf(b*255+0.5, 0, 255))
}

func shadeColors4(color [4]uint8, shadetop, shadedown int16) (top, down [4]uint8) {
	for k := 0; k < 3; k++ {
		top[k] = uint8(clampi(int(color[k])+int(shadetop), 0, 255))
		down[k] = uint8(clampi(int(color[k])+int(shadedown), 0, 255))
	}
	top[3], down[3] = color[3], color[3]
	return
}

// WidgetActiveColor is bk_widget_active_color.
func WidgetActiveColor(w *WCol) {
	dark := srgbToGrayscaleByte(*((*[3]uint8)(w.Text[:3]))) > srgbToGrayscaleByte(*((*[3]uint8)(w.Inner[:3])))
	lf := float32(1.1)
	if dark {
		lf = 1.2
	}
	colorMulHSL((*[3]uint8)(w.Inner[:3]), 1, 1.15, lf)
	colorBlendV4V4V4(&w.Outline, w.Outline, w.OutlineSel, 0.5)
	colorMulHSL((*[3]uint8)(w.OutlineSel[:3]), 1, 1.15, 1.15)
	tf := float32(0.8)
	if dark {
		tf = 1.25
	}
	colorMulHSL((*[3]uint8)(w.Text[:3]), 1, 1.15, tf)
}

func widgetColorDisabled(w *WCol) {
	const f = 0.5 // widget_alpha_factor()
	w.Outline[3] = uint8(float32(w.Outline[3]) * f)
	w.OutlineSel[3] = uint8(float32(w.OutlineSel[3]) * f)
	w.Inner[3] = uint8(float32(w.Inner[3]) * f)
	w.InnerSel[3] = uint8(float32(w.InnerSel[3]) * f)
	w.Item[3] = uint8(float32(w.Item[3]) * f)
	w.Text[3] = uint8(float32(w.Text[3]) * f)
	w.TextSel[3] = uint8(float32(w.TextSel[3]) * f)
}

// WidgetState is bk_widget_state: the theme colors adjusted for state.
func WidgetState(w *WCol, theme *WCol, state int) {
	*w = *theme
	if state&STDisabled != 0 {
		widgetColorDisabled(w)
	}
	if state&STSelect != 0 {
		w.Inner = w.InnerSel
		w.Outline = w.OutlineSel
		w.Text[0], w.Text[1], w.Text[2] = w.TextSel[0], w.TextSel[1], w.TextSel[2]
		w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop
	} else {
		if state&STActiveDefault != 0 {
			w.Inner = w.InnerSel
			w.Outline = w.OutlineSel
			w.Text = w.TextSel
		}
		if state&STHover != 0 {
			WidgetActiveColor(w)
		}
	}
}

// WidgetStateMenuItem is bk_widget_state_menu_item.
func WidgetStateMenuItem(w *WCol, theme *WCol, state int) {
	*w = *theme
	switch {
	case state&STDisabled != 0 && state&STHover != 0:
		w.Text[3] = 128
		colorBlendV3V3((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.5)
		w.Inner[3] = 64
	case state&STDisabled != 0:
		w.Text[3] = 128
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
}

// WidgetRadius is bk_widget_radius: widget_radius_from_zoom.
func WidgetRadius(w *WCol) float32 { return w.Roundness * float32(Unit()) }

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
	typ    int
	center [2]float32
	size   float32
	npoly  int
	nv     [2]int
	v      [2][16][2]float32
}

type widgetBase struct {
	p           gpu.WidgetBase
	drawInner   bool
	drawOutline bool
	drawEmboss  bool
	tria1       widgetTrias
	tria2       widgetTrias
}

var (
	gNumberArrowVert = [3][2]float32{
		{-0.352077, 0.532607}, {-0.352077, -0.549313}, {0.330000, -0.008353}}
	gScrollCircleVert = [16][2]float32{
		{0.382684, 0.923879}, {0.000001, 1.000000}, {-0.382683, 0.923880},
		{-0.707107, 0.707107}, {-0.923879, 0.382684}, {-1.000000, 0.000000},
		{-0.923880, -0.382684}, {-0.707107, -0.707107}, {-0.382683, -0.923880},
		{0.000000, -1.000000}, {0.382684, -0.923880}, {0.707107, -0.707107},
		{0.923880, -0.382684}, {1.000000, -0.000000}, {0.923880, 0.382683},
		{0.707107, 0.707107}}
	gMenuArrowVert = [6][2]float32{
		{-0.33, 0.16}, {0.33, 0.16}, {0, 0.82}, {0, -0.82}, {-0.33, -0.16}, {0.33, -0.16}}
	gCheckmarkVert = [6][2]float32{
		{-0.578579, 0.253369}, {-0.392773, 0.412794}, {-0.004241, -0.328551},
		{-0.003001, 0.034320}, {1.055313, 0.864744}, {0.866408, 1.026895}}
)

func widgetInit(w *widgetBase) {
	*w = widgetBase{}
	w.drawInner, w.drawOutline, w.drawEmboss = true, true, true
	w.p.Pixelsize = Px()
}

func roundBoxEdges(w *widgetBase, roundboxalign int, rect Rect, rad float32) {
	px := Px()
	radi := rad - px
	hnum := 2
	if roundboxalign&(CnrTL|CnrTR) == (CnrTL|CnrTR) || roundboxalign&(CnrBR|CnrBL) == (CnrBR|CnrBL) {
		hnum = 1
	}
	vnum := 2
	if roundboxalign&(CnrTL|CnrBL) == (CnrTL|CnrBL) || roundboxalign&(CnrTR|CnrBR) == (CnrTR|CnrBR) {
		vnum = 1
	}
	minsize := mini(rect.W()*hnum, rect.H()*vnum)
	if 2*rad > float32(minsize) {
		rad = 0.5 * float32(minsize)
	}
	if 2*(radi+1) > float32(minsize) {
		radi = 0.5*float32(minsize) - px
	}
	w.p.Rect = [4]float32{float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H())}
	w.p.Rad = rad
	w.p.Radi = fmaxf(0, radi)
	w.p.Corners = roundboxalign
}

func triaVert(out *[2]float32, cx, cy, sx, sy float32, v [2]float32, i1, i2 int) {
	out[0] = sx*v[i1] + cx
	out[1] = cy - sy*v[i2]
}

func shapePresetInitTriasEx(t *widgetTrias, rect Rect, triasize float32, where byte, verts [][2]float32) {
	i1, i2 := 0, 1
	minsize := float32(rect.W())
	if where == 'r' || where == 'l' {
		minsize = float32(rect.H())
	}
	centx := float32(rect.Xmin) + 0.4*minsize
	centy := float32(rect.Ymax) - 0.5*minsize
	sizex, sizey := -0.5*triasize*minsize, -0.5*triasize*minsize
	switch where {
	case 'r':
		centx = float32(rect.Xmax) - 0.4*minsize
		sizex = -sizex
	case 't':
		centx = float32(rect.Xmin) + 0.5*minsize
		centy = float32(rect.Ymin) + 0.5*minsize
		sizey = -sizey
		i2, i1 = 0, 1
	case 'b':
		centx = float32(rect.Xmin) + 0.5*minsize
		sizex = -sizex
		i2, i1 = 0, 1
	}
	t.npoly = 1
	t.nv[0] = len(verts)
	for a := range verts {
		triaVert(&t.v[0][a], centx, centy, sizex, sizey, verts[a], i1, i2)
	}
}

func shapePresetInitNumberArrows(t *widgetTrias, rect Rect, triasize float32, where byte) {
	t.typ = triaArrows
	shapePresetInitTriasEx(t, rect, triasize, where, gNumberArrowVert[:])
}

func shapePresetInitScrollCircle(t *widgetTrias, rect Rect, triasize float32, where byte) {
	t.typ = triaScroll
	shapePresetInitTriasEx(t, rect, triasize, where, gScrollCircleVert[:])
}

func shapePresetTriasFromRectMenu(t *widgetTrias, rect Rect) {
	width, height := float32(rect.W()), float32(rect.H())
	if width/height < 0.5 {
		return // too narrow
	}
	t.typ = triaMenu
	centx := float32(rect.Xmin) + 0.52*height
	centy := float32(rect.Ymin) + 0.5*height
	size := 0.4 * height
	if width > height*1.1 {
		centx = float32(rect.Xmax) - 0.32*height // wider buttons: align tighter right
	}
	t.center[0], t.center[1] = centx, centy
	t.size = size
}

func (rd *Renderer) drawMenuChevron(t *widgetTrias, c [4]float32) {
	// ROUNDBOX_TRIA_MENU: bars 0.17 thick at 0.8 of the tria size
	s := t.size * 0.42
	lw := fmaxf(1, 0.17*0.8*t.size)
	cx, cy := t.center[0], t.center[1]
	rd.R.Line(cx-s, cy-s*0.4, cx, cy+s*0.5, lw, c)
	rd.R.Line(cx, cy+s*0.5, cx+s, cy-s*0.4, lw, c)
}

func shapePresetTriasFromRectCheckmark(t *widgetTrias, rect Rect) {
	t.typ = triaCheck
	h := float32(rect.H())
	centx := float32(rect.Xmin) + 0.5*h
	centy := float32(rect.Ymax) - 0.5*h
	size := 0.5 * h * 1.7
	shiftX := [2]float32{0.08, 0.4}
	for k := 0; k < 2; k++ {
		uvcX, uvcY := -shiftX[k], float32(-0.65)
		cut := uvcX - uvcY
		uv := [4][2]float32{{0, 0}, {cut, 0}, {cut + 0.14, 0.14}, {0, 0.14}}
		t.nv[k] = 4
		for a := 0; a < 4; a++ {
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
	t.npoly = 2
}

func shapePresetTriasFromRectDash(t *widgetTrias, rect Rect) {
	t.typ = triaDash
	h := float32(rect.H())
	cx := float32(rect.Xmin) + 0.5*h
	cy := float32(rect.Ymin) + 0.5*h
	s := 0.5 * h
	hw, hh := 0.5*s, 0.1*s
	t.npoly = 1
	t.nv[0] = 4
	t.v[0] = [16][2]float32{
		{cx - hw, cy - hh}, {cx + hw, cy - hh}, {cx + hw, cy + hh}, {cx - hw, cy + hh}}
}

func (rd *Renderer) drawTrias(t *widgetTrias, color [4]float32) {
	for k := 0; k < t.npoly; k++ {
		if t.nv[k] >= 3 {
			pts := make([][2]float32, t.nv[k])
			copy(pts, t.v[k][:t.nv[k]])
			rd.R.Polygon(pts, color)
		}
	}
}

// widgetbaseDrawEx is widgetbase_draw_ex.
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
		p.Emboss = RGBA(activeTheme.Emboss)
	}
	// The theme's own options: a wider outline, corners kept square.
	p.Corners &^= int(w.SquareCorners)
	if w.BorderExtra != 0 {
		width := clampf(1+w.BorderExtra, 0, 16)
		if width > 0 {
			p.Pixelsize = Px() * width
		} else {
			p.Pixelsize = 0.01
		}
		p.Radi = fmaxf(0, p.Rad-p.Pixelsize)
	}
	p.AlphaChecker = alphaChecker
	rd.R.WidgetBase(p)
	if wtb.tria1.typ != triaNone || wtb.tria2.npoly != 0 {
		tc := RGBA(w.Item)
		if wtb.tria1.typ == triaMenu {
			rd.drawMenuChevron(&wtb.tria1, tc)
		}
		rd.drawTrias(&wtb.tria1, tc)
		rd.drawTrias(&wtb.tria2, tc)
	}
}

func (rd *Renderer) widgetbaseDraw(wtb *widgetBase, w *WCol) { rd.widgetbaseDrawEx(wtb, w, nil, false) }

// -- widget types (interface_widgets.cc) ------------------------------

const numButPaddingFactor = 0.425

func swapShade(w *WCol) { w.Shadetop, w.Shadedown = w.Shadedown, w.Shadetop }

// WidgetBut is bk_widget_but.
func (rd *Renderer) WidgetBut(w *WCol, rect Rect, state, corners int) {
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, rect, WidgetRadius(w))
	wtb.drawEmboss = state&STAlignDown == 0
	if state&STNoEmboss != 0 {
		wtb.drawOutline, wtb.drawEmboss = false, false
		if state&(STHover|STSelect) == 0 {
			wtb.drawInner = false
		}
	}
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetNumbut is bk_widget_numbut; it trims rect for the text.
func (rd *Renderer) WidgetNumbut(w *WCol, rect *Rect, state, corners int) {
	rad := WidgetRadius(w)
	px := Px()
	handleWidth := mini(rect.W()/3, int(float32(rect.H())*0.7))
	if state&STSelect != 0 {
		swapShade(w)
	}
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, *rect, rad)

	if state&STHover != 0 && state&STTextInput == 0 {
		var wcolZone WCol
		var wtbZone widgetBase
		var rz Rect

		// left arrow zone
		widgetInit(&wtbZone)
		wtbZone.drawOutline, wtbZone.drawEmboss = false, false
		wcolZone = *w
		copy(wcolZone.Item[:3], w.Text[:3])
		if state&STHoverLeft != 0 {
			WidgetActiveColor(&wcolZone)
		}
		rz = *rect
		rz.Xmax = rect.Xmin + handleWidth + int(px)
		roundBoxEdges(&wtbZone, corners&^(CnrTR|CnrBR), rz, rad)
		shapePresetInitNumberArrows(&wtbZone.tria1, rz, 0.6, 'l')
		rd.widgetbaseDraw(&wtbZone, &wcolZone)

		// right arrow zone
		widgetInit(&wtbZone)
		wtbZone.drawOutline, wtbZone.drawEmboss = false, false
		wcolZone = *w
		copy(wcolZone.Item[:3], w.Text[:3])
		if state&STHoverRight != 0 {
			WidgetActiveColor(&wcolZone)
		}
		rz = *rect
		rz.Xmin = rect.Xmax - handleWidth - int(px)
		roundBoxEdges(&wtbZone, corners&^(CnrTL|CnrBL), rz, rad)
		shapePresetInitNumberArrows(&wtbZone.tria1, rz, 0.6, 'r')
		rd.widgetbaseDraw(&wtbZone, &wcolZone)

		// middle highlight zone
		widgetInit(&wtbZone)
		wtbZone.drawOutline, wtbZone.drawEmboss = false, false
		wcolZone = *w
		copy(wcolZone.Item[:3], w.Text[:3])
		if state&(STHoverLeft|STHoverRight) == 0 {
			WidgetActiveColor(&wcolZone)
		}
		rz = *rect
		rz.Xmin = rect.Xmin + handleWidth - int(px)
		rz.Xmax = rect.Xmax - handleWidth + int(px)
		roundBoxEdges(&wtbZone, 0, rz, 0)
		rd.widgetbaseDraw(&wtbZone, &wcolZone)

		// outline
		wtb.drawInner = false
		wtb.drawEmboss = state&STAlignDown == 0
		rd.widgetbaseDraw(&wtb, w)
	} else {
		wtb.drawEmboss = state&STAlignDown == 0
		rd.widgetbaseDraw(&wtb, w)
	}
	if state&STTextInput == 0 {
		textPadding := int(numButPaddingFactor * float32(rect.H()))
		rect.Xmin += textPadding
		rect.Xmax -= textPadding
	}
}

// WidgetNumslider is bk_widget_numslider; it trims rect for the text.
func (rd *Renderer) WidgetNumslider(w *WCol, rect *Rect, state, corners int, factor float32) {
	var wtb, wtb1 widgetBase
	widgetInit(&wtb)
	widgetInit(&wtb1)
	rad := WidgetRadius(w)
	roundBoxEdges(&wtb, corners, *rect, rad)
	wtb.drawOutline = false
	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)

	if state&STTextInput == 0 {
		cornersSlider := corners
		var outline [3]uint8
		copy(outline[:], w.Outline[:3])
		copy(w.Outline[:3], w.Item[:3])
		copy(w.Inner[:3], w.Item[:3])
		if state&STSelect == 0 {
			swapShade(w)
		}
		rect1 := *rect
		factorDiscard := float32(1)
		factor = clampf(factor, 0, 1)
		width := float32(rect.W())
		factorUI := factor * width
		minWidth := 2 * rad
		if factorUI > width-rad {
			factorDiscard = factor // left + middle + right
		} else if factorUI > minWidth {
			cornersSlider &^= CnrTR | CnrBR // left + middle
			rect1.Xmax = rect1.Xmin + int(factorUI)
		} else {
			cornersSlider &^= CnrTR | CnrBR // left part
			rect1.Xmax = rect1.Xmin + int(minWidth)
			factorDiscard = factorUI / minWidth
		}
		roundBoxEdges(&wtb1, cornersSlider, rect1, rad)
		wtb1.drawOutline = false
		wtb1.drawEmboss = false
		// alpha_discard: keep the left factorDiscard of the slider shape
		rd.ClipPush(rect1.Xmin, rect1.Ymin-1, int(math.Ceil(float64(float32(rect1.W())*factorDiscard))), rect1.H()+2)
		rd.widgetbaseDraw(&wtb1, w)
		rd.ClipPop()
		copy(w.Outline[:3], outline[:])
		if state&STSelect == 0 {
			swapShade(w)
		}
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

// WidgetTextbut is bk_widget_textbut.
func (rd *Renderer) WidgetTextbut(w *WCol, rect Rect, state, corners int) {
	if state&STSelect != 0 {
		swapShade(w)
	}
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, rect, WidgetRadius(w))
	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetMenubut is bk_widget_menubut; it trims rect for the text.
func (rd *Renderer) WidgetMenubut(w *WCol, rect *Rect, state, corners int) {
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, *rect, WidgetRadius(w))
	shapePresetTriasFromRectMenu(&wtb.tria1, *rect)
	if state&STNoEmboss != 0 {
		wtb.drawInner, wtb.drawOutline, wtb.drawEmboss = false, false, false
	}
	wtb.drawEmboss = wtb.drawEmboss && state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)
	// text space, arrows are about 0.6 height of button
	rect.Xmax -= (6 * rect.H()) / 10
}

// WidgetOptionbut is bk_widget_optionbut; it trims rect for the text.
func (rd *Renderer) WidgetOptionbut(w *WCol, rect *Rect, state int) {
	rt := *rect
	var wtb widgetBase
	widgetInit(&wtb)
	rt.Xmax = rt.Xmin + rt.H() // square
	delta := int((float32(rt.H()) - 2*Px()) / 6)
	rt.Xmin += delta
	rt.Xmax -= delta
	rt.Ymin += delta
	rt.Ymax -= delta
	rt.Xmin -= delta
	rt.Xmax -= delta
	if state&STIndeterminate != 0 {
		c := w.Inner
		colorBlendV4V4V4(&c, w.Inner, w.InnerSel, 0.75)
		w.Inner = c
	}
	rad := w.Roundness * float32(rt.H()) // widget_radius_from_rcti
	roundBoxEdges(&wtb, CnrAll, rt, rad)
	if state&STIndeterminate != 0 {
		shapePresetTriasFromRectDash(&wtb.tria1, rt)
	} else if state&STSelect != 0 {
		shapePresetTriasFromRectCheckmark(&wtb.tria1, rt)
	}
	rd.widgetbaseDraw(&wtb, w)
	rect.Xmin = rt.Xmax + int(float32(delta)*0.9) // text space
}

// WidgetPulldownbut is bk_widget_pulldownbut.
func (rd *Renderer) WidgetPulldownbut(w *WCol, rect Rect, state, corners int) {
	if state&STHover != 0 {
		var wtb widgetBase
		w.Inner = w.InnerSel
		copy(w.Text[:3], w.TextSel[:3])
		widgetInit(&wtb)
		roundBoxEdges(&wtb, corners, rect, WidgetRadius(w))
		rd.widgetbaseDraw(&wtb, w)
	}
}

// WidgetMenuItemBut is bk_widget_menu_itembut; it pads rect.
func (rd *Renderer) WidgetMenuItemBut(w *WCol, rect *Rect) {
	var wtb widgetBase
	widgetInit(&wtb)
	padding := int(0.125 * float32(Unit()))
	rect.Xmin += padding
	rect.Xmax -= padding
	roundBoxEdges(&wtb, CnrAll, *rect, WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetListItemBut is bk_widget_list_itembut.
func (rd *Renderer) WidgetListItemBut(w *WCol, rect Rect, state int) {
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, CnrAll, rect, WidgetRadius(w))
	if state&STHover != 0 {
		colorBlendV3V3((*[3]uint8)(w.Inner[:3]), (*[3]uint8)(w.Text[:3]), 0.2)
		if state&STSelect != 0 {
			w.Inner[3] = 255
		} else {
			w.Inner[3] = 20
		}
	}
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetBox is bk_widget_box.
func (rd *Renderer) WidgetBox(w *WCol, rect Rect, corners int, color *[4]uint8) {
	var wtb widgetBase
	widgetInit(&wtb)
	wc := *w
	if color != nil && color[3] != 0 {
		wc.Inner = *color
	}
	roundBoxEdges(&wtb, corners, rect, WidgetRadius(&wc))
	rd.widgetbaseDraw(&wtb, &wc)
}

// WidgetProgress is bk_widget_progress.
func (rd *Renderer) WidgetProgress(w *WCol, rect Rect, corners int, factor float32) {
	rectBar := rect
	var wtb, wtbBar widgetBase
	widgetInit(&wtb)
	widgetInit(&wtbBar)
	ofs := WidgetRadius(w)
	width := clampf(factor, 0, 1) * float32(rect.W())
	width = fmaxf(width, ofs) // ensure minimum size
	rectBar.Xmax = rectBar.Xmin + int(width)
	roundBoxEdges(&wtb, corners, rect, ofs)
	roundBoxEdges(&wtbBar, corners, rectBar, ofs)
	rd.widgetbaseDraw(&wtb, w)
	bar := *w
	copy(bar.Inner[:3], bar.Item[:3]) // "slider" bar color
	rd.widgetbaseDraw(&wtbBar, &bar)
}

// WidgetSwatch is bk_widget_swatch.
func (rd *Renderer) WidgetSwatch(w *WCol, rect Rect, state, corners int, colIn [4]float32) {
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, rect, WidgetRadius(w))
	col := colIn
	showAlphaCheckers := col[3] < 1
	if state&STDisabled != 0 {
		col[3] *= 0.5
	}
	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDrawEx(&wtb, w, &col, showAlphaCheckers)
}

// WidgetScroll is bk_widget_scroll.
func (rd *Renderer) WidgetScroll(w *WCol, rect, slider Rect, pressed bool) {
	var wtb widgetBase
	widgetInit(&wtb)
	horizontal := rect.W() > rect.H()
	rad := w.Roundness * float32(rect.H())
	if !horizontal {
		rad = w.Roundness * float32(rect.W())
	}
	wtb.p.ShadeHorizontal = !horizontal
	if horizontal {
		swapShade(w)
	}
	roundBoxEdges(&wtb, CnrAll, rect, rad)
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
		for k := 0; k < 3; k++ {
			if w.Inner[k] >= 250 {
				w.Inner[k] = 255
			} else {
				w.Inner[k] += 5
			}
		}
	}
	wtb.drawEmboss = false
	roundBoxEdges(&wtb, CnrAll, slider, rad)
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetTab is bk_widget_tab.
func (rd *Renderer) WidgetTab(w *WCol, rect Rect, state, corners int) {
	var wtb widgetBase
	widgetInit(&wtb)
	roundBoxEdges(&wtb, corners, rect, WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

func (rd *Renderer) widgetMenuBack(w *WCol, rect Rect, corners int) {
	var wtb widgetBase
	widgetInit(&wtb)
	radius := WidgetRadius(w)
	rd.ShadowRect(rect, radius) // widget_softshadow
	roundBoxEdges(&wtb, corners, rect, radius)
	wtb.drawEmboss = false
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetMenuBack is bk_widget_menu_back.
func (rd *Renderer) WidgetMenuBack(rect Rect, corners int) {
	rd.widgetMenuBack(&activeTheme.MenuBack, rect, corners)
}

// WidgetTooltipBack is bk_widget_tooltip_back.
func (rd *Renderer) WidgetTooltipBack(rect Rect) {
	rd.widgetMenuBack(&activeTheme.Tooltip, rect, CnrAll)
}

// -- small drawing helpers (kit_draw.c) --------------------------------

// ARGB is bk_argb: a packed 0xAARRGGBB color to floats.
func ARGB(c uint32, o *[4]float32) {
	o[0] = float32((c>>16)&0xff) / 255
	o[1] = float32((c>>8)&0xff) / 255
	o[2] = float32(c&0xff) / 255
	o[3] = float32((c>>24)&0xff) / 255
}

// HTMLBox is bk_html_box.
func (rd *Renderer) HTMLBox(x, y, w, h, rad float32, fill, border [4]float32, bw float32) {
	rad = fminf(rad, 0.5*fminf(w, h))
	rd.R.Widget(x, y, w, h, rad, CnrAll, &fill, &fill, &border, bw, nil)
}

// HTMLPolyline is bk_html_polyline.
func (rd *Renderer) HTMLPolyline(pts [][2]float32, c [4]float32, width float32) {
	for i := 0; i+1 < len(pts); i++ {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], width, c)
	}
	for i := 1; i+1 < len(pts); i++ { // round joins
		rd.R.Circle(pts[i][0], pts[i][1], width*0.5, 0, c)
	}
}

// Shadow is bk_shadow: widget_softshadow().
func (rd *Renderer) ShadowRect(rect Rect, rad float32) {
	px := Px()
	rd.R.Shadow(float32(rect.Xmin)+px, float32(rect.Ymin)+px,
		float32(rect.W())-2*px, float32(rect.H())-2*px, rad,
		float32(activeTheme.MenuShadowWidth)*scaleFac, activeTheme.MenuShadowFac)
}

// Checker is bk_checker: UI_ALPHA_CHECKER_DARK / LIGHT, 8 px cells.
func (rd *Renderer) Checker(x, y, w, h float32) {
	dark := [4]float32{100.0 / 255, 100.0 / 255, 100.0 / 255, 1}
	light := [4]float32{160.0 / 255, 160.0 / 255, 160.0 / 255, 1}
	cell := floorf(8*scaleFac + 0.5)
	rd.R.FillRect(x, y, w, h, dark)
	for yy := y; yy < y+h; yy += cell {
		row := int((yy - y) / cell)
		xx := x
		if row&1 != 0 {
			xx += cell
		}
		for ; xx < x+w; xx += 2 * cell {
			rd.R.FillRect(xx, yy, fminf(cell, x+w-xx), fminf(cell, y+h-yy), light)
		}
	}
}
