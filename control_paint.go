// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
)

// ControlPaint draws themed controls with a working palette.
type ControlPaint struct {
	renderer *Renderer
	palette  *theme.WCol
}

// Button draws a button background, omitting idle flat buttons.
func (paint ControlPaint) Button(rect image.Rectangle, state, corners int) {
	rd, w := paint.renderer, paint.palette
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

// Number draws a number field and trims rect for its text.
func (paint ControlPaint) Number(rect *image.Rectangle, state, corners int) {
	rd, w := paint.renderer, paint.palette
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
		textPadding := int(numButPaddingFactor * float32(rect.Dy()))

		rect.Min.X += textPadding

		rect.Max.X -= textPadding
	}
}

// Slider draws a slider filled to factor and trims rect for its text.
func (paint ControlPaint) Slider(rect *image.Rectangle, state, corners int, factor float32) {
	rd, w := paint.renderer, paint.palette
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
		textPadding := int(numButPaddingFactor * float32(rect.Dy()))

		rect.Max.X -= textPadding

		rect.Min.X += textPadding
	}
}

// Text draws a text field background with selection shading.
func (paint ControlPaint) Text(rect image.Rectangle, state, corners int) {
	rd, w := paint.renderer, paint.palette
	if state&STSelect != 0 {
		swapShade(w)
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))

	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)
}

// MenuButton draws a menu button and trims rect to leave room for the arrows.
func (paint ControlPaint) MenuButton(rect *image.Rectangle, state, corners int) {
	rd, w := paint.renderer, paint.palette
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, *rect, rd.WidgetRadius(w))

	wtb.tria1 = menuChevron(*rect)
	if state&STNoEmboss != 0 {
		wtb.drawInner, wtb.drawOutline, wtb.drawEmboss = false, false, false
	}

	wtb.drawEmboss = wtb.drawEmboss && state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)

	// text space, arrows are about 0.6 height of button
	rect.Max.X -= (6 * rect.Dy()) / 10
}

// Option draws a checkbox and moves the left edge of rect past it.
func (paint ControlPaint) Option(rect *image.Rectangle, state int) {
	paint.Check(rect, state, float32(scalar.Btoi(state&STSelect != 0)))
}

// Check draws an option box with a checkmark scaled from zero to one.
func (paint ControlPaint) Check(rect *image.Rectangle, state int, check float32) {
	rd, w := paint.renderer, paint.palette
	rt, textX := rd.optionRect(*rect)
	wtb := rd.newWidgetBase()

	if state&STIndeterminate != 0 {
		w.Inner = colorBlendV4V4V4(w.Inner, w.InnerSel, 0.75)
	}

	rad := w.Roundness * float32(rt.Dy())
	roundBoxEdges(rd, &wtb, CnrAll, rt, rad)

	if state&STIndeterminate != 0 {
		wtb.tria1 = dashTrias(rt)
	} else if check > 0 {
		wtb.tria1 = checkmarkTrias(rt)
		if check < 1 {
			mark := &wtb.tria1
			cx, cy := float32(rt.Min.X+rt.Max.X)/2, float32(rt.Min.Y+rt.Max.Y)/2

			for i := range mark.npoly {
				for j := range mark.nv[i] {
					p := &mark.v[i][j]

					p[0], p[1] = lerpPaint(cx, p[0], check), lerpPaint(cy, p[1], check)
				}
			}
		}
	}

	rd.widgetbaseDraw(&wtb, w)

	rect.Min.X = textX
}

// MenuItem draws a menu row and insets rect for its contents.
func (paint ControlPaint) MenuItem(rect *image.Rectangle) {
	rd, w := paint.renderer, paint.palette
	wtb := rd.newWidgetBase()
	padding := int(0.125 * float32(rd.Unit()))

	rect.Min.X += padding

	rect.Max.X -= padding
	roundBoxEdges(rd, &wtb, CnrAll, *rect, rd.WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

// ListItem draws a list row with hover and selection shading.
func (paint ControlPaint) ListItem(rect image.Rectangle, state int) {
	rd, w := paint.renderer, paint.palette
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, CnrAll, rect, rd.WidgetRadius(w))
	listHover(w, state)
	rd.widgetbaseDraw(&wtb, w)
}

// Box draws a box using the theme fill unless color supplies a nontransparent override.
func (paint ControlPaint) Box(rect image.Rectangle, corners int, color *[4]uint8) {
	rd, w := paint.renderer, paint.palette
	wtb := rd.newWidgetBase()
	wc := *w

	if color != nil && color[3] != 0 {
		wc.Inner = *color
	}

	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(&wc))
	rd.widgetbaseDraw(&wtb, &wc)
}

// Progress draws a progress bar with factor clamped to [0, 1].
func (paint ControlPaint) Progress(rect image.Rectangle, corners int, factor float32) {
	rd, w := paint.renderer, paint.palette
	rad := rd.WidgetRadius(w)
	width := scalar.ClampF(factor, 0, 1) * float32(rect.Dx())

	barRect := rect

	barRect.Max.X = rect.Min.X + int(max(width, rad))

	track := rd.newWidgetBase()
	roundBoxEdges(rd, &track, corners, rect, rad)
	rd.widgetbaseDraw(&track, w)

	bar := rd.newWidgetBase()
	roundBoxEdges(rd, &bar, corners, barRect, rad)

	color := *w
	copy(color.Inner[:3], color.Item[:3])
	rd.widgetbaseDraw(&bar, &color)
}

// Swatch draws a color over a checkerboard when the color is translucent.
func (paint ControlPaint) Swatch(rect image.Rectangle, state, corners int, colIn [4]float32) {
	rd, w := paint.renderer, paint.palette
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

// Scrollbar draws a scrollbar track and thumb, inferring orientation from rect.
func (paint ControlPaint) Scrollbar(rect, slider image.Rectangle, pressed bool) {
	rd, w := paint.renderer, paint.palette
	wtb := rd.newWidgetBase()
	horizontal := rect.Dx() > rect.Dy()
	rad := w.Roundness * float32(rect.Dy())

	if !horizontal {
		rad = w.Roundness * float32(rect.Dx())
	}

	wtb.p.ShadeHorizontal = !horizontal
	if horizontal {
		swapShade(w)
	}

	roundBoxEdges(rd, &wtb, CnrAll, rect, rad)
	rd.widgetbaseDraw(&wtb, w)

	if slider.Dx() < 2 || slider.Dy() < 2 {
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
