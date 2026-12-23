// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"errors"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Renderer holds one context's raster, clip stack and text settings for a frame.
type Renderer struct {
	R        *gpu.Raster
	Ctx      *Context // the context drawing, for image waiters
	Theme    *Theme   // this context's theme
	painting *Base
	epoch    *LayoutEpoch
	icons    icons.Cache

	Clip image.Rectangle

	TextScale    float32 // Node font scale.
	ViewScale    float32 // local pixels per unit in a zoomable view; zero uses the context scale
	Shadow       int     // 0 for none, 1 for widgets, 3 for titles.
	Underline    int     // byte start to underline, -1 none
	UnderlineEnd int     // byte end to underline

	text        *gpu.TextResources
	measureText func(string, int, float32, string) (float32, bool)

	stack      []image.Rectangle
	clipPeak   int
	frameStack []*Renderer
	lastFrame  *gpu.Raster
	shaders    *shaderState
}

// CtxRenderer returns the frame renderer or a fresh renderer for measurement before the first frame.
func CtxRenderer(ctx *Context) *Renderer {
	if ctx != nil && ctx.RD != nil {
		return ctx.RD
	}

	return NewRenderer()
}

// NewRenderer is a renderer with no raster: measuring needs the text
// state but no pixels.
func NewRenderer() *Renderer {
	return rendererWithTheme(DefaultTheme())
}

func rendererWithTheme(t *Theme) *Renderer {
	return &Renderer{TextScale: 1, Shadow: 1, Underline: -1, UnderlineEnd: -1, Theme: t}
}

// RendererOf is the renderer a node draws and measures with: its context's,
// or a bare one when the node is not in a context yet.
func RendererOf(widget Widget) *Renderer {
	n := BaseOf(widget)
	if ctx := n.Ctx(); ctx != nil && ctx.RD != nil {
		ctx.RD.Ctx = ctx
		ctx.RD.Theme = ctx.ThemeSnapshot()

		if current := ctx.RD.currentFrame(); current != nil {
			current.Ctx = ctx
			current.Theme = ctx.ThemeSnapshot()

			return current
		}

		if n.layoutScale > 0 && ctx.RD.ViewScale == 0 {
			// Pointer and keyboard handlers need the same metrics as the last layout.
			local := *ctx.RD

			local.text = ctx.RD.TextResources()
			local.stack = slices.Clone(ctx.RD.stack)
			local.frameStack = nil
			local.ViewScale = n.layoutScale

			return &local
		}

		return ctx.RD
	}

	return NewRenderer()
}

// Sample returns a packed ARGB pixel from the last rendered buffer, if available.
func (rd *Renderer) Sample(x, y int) (uint32, bool) {
	if rd == nil {
		return 0, false
	}

	return rd.lastFrame.Sample(x, y)
}

// BeginFrame attaches the raster and resets clipping to the frame bounds.
func (rd *Renderer) BeginFrame(r *gpu.Raster, w, h int) {
	rd.clipPeak = 0
	rd.R = r

	if r != nil {
		r.SetTextResources(rd.TextResources())
		r.SetFont(rd.FontFamily(), rd.textFlags(false))
	}

	rd.measureText = r.MeasureTextFunc()
	rd.stack = rd.stack[:0]
	rd.Clip = image.Rect(0, 0, w, h)
	rd.clipApply()
}

// EndFrame drops the frame's raster: the renderer measures only.
func (rd *Renderer) EndFrame() {
	rd.closeShaders()

	rd.R = nil
	rd.stack = rd.stack[:0]

	if rd.clipPeak != 0 && rd.clipPeak < cap(rd.stack)/4 {
		rd.stack = nil
	}
}

// ClipReset clears the clip stack and restores the full drawing area.
func (rd *Renderer) ClipReset(w, h int) {
	rd.stack = rd.stack[:0]
	rd.Clip = image.Rect(0, 0, w, h)
	rd.clipApply()
}

// ClipPush intersects the current clip with the rectangle, hiding all drawing if disjoint.
func (rd *Renderer) ClipPush(x, y, w, h int) {
	rd.stack = append(rd.stack, rd.Clip)
	rd.clipPeak = max(rd.clipPeak, len(rd.stack))

	rd.Clip = rd.Clip.Intersect(Pixels(x, y, w, h))
	rd.clipApply()
}

// ClipPop restores the previous clipping rectangle.
func (rd *Renderer) ClipPop() {
	if n := len(rd.stack); n > 0 {
		rd.Clip = rd.stack[n-1]
		rd.stack = rd.stack[:n-1]
	}

	rd.clipApply()
}

// ClipVisible reports whether r overlaps the current clip.
func (rd *Renderer) ClipVisible(r image.Rectangle) bool {
	return rd.Clip.Overlaps(r)
}

// Fill paints a rectangle with an RGBA byte color.
func (rd *Renderer) Fill(x, y, w, h float32, c [4]uint8) {
	rd.R.FillRect(x, y, w, h, RGBA(c))
}

// FillF paints a rectangle with a floating-point RGBA color.
func (rd *Renderer) FillF(x, y, w, h float32, c [4]float32) {
	rd.R.FillRect(x, y, w, h, c)
}

// RoundBox fills a rectangle with the selected corners rounded.
func (rd *Renderer) RoundBox(x, y, w, h, rad float32, corners int, c [4]float32) {
	rd.R.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: rad, Radi: rad, Corners: corners,
		Inner1: c, Inner2: c, Outline: c, Pixelsize: 1,
	})
}

// FontSize returns the scaled UI font size in pixels.
func (rd *Renderer) FontSize() float32 {
	ts := rd.TextScale
	if ts == 0 {
		ts = 1
	}

	points := rd.Ctx.FontSizePoints()

	return scalar.FloorF(points*rd.Scale()*ts + 0.5)
}

// FontFamily returns the context's selected family or the shared default.
func (rd *Renderer) FontFamily() string {
	return rd.Ctx.FontFamily()
}

// TextMode returns the text rendering flags used for measurement and drawing.
func (rd *Renderer) TextMode() gpu.TextMode {
	return rd.Ctx.TextMode()
}

// TextShadow reports whether this context's text uses shadows.
func (rd *Renderer) TextShadow() bool {
	if rd.Ctx != nil {
		return rd.Ctx.TextShadow()
	}

	return !rd.ThemeSnapshot().NoTextShadow
}

// LineHeight returns the line spacing in pixels.
func (rd *Renderer) LineHeight() float32 {
	return scalar.FloorF(rd.FontSize()*1.45 + 0.5)
}

// TextBaseline places the baseline 0.36 em below the vertical center of r.
func (rd *Renderer) TextBaseline(r image.Rectangle) float32 {
	return float32(r.Min.Y) + float32(r.Dy())*0.5 + rd.FontSize()*0.36
}

// TextResources returns the renderer's font registry and caches, private by default.
func (rd *Renderer) TextResources() *gpu.TextResources {
	if rd.text == nil {
		rd.text = gpu.NewTextResources()
	}

	return rd.text
}

// SetTextResources shares fonts and caches across renderers; nil selects a new private owner.
func (rd *Renderer) SetTextResources(text *gpu.TextResources) {
	rd.text = text
	if rd.R != nil {
		rd.R.SetTextResources(rd.TextResources())
	}
}

// MeasureText uses backend metrics when available, otherwise the renderer's fonts.
func (rd *Renderer) MeasureText(family string, flags int, size float32, s string) (float32, bool) {
	if rd.measureText != nil {
		return rd.measureText(family, flags, size, s)
	}

	if rd.R != nil {
		return rd.R.MeasureText(family, flags, size, s)
	}

	return rd.TextResources().MeasureText(family, flags, size, s)
}

// TextWidth returns the width in pixels, using an estimate if measurement fails.
func (rd *Renderer) TextWidth(s string, bold bool) float32 {
	w, ok := rd.MeasureText(rd.FontFamily(), rd.textFlags(bold), rd.FontSize(), s)
	if !ok {
		return float32(len(s)) * rd.FontSize() * 0.55
	}

	return w
}

// TextIn draws aligned text with an ellipsis if needed and returns the drawn width.
func (rd *Renderer) TextIn(r image.Rectangle, s string, color [4]uint8, align int, bold bool) float32 {
	return rd.TextInPad(r, s, color, align, bold, rd.Pad())
}

// TextInPad draws aligned text with explicit padding; a negative pad uses the default.
func (rd *Renderer) TextInPad(r image.Rectangle, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	if s == "" {
		return 0
	}

	if pad < 0 {
		pad = rd.Pad()
	}

	if strings.Contains(s, "\n") {
		return rd.textLines(r, s, color, align, bold, pad)
	}

	avail := float32(r.Dx() - 2*pad)
	drawn, ell := rd.fitWithEllipsis(s, avail, bold)
	prefix := drawn

	if ell {
		prefix = drawn[:len(drawn)-len("…")]
	}

	tw := rd.TextWidth(drawn, bold)

	var x float32

	switch align {
	case AlignLeft:
		x = float32(r.Min.X + pad)
	case AlignRight:
		x = float32(r.Max.X-pad) - tw
	default:
		x = float32(r.Min.X) + (float32(r.Dx())-tw)*0.5
	}

	base := rd.TextBaseline(r)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	rd.TextOut(x, base, drawn, color, bold)

	if rd.Underline >= 0 && rd.Underline < rd.UnderlineEnd && rd.UnderlineEnd <= len(prefix) {
		// Center the underscore under its character.
		gx := rd.TextWidth(prefix[:rd.Underline], bold)
		gw := rd.TextWidth(prefix[:rd.UnderlineEnd], bold) - gx
		uw := rd.TextWidth("_", bold)
		rd.TextOut(x+gx+(gw-uw)*0.5, base+rd.Px(), "_", color, bold)
	}

	rd.ClipPop()

	return tw
}

// TextOut draws the shadow and text at whole-pixel coordinates without fitting to a box.
func (rd *Renderer) TextOut(x, baseline float32, s string, color [4]uint8, bold bool) {
	family, flags := rd.FontFamily(), rd.textFlags(bold)
	px := scalar.FloorF(x + 0.5)
	py := scalar.FloorF(baseline + 0.5)
	c := RGBA(color)
	// Both shadow styles use filtering.
	if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
		rd.R.SetFont(family, flags|gpu.FontShadow)

		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	}

	rd.R.SetFont(family, flags)
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

// ContentWidth measures the label, icon and any gap between them in pixels.
func (rd *Renderer) ContentWidth(s string, icon icons.Icon, bold bool) float32 {
	w := float32(0)
	if s != "" {
		w = rd.TextWidth(s, bold)
	}

	if !icon.IsZero() {
		w += 16 * rd.Scale()
		if s != "" {
			w += 0.25 * rd.LayoutUnit()
		}
	}

	return w
}

// OutlineRect draws the theme's regular outline around the node.
func (rd *Renderer) OutlineRect(n *Base) {
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)},
		Corners:   CnrAll,
		Outline:   RGBA(rd.Theme.Regular.Outline),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}

// WidgetBut draws a button background, omitting idle flat buttons.
func (rd *Renderer) WidgetBut(w *WCol, rect image.Rectangle, state, corners int) {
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
func (rd *Renderer) WidgetNumbut(w *WCol, rect *image.Rectangle, state, corners int) {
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

// WidgetNumslider draws a slider filled to factor and trims rect for its text.
func (rd *Renderer) WidgetNumslider(w *WCol, rect *image.Rectangle, state, corners int, factor float32) {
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

// WidgetTextbut draws a text field background with selection shading.
func (rd *Renderer) WidgetTextbut(w *WCol, rect image.Rectangle, state, corners int) {
	if state&STSelect != 0 {
		swapShade(w)
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))

	wtb.drawEmboss = state&STAlignDown == 0
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetMenubut draws a menu button and trims rect to leave room for the arrows.
func (rd *Renderer) WidgetMenubut(w *WCol, rect *image.Rectangle, state, corners int) {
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

// WidgetOptionbut draws a checkbox and moves the left edge of rect past it.
func (rd *Renderer) WidgetOptionbut(w *WCol, rect *image.Rectangle, state int) {
	rd.WidgetCheck(w, rect, state, float32(scalar.Btoi(state&STSelect != 0)))
}

// WidgetCheck draws an option box with a checkmark scaled from zero to one.
func (rd *Renderer) WidgetCheck(w *WCol, rect *image.Rectangle, state int, check float32) {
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

// WidgetPulldownbut draws the hover highlight for a pulldown button.
func (rd *Renderer) WidgetPulldownbut(w *WCol, rect image.Rectangle, state, corners int) {
	if state&STHover != 0 {
		w.Inner = w.InnerSel
		copy(w.Text[:3], w.TextSel[:3])

		wtb := rd.newWidgetBase()
		roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))
		rd.widgetbaseDraw(&wtb, w)
	}
}

// WidgetMenuItemBut draws a menu row and insets rect for its contents.
func (rd *Renderer) WidgetMenuItemBut(w *WCol, rect *image.Rectangle) {
	wtb := rd.newWidgetBase()
	padding := int(0.125 * float32(rd.Unit()))

	rect.Min.X += padding

	rect.Max.X -= padding
	roundBoxEdges(rd, &wtb, CnrAll, *rect, rd.WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetListItemBut draws a list row with hover and selection shading.
func (rd *Renderer) WidgetListItemBut(w *WCol, rect image.Rectangle, state int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, CnrAll, rect, rd.WidgetRadius(w))
	listHover(w, state)
	rd.widgetbaseDraw(&wtb, w)
}

// ListItem paints a transitioning row and returns its current text color.
func (rd *Renderer) ListItem(key any, rect image.Rectangle, state int) [4]uint8 {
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

// WidgetBox draws a box using the theme fill unless color supplies a nontransparent override.
func (rd *Renderer) WidgetBox(w *WCol, rect image.Rectangle, corners int, color *[4]uint8) {
	wtb := rd.newWidgetBase()
	wc := *w

	if color != nil && color[3] != 0 {
		wc.Inner = *color
	}

	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(&wc))
	rd.widgetbaseDraw(&wtb, &wc)
}

// WidgetProgress draws a progress bar with factor clamped to [0, 1].
func (rd *Renderer) WidgetProgress(w *WCol, rect image.Rectangle, corners int, factor float32) {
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

// WidgetSwatch draws a color over a checkerboard when the color is translucent.
func (rd *Renderer) WidgetSwatch(w *WCol, rect image.Rectangle, state, corners int, colIn [4]float32) {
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
func (rd *Renderer) WidgetScroll(w *WCol, rect, slider image.Rectangle, pressed bool) {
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

// WidgetTab draws a tab background with the specified rounded corners.
func (rd *Renderer) WidgetTab(w *WCol, rect image.Rectangle, state, corners int) {
	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rd.WidgetRadius(w))
	rd.widgetbaseDraw(&wtb, w)
}

// WidgetMenuBack draws the themed menu background and shadow.
func (rd *Renderer) WidgetMenuBack(rect image.Rectangle, corners int) {
	w := rd.Theme.MenuBack
	f := rd.popupProgress(rd.Theme.Motion.Color)
	inset := min(rect.Dy()/4, scalar.IRound((1-f)*rd.Scale()*3))

	rect.Min.Y += inset

	rect.Max.Y -= inset

	w.Inner[3] = uint8(float32(w.Inner[3]) * (.75 + .25*f))
	rd.drawMenuBackground(&w, rect, corners)
}

// RevealMenu draws a menu from its anchor edge and returns the visible content bounds.
func (rd *Renderer) RevealMenu(rect image.Rectangle, pl *PopupPlacement) image.Rectangle {
	f := rd.popupProgress(rd.Theme.Motion.Expansion)
	if f < 1 {
		owner := rd.painting.Parent
		dx := scalar.IRound(float32(rect.Dx()) * .85 * (1 - f))
		dy := scalar.IRound(float32(rect.Dy()) * .85 * (1 - f))

		switch {
		case pl.SideX != PlaceNone:
			if rect.Min.X < pl.SideX {
				rect.Min.X += dx
			} else {
				rect.Max.X -= dx
			}
		case pl.AtY != PlaceNone && rect.Min.Y < pl.AtY:
			rect.Min.Y += dy
		case pl.AtY == PlaceNone && owner != nil && rect.Max.Y <= owner.Y:
			rect.Min.Y += dy
		default:
			rect.Max.Y -= dy
		}
	}

	w := rd.Theme.MenuBack

	w.Inner[3] = uint8(float32(w.Inner[3]) * (.75 + .25*f))
	rd.drawMenuBackground(&w, rect, CnrAll)

	return rect
}

// WidgetTooltipBack draws the themed tooltip background and shadow.
func (rd *Renderer) WidgetTooltipBack(rect image.Rectangle) {
	rd.drawMenuBackground(&rd.Theme.Tooltip, rect, CnrAll)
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
func (rd *Renderer) ShadowRect(rect image.Rectangle, rad float32) {
	px := rd.Px()
	rd.R.Shadow(float32(rect.Min.X)+px, float32(rect.Min.Y)+px,
		float32(rect.Dx())-2*px, float32(rect.Dy())-2*px, rad,
		float32(rd.Theme.MenuShadowWidth)*rd.Scale(), rd.Theme.MenuShadowFac)
}

// Checker draws a scaled gray checkerboard with cells at least one pixel wide.
func (rd *Renderer) Checker(x, y, w, h float32) {
	dark, light := colorfield.Checker(false), colorfield.Checker(true)
	cell := max(1, scalar.FloorF(colorfield.CheckerSize*rd.Scale()+0.5))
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

// DrawWidget returns the widget's text bounds and whether drawing proceeded.
func (rd *Renderer) DrawWidget(spec *WidgetSpec) (image.Rectangle, bool) {
	if rd == nil || rd.R == nil || spec == nil {
		return image.Rectangle{}, false
	}

	if spec.Clip[2] > spec.Clip[0] {
		x0 := int(scalar.FloorF(spec.Clip[0]))
		y0 := int(scalar.FloorF(spec.Clip[1]))
		rd.ClipPush(x0, y0, int(math.Ceil(float64(spec.Clip[2])))-x0, int(math.Ceil(float64(spec.Clip[3])))-y0)

		defer rd.ClipPop()
	}

	if rd.Clip.Empty() {
		return image.Rectangle{}, false
	}

	return rd.wdDraw(spec), true
}

// Icon draws an icon centered at (cx, cy).
func (rd *Renderer) Icon(icon icons.Icon, cx, cy float32, color *[4]uint8, alpha, size float32) {
	if icon.IsZero() {
		return
	}

	svg := icon.IsSVG()
	s := size

	if s <= 0 {
		s = float32(rd.IconSize())
	}

	var (
		c      [4]float32
		border uint8
	)

	switch tint := icon.Tint(); {
	case color != nil:
		c = RGBA(*color)
	case tint != nil:
		c = *tint
		border = rd.Theme.IconBorder
	default:
		c = RGBA(rd.Theme.Text)
		if !svg {
			c[3] *= 0.9
		}
	}

	c[3] *= alpha
	if svg {
		if c[3] > 0 {
			rd.svgIconDraw(icon, cx, cy, c, s, border)
		}

		return
	}

	icon.DrawVector(rd.R, scalar.FloorF(cx-s*0.5+0.5), scalar.FloorF(cy-s*0.5+0.5), s, c)
}

// DisclosureArrow rotates a right-facing indicator down as its item expands.
func (rd *Renderer) DisclosureArrow(key any, open bool, cx, cy float32, color [4]uint8, alpha, size float32) {
	f := rd.Tween(key, float32(scalar.Btoi(open)), rd.Theme.Motion.Expansion)
	if f == 0 || f == 1 {
		name := icons.RightArrow()
		if f == 1 {
			name = icons.DownArrowHlt()
		}

		rd.Icon(name, cx, cy, &color, alpha, size)

		return
	}

	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size/8, float32(s)*size/8

	ink := RGBAAlpha(color, alpha)
	for _, side := range [...]float32{-2, 2} {
		rd.R.Line(cx-x-side*y, cy-y+side*x, cx+x, cy+y, size/16, ink)
	}
}

// TurningTriangle turns a right-facing arrow through a fraction of a quarter turn.
func (rd *Renderer) TurningTriangle(f, cx, cy float32, color [4]float32, size float32) {
	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size*.25, float32(s)*size*.25
	rd.R.Polygon([][2]float32{
		{cx - x*.65 + y, cy - y*.65 - x},
		{cx - x*.65 - y, cy - y*.65 + x},
		{cx + x, cy + y},
	}, color)
}

// Tria draws a triangle pointing right ('h'), down ('v'), left ('l') or up ('t').
func (rd *Renderer) Tria(cx, cy float32, dir byte, c [4]float32, size float32) {
	s := size
	if s <= 0 {
		s = 0.18 * float32(rd.Unit())
	}

	a, b := s*0.5, s*0.7
	p := [3][2]float32{}

	switch dir {
	case 'v':
		p[0] = [2]float32{cx - s, cy - a}
		p[1] = [2]float32{cx + s, cy - a}
		p[2] = [2]float32{cx, cy + b}
	case 'l':
		p[0] = [2]float32{cx + a, cy - s}
		p[1] = [2]float32{cx + a, cy + s}
		p[2] = [2]float32{cx - b, cy}
	case 't':
		p[0] = [2]float32{cx - s, cy + a}
		p[1] = [2]float32{cx + s, cy + a}
		p[2] = [2]float32{cx, cy - b}
	default: // 'h'
		p[0] = [2]float32{cx - a, cy - s}
		p[1] = [2]float32{cx - a, cy + s}
		p[2] = [2]float32{cx + b, cy}
	}

	rd.R.Polygon(p[:], c)
}

// ChevronDown draws a downward chevron scaled to the UI unit.
func (rd *Renderer) ChevronDown(cx, cy float32, col [4]uint8) {
	c := RGBA(col)
	s := 0.16 * float32(rd.Unit())
	lw := max(1.2, 0.08*float32(rd.Unit()))
	rd.R.Line(cx-s, cy-s*0.45, cx, cy+s*0.55, lw, c)
	rd.R.Line(cx, cy+s*0.55, cx+s, cy-s*0.45, lw, c)
}

// TextIcon draws a label with an optional icon, dimming the icon when disabled.
func (rd *Renderer) TextIcon(r image.Rectangle, s string, icon icons.Icon, color [4]uint8, align int, enabled bool) {
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}

	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

// ChoiceTextIcon dims idle toggle and enum icons without dimming their labels.
func (rd *Renderer) ChoiceTextIcon(r image.Rectangle, s string, icon icons.Icon, color [4]uint8, align, state int) {
	alpha := float32(1)
	if state&STDisabled != 0 {
		alpha = 0.5
	}

	if state&(STSelect|STHover) == 0 {
		alpha *= 0.75
		if icon.Tint() != nil {
			alpha *= 0.8
		}
	}

	rd.textIconAlpha(r, s, icon, color, align, alpha)
}

// TextWidthN measures the first n bytes of s, using all of s if n is out of range.
func (rd *Renderer) TextWidthN(s string, n int) float32 {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	return rd.TextWidth(s[:n], false)
}

// TextUnderline selects the menu shortcut byte to underline.
func (rd *Renderer) TextUnderline(index int) {
	rd.Underline = index
	rd.UnderlineEnd = index + 1
}

// TextUnderlineRange selects the byte range [start, end) to underline.
func (rd *Renderer) TextUnderlineRange(start, end int) {
	rd.Underline = start
	rd.UnderlineEnd = end
}

// ImeCaretOffset returns the width in pixels of the composed text before the IME caret.
func (rd *Renderer) ImeCaretOffset(c *ImeComp, bold bool) float32 {
	if len(c.Text) == 0 || c.Cursor < 0 {
		return 0
	}

	return rd.TextWidth(c.Text[:min(c.Cursor, len(c.Text))], bold)
}

// ImeDrawUnderline underlines composed text with a thicker line under the clause being converted.
func (rd *Renderer) ImeDrawUnderline(c *ImeComp, x, bottom, clipW float32, color [4]uint8, bold bool) {
	if len(c.Text) == 0 {
		return
	}

	y := bottom - 6
	w := min(rd.TextWidth(c.Text, bold), clipW-2)
	rd.Fill(scalar.FloorF(x), y-1, w, 1, color)

	if c.SelStart >= 0 && c.SelEnd > c.SelStart && c.SelEnd <= len(c.Text) {
		sx := x + rd.TextWidth(c.Text[:c.SelStart], bold)
		sw := rd.TextWidth(c.Text[c.SelStart:c.SelEnd], bold)
		rd.Fill(scalar.FloorF(sx), y-2, min(sw, clipW-2), 2, color)
	}
}

// DrawNodeImage draws the widget's image in r with the given opacity.
func (rd *Renderer) DrawNodeImage(n *Base, r image.Rectangle, alpha float32) {
	rd.nodeImageDraw(n, r, alpha)
}

// DrawNodeImageFit draws a specific image frame with explicit fitting and destination bounds.
func (rd *Renderer) DrawNodeImageFit(n *Base, fit, frame int, box [4]float32, alpha float32) {
	rd.imageRefDraw(n.Ctx(), nodeImageRef(n), fit, frame, box, alpha)
}

// ScrollerDraw paints the track and thumb using the current theme and fade level.
func (rd *Renderer) ScrollerDraw(track, thumb image.Rectangle, alpha int, pressed bool) {
	alphaFac := (float32(alpha)/255.0)*(1.0-0.4) + 0.4
	wc := rd.Theme.Scroll

	if wc.Inner[3] == 0 {
		wc.Inner[3] = uint8(0.25 * float32(alpha))
	} else {
		wc.Inner[3] = uint8(float32(wc.Inner[3]) * alphaFac)
	}

	wc.Item[3] = uint8(float32(wc.Item[3]) * alphaFac)
	wc.Outline[3] = 0 // also disables the emboss
	rd.WidgetScroll(&wc, track, thumb, pressed)
}

// Scale returns the local view scale, falling back to the context scale or one.
func (rd *Renderer) Scale() float32 {
	if rd != nil && rd.ViewScale > 0 {
		return rd.ViewScale
	}

	if rd != nil && rd.Ctx != nil {
		return rd.Ctx.Scale()
	}

	return 1
}

// LayoutUnit returns the widget height before pixel snapping.
func (rd *Renderer) LayoutUnit() float32 {
	return layoutUnit(rd.Scale())
}

// Unit returns the pixel height for drawing a standard widget.
func (rd *Renderer) Unit() int {
	return unitForScale(rd.Scale())
}

// Px is the renderer-context equivalent of Px.
func (rd *Renderer) Px() float32 {
	dpi := int(72*rd.Scale() + 1e-4)

	return float32(max(1, dpi/64))
}

// LayoutPad returns unrounded padding for measurement and placement.
func (rd *Renderer) LayoutPad() float32 {
	return 0.4 * rd.LayoutUnit()
}

// Pad is the renderer-context equivalent of Pad.
func (rd *Renderer) Pad() int {
	return int(scalar.FloorF(0.4*float32(rd.Unit()) + 0.5))
}

// IconSize is the renderer-context equivalent of IconSize.
func (rd *Renderer) IconSize() int {
	return scalar.IRound(16 * rd.Scale())
}

// WidgetRadius returns a widget's corner radius at this renderer's scale.
func (rd *Renderer) WidgetRadius(w *WCol) float32 {
	return w.Roundness * float32(rd.Unit())
}

// SpaceX returns horizontal widget spacing at this renderer's scale.
func (rd *Renderer) SpaceX() float32 {
	return 8 * rd.Scale()
}

// SpaceY returns vertical widget spacing at this renderer's scale.
func (rd *Renderer) SpaceY() float32 {
	return max(1, 2*rd.Scale())
}

// ThemeSnapshot returns the renderer context's immutable theme, or its theme
// snapshot when the renderer is not attached to a context.
func (rd *Renderer) ThemeSnapshot() *Theme {
	if rd != nil && rd.Ctx != nil {
		return rd.Ctx.ThemeSnapshot()
	}

	if rd != nil && rd.Theme != nil {
		return rd.Theme
	}

	return DefaultTheme()
}

// Shader draws GLSL ES 3.00; the optional fallback fills top-down, straight-alpha RGBA bytes.
func (rd *Renderer) Shader(
	rect image.Rectangle,
	source string,
	uniforms gpu.Uniforms,
	fallback ...func([]byte, int, int),
) error {
	if rd.R == nil || !rd.ClipVisible(rect) || rect.Empty() {
		return nil
	}

	w, h := rect.Dx(), rect.Dy()
	if w <= 0 || h <= 0 || w > (1<<26)/h {
		return errors.New("rasm: shader target exceeds 64 megapixels")
	}

	if len(fallback) > 1 {
		return errors.New("rasm: expected at most one shader fallback")
	}

	owner := rd
	if rd.Ctx != nil && rd.Ctx.RD != nil {
		owner = rd.Ctx.RD
	}

	if owner.shaders == nil {
		owner.shaders = &shaderState{}
		if owner.Ctx != nil {
			owner.shaders.cache = owner.Ctx.GPU().NewShaderCache()
		}
	}

	s := owner.shaders
	n := w * h

	if cap(s.rgba) < n*4 {
		s.rgba = make([]byte, n*4)
		s.image.PX = make([]uint32, n)
	}

	rgba := s.rgba[:n*4]
	if err := s.cache.Render(rgba, w, h, source, uniforms); err != nil {
		if len(fallback) == 0 || fallback[0] == nil || !errors.Is(err, gpu.ErrShaderUnavailable) {
			return err
		}

		clear(rgba)
		fallback[0](rgba, w, h)
	}

	s.image.W, s.image.H = w, h
	s.image.PX = s.image.PX[:n]
	imbuf.Premultiply(s.image.PX, rgba, n)
	rd.R.DrawImage(float32(rect.Min.X), float32(rect.Min.Y), float32(w), float32(h), &s.image, nil, 1, 0)

	return nil
}

// Device returns the current frame's borrowed GPU device or nil during software rendering and measurement.
func (rd *Renderer) Device() gpu.Device {
	return rd.R.Device()
}

// DrawTarget composites a retained GPU image in widget draw order with the current clip.
func (rd *Renderer) DrawTarget(rect image.Rectangle, target gpu.Target) error {
	return rd.DrawTargetAlpha(rect, target, 1)
}

// DrawTargetAlpha draws a target with opacity in [0,1] without changing its pixels.
func (rd *Renderer) DrawTargetAlpha(rect image.Rectangle, target gpu.Target, alpha float32) error {
	return rd.R.DrawTarget(
		float32(rect.Min.X),
		float32(rect.Min.Y),
		float32(rect.Dx()),
		float32(rect.Dy()),
		target,
		alpha,
	)
}

// TeIndexAt returns the byte index nearest the given pixel position.
func (rd *Renderer) TeIndexAt(te *TextEdit, px float32) int {
	px += te.Scroll

	prev := float32(0)

	i := 0
	for i < te.Len {
		nx := teStep(te, i, true, false)
		w := rd.maskedWidth(te.Text, nx, te.maskString())

		if px < (prev+w)*0.5 {
			return i
		}

		prev = w
		i = nx
	}

	return te.Len
}

// TeClick positions the caret at px, optionally extending the selection.
func (rd *Renderer) TeClick(te *TextEdit, px float32, extend bool) {
	te.moveTo(rd.TeIndexAt(te, px), extend)
}

// TeDrag extends the selection to the given pixel position.
func (rd *Renderer) TeDrag(te *TextEdit, px float32) {
	if te.Anchor < 0 {
		te.Anchor = te.Caret
	}

	te.Caret = rd.TeIndexAt(te, px)
}

// TeDraw draws the field's visible text, selection, IME composition and caret.
func (rd *Renderer) TeDraw(te *TextEdit, rect *image.Rectangle, color [4]uint8) {
	p := rd.Pad()
	inner := max(1, float32(rect.Dx()-2*p))
	mask := te.maskString()
	ime := &te.Ime
	// an IME composition sits at the caret and the caret moves into it
	compW := float32(0)
	if len(ime.Text) > 0 {
		compW = rd.TextWidth(ime.Text, false)
	}

	textPx := rd.maskedWidth(te.Text, te.Caret, mask)
	caretPx := textPx + rd.ImeCaretOffset(ime, false)

	if caretPx-te.Scroll > inner {
		te.Scroll = caretPx - inner
	} else if caretPx-te.Scroll < 0 {
		te.Scroll = caretPx
	}

	tx := float32(rect.Min.X+p) - te.Scroll
	h := float32(rect.Dy())
	rd.ClipPush(rect.Min.X+1, rect.Min.Y, rect.Dx()-2, rect.Dy())
	ime.SetAnchor(image.Rectangle{})

	if _, _, ok := te.selection(); ok {
		ax := rd.maskedWidth(te.Text, te.Anchor, mask)
		ime.SetAnchor(Pixels(scalar.IRound(tx+ax), rect.Min.Y, 1, rect.Dy()))

		m := 0.15 * h
		rd.Fill(tx+min(ax, textPx), float32(rect.Min.Y)+m, max(ax, textPx)-min(ax, textPx), h-2*m, rd.Theme.Selection)
	}

	caret := scalar.ClampI(te.Caret, 0, len(te.Text))

	switch {
	case len(ime.Text) > 0: // text before the caret, the composite, the text after it
		cx := tx + textPx
		rd.TextOut(tx, rd.TextBaseline(*rect), te.Text[:caret], color, false)
		rd.TextOut(cx, rd.TextBaseline(*rect), ime.Text, color, false)
		rd.TextOut(cx+compW, rd.TextBaseline(*rect), te.Text[caret:], color, false)
		rd.ImeDrawUnderline(ime, cx, float32(rect.Max.Y), float32(rect.Dx()), color, false)
	case mask != "":
		rd.TextOut(tx, rd.TextBaseline(*rect), MaskText(te.Text, te.Len, mask), color, false)
	default:
		rd.TextOut(tx, rd.TextBaseline(*rect), te.Text[:scalar.ClampI(te.Len, 0, len(te.Text))], color, false)
	}

	m := 0.2 * h
	rd.Fill(scalar.FloorF(tx+caretPx), float32(rect.Min.Y)+m, max(1, scalar.FloorF(0.1*float32(rd.Unit())+0.5)),
		h-2*m, rd.Theme.Cursor)
	rd.ClipPop()
	ImeSetCandidate(ime, int(scalar.FloorF(tx+caretPx))+5, rect.Max.Y+1)
	ImeSetCaret(ime, int(scalar.FloorF(tx+caretPx)), rect.Min.Y,
		int(scalar.FloorF(0.1*float32(rd.Unit())+0.5)), rect.Dy())
}

// Tween samples a visual at draw time, using a stable comparable key local to this widget.
func (rd *Renderer) Tween(key any, target float32, timing Transition) float32 {
	v := rd.tracks()
	if v == nil {
		return target
	}

	if math.IsNaN(float64(target)) || math.IsInf(float64(target), 0) {
		delete(v.values, key)

		return target
	}

	t := paintChannel(&v.values, key, target)

	return t.sample(rd, target, timing, lerpPaint)
}

// WidgetState animates the widget's primary colors during drawing; use the package-level [WidgetState] for immediate colors.
func (rd *Renderer) WidgetState(palette *WCol, state int) WCol {
	w := WidgetState(palette, state)
	if state&STNoEmboss != 0 {
		w.Text = rd.Theme.Text
		if state&STDisabled != 0 {
			w.Text[3] /= 2
		} else if state&(STHover|STSelect) != 0 {
			w.Text = rd.Theme.TextHi
		}
	}

	return rd.ItemState(nil, w, state)
}

// ItemState animates each row or part independently using a stable, comparable key and its target colors.
func (rd *Renderer) ItemState(key any, target WCol, state int) WCol {
	v := rd.tracks()
	if v == nil {
		return target
	}

	const pressed = 1 << 30

	if key == nil && rd.painting.Pressed() {
		state |= pressed
	}

	t := paintChannel(&v.styles, key, target)
	change := state ^ t.state

	t.state = state

	m := rd.Theme.Motion
	timing := m.Color

	switch {
	case change == 0 && t.to == target:
		timing = t.timing
	case change&(STDisabled|STTextInput) != 0:
	case change&pressed != 0:
		timing = m.Press
	case change&STSelect != 0 && key != nil:
		timing = m.Selection
	case change&STSelect == 0 && change&STHover != 0:
		timing = m.Hover
	}

	return t.sample(rd, target, timing, lerpPalette)
}

func (rd *Renderer) pushFrame(frame *Renderer) {
	frame.takeIdleClips(rd)

	rd.frameStack = append(rd.frameStack, frame)
}

func (rd *Renderer) popFrame(frame *Renderer) {
	n := len(rd.frameStack)
	if n == 0 || rd.frameStack[n-1] != frame {
		panic("rasm: render frame stack corrupted")
	}

	rd.frameStack[n-1] = nil
	rd.frameStack = rd.frameStack[:n-1]
	rd.takeIdleClips(frame)
}

// Move unused storage, never sharing clip history between active frames.
func (rd *Renderer) takeIdleClips(from *Renderer) {
	if len(rd.stack) == 0 && len(from.stack) == 0 && cap(from.stack) > cap(rd.stack) {
		rd.stack, from.stack = from.stack, nil
	}
}

func (rd *Renderer) currentFrame() *Renderer {
	if n := len(rd.frameStack); n > 0 {
		return rd.frameStack[n-1]
	}

	return nil
}

// clipApply pushes the clip into the raster.
func (rd *Renderer) clipApply() {
	if rd.R == nil {
		return
	}

	c := rd.Clip
	if c.Empty() {
		c = image.Rect(-10, -10, -9, -9) // A zero-sized raster clip disables clipping.
	}

	rd.R.SetClip(c.Min.X, c.Min.Y, c.Dx(), c.Dy())
}

func (rd *Renderer) textLines(r image.Rectangle, s string, color [4]uint8, align int, bold bool, pad int) float32 {
	lines := 1 + strings.Count(s, "\n")
	lh := rd.LineHeight()
	y := float32(r.Min.Y) + (float32(r.Dy())-float32(lines)*lh)*0.5
	widest := float32(0)

	for line := range strings.SplitSeq(s, "\n") {
		lr := Pixels(r.Min.X, int(y), r.Dx(), int(lh))
		if w := rd.TextInPad(lr, line, color, align, bold, pad); w > widest {
			widest = w
		}

		y += lh
	}

	return widest
}

// fitWithEllipsis reports truncation and returns just an ellipsis if no prefix fits.
func (rd *Renderer) fitWithEllipsis(s string, avail float32, bold bool) (string, bool) {
	if rd.TextWidth(s, bold) <= avail {
		return s, false
	}

	const ellipsis = "…"

	avail -= rd.TextWidth(ellipsis, bold)

	lo, hi := 0, len(s)
	for lo+1 < hi {
		mid := lo + (hi-lo)/2
		for mid < hi && s[mid]&0xc0 == 0x80 {
			mid++
		}

		if mid == hi {
			mid--
			for mid > lo && s[mid]&0xc0 == 0x80 {
				mid--
			}

			if mid == lo {
				break
			}
		}

		if rd.TextWidth(s[:mid], bold) <= avail {
			lo = mid
		} else {
			hi = mid
		}
	}

	return s[:lo] + ellipsis, true
}

func (rd *Renderer) newWidgetBase() widgetBase {
	return widgetBase{
		p:           gpu.WidgetBase{Pixelsize: rd.Px()},
		drawInner:   true,
		drawOutline: true,
		drawEmboss:  true,
	}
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
		width := scalar.ClampF(1+w.BorderExtra, 0, 16)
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

func (rd *Renderer) numberZones(w WCol, rect image.Rectangle, state, corners int, rad float32) {
	px := int(rd.Px())
	width := min(rect.Dx()/3, int(float32(rect.Dy())*0.7))

	copy(w.Item[:3], w.Text[:3])

	draw := func(r image.Rectangle, mask int, radius float32, side byte, hover bool) {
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

	left.Max.X = rect.Min.X + width + px
	draw(left, corners&^(CnrTR|CnrBR), rad, 'l', state&STHoverLeft != 0)

	right := rect

	right.Min.X = rect.Max.X - width - px
	draw(right, corners&^(CnrTL|CnrBL), rad, 'r', state&STHoverRight != 0)

	rect.Min.X += width - px

	rect.Max.X -= width - px
	draw(rect, 0, 0, 0, state&(STHoverLeft|STHoverRight) == 0)
}

func (rd *Renderer) sliderFill(w *WCol, rect image.Rectangle, corners int, factor, rad float32) {
	factorDiscard := float32(1)

	factor = scalar.ClampF(factor, 0, 1)

	width := float32(rect.Dx())
	factorUI := factor * width
	minWidth := 2 * rad

	switch {
	case factorUI > width-rad:
		factorDiscard = factor // left + middle + right
	case factorUI > minWidth:
		corners &^= CnrTR | CnrBR // left + middle

		rect.Max.X = rect.Min.X + int(factorUI)
	default:
		corners &^= CnrTR | CnrBR // left part

		rect.Max.X = rect.Min.X + int(minWidth)
		factorDiscard = factorUI / minWidth
	}

	wtb := rd.newWidgetBase()
	roundBoxEdges(rd, &wtb, corners, rect, rad)

	wtb.drawOutline, wtb.drawEmboss = false, false

	// Keep only the left fraction of the rounded fill.
	rd.ClipPush(rect.Min.X, rect.Min.Y-1, int(math.Ceil(float64(float32(rect.Dx())*factorDiscard))), rect.Dy()+2)
	rd.widgetbaseDraw(&wtb, w)
	rd.ClipPop()
}

func (rd *Renderer) optionRect(rect image.Rectangle) (image.Rectangle, int) {
	delta := int((float32(rect.Dy()) - 2*rd.Px()) / 6)

	rect.Max.X = rect.Min.X + rect.Dy() - 2*delta

	rect.Min.Y += delta

	rect.Max.Y -= delta

	return rect, rect.Max.X + int(float32(delta)*0.9)
}

func (rd *Renderer) drawMenuBackground(w *WCol, rect image.Rectangle, corners int) {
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

// Narrow the margins when the text would otherwise exceed the available width.
func (rd *Renderer) wdTextIn(r image.Rectangle, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}

	tw := rd.TextWidth(s, false)
	pad := rd.Pad()

	if tw+2*float32(pad) > float32(r.Dx()) {
		pad = max(0, int(scalar.FloorF((float32(r.Dx())-tw)*0.5)))
	}

	rd.TextInPad(r, s, color, align, false, pad)
}

// Place the label left and value right, centering either when it appears alone.
func (rd *Renderer) wdNumberTexts(r image.Rectangle, label, val string, color [4]uint8) {
	if label != "" && val != "" {
		vw := rd.TextWidth(val, false)
		lr := r

		lr.Max.X = int(float32(r.Max.X) - vw - float32(rd.Pad()))
		rd.TextIn(lr, label, color, AlignLeft, false)
		rd.TextIn(r, val, color, AlignRight, false)

		return
	}

	if val == "" {
		val = label
	}

	rd.TextIn(r, val, color, AlignCenter, false)
}

// Center text vertically in TextRect or use the widget's placement when its width is nonpositive.
func (rd *Renderer) wdTextAt(w *WidgetSpec, fallback image.Rectangle, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}

	if w.TextRect[2] <= 0 {
		a := align
		if a < 0 {
			a = AlignLeft
		}

		rd.TextIn(fallback, s, color, a, false)

		return
	}

	tr := wdRect(w.TextRect)
	tw := rd.TextWidth(s, false)
	x := w.TextRect[0]

	switch align {
	case AlignCenter:
		x += (w.TextRect[2] - tw) * 0.5
	case AlignRight:
		x += w.TextRect[2] - tw
	}

	rd.TextOut(x, rd.TextBaseline(tr), s, color, false)
}

func (rd *Renderer) wdDraw(w *WidgetSpec) image.Rectangle {
	r := wdRect(w.Rect)
	st := wsState(w.State)

	switch w.Kind {
	case WidgetKindButton, WidgetKindToggle, WidgetKindArrow:
		rd.wdButton(w, r, st)
	case WidgetKindCheckbox, WidgetKindRadio:
		return rd.wdOption(w, r, st)
	case WidgetKindNumber, WidgetKindSlider, WidgetKindText:
		return rd.wdField(w, r, st)
	case WidgetKindMenu, WidgetKindPulldown:
		return rd.wdMenu(w, r, st)
	case WidgetKindMenuItem:
		return rd.wdMenuItem(w, r)
	case WidgetKindListItem, WidgetKindDisclosure:
		return rd.wdListItem(w, r, st)
	case WidgetKindSwatch:
		rd.wdSwatch(w, r, st&^STSelect)
	case WidgetKindProgress:
		wc := WidgetState(&rd.Theme.Progress, st&STDisabled)
		rd.WidgetProgress(&wc, r, w.Corners, w.Value)
		rd.TextIn(r, w.Text, wc.Text, AlignCenter, false)
	case WidgetKindTab:
		return rd.wdTab(w, r)
	case WidgetKindPanelHeader:
		return rd.wdPanelHeader(w, r, st)
	case WidgetKindMenuBack:
		rd.WidgetMenuBack(r, w.Corners)
	case WidgetKindTooltipBack:
		rd.WidgetTooltipBack(r)
	case WidgetKindBox:
		rd.WidgetBox(&rd.Theme.Box, r, w.Corners, nil)
	case WidgetKindSeparator:
		rd.wdSeparator(r, st)
	case WidgetKindLabel:
		return rd.wdLabel(w, r)
	}

	return r
}

func (rd *Renderer) wdButton(w *WidgetSpec, r image.Rectangle, st int) {
	theme := &rd.Theme.Regular
	if w.Kind == WidgetKindToggle {
		theme = &rd.Theme.Toggle
	}

	wc := WidgetState(theme, st)
	rd.WidgetBut(&wc, r, st, w.Corners) // flat: nothing unless hovered

	tc := wc.Text
	if st&STNoEmboss != 0 {
		tc = rd.Theme.Text
	}

	if w.Kind != WidgetKindArrow {
		rd.wdTextIn(r, w.Text, tc, w.textAlign(AlignCenter))

		return
	}

	dir := int(w.Value) // 0 right, 1 down, 2 left, 3 up
	d := byte('h')

	if dir >= 1 && dir <= 3 {
		d = "hvlt"[dir]
	}

	size := 0.2*min(float32(r.Dx()), float32(r.Dy())) + 0.5
	rd.Tria(float32(r.Min.X)+float32(r.Dx())*0.5, float32(r.Min.Y)+float32(r.Dy())*0.5,
		d, RGBA(tc), size)
}

func (rd *Renderer) wdOption(w *WidgetSpec, r image.Rectangle, st int) image.Rectangle {
	wc := WidgetState(&rd.Theme.Option, st)
	if w.Kind == WidgetKindCheckbox {
		rd.WidgetOptionbut(&wc, &r, st)
	} else {
		rt, textX := rd.optionRect(r)
		wtb := rd.newWidgetBase()
		roundBoxEdges(rd, &wtb, CnrAll, rt, 0.5*float32(rt.Dy()))
		rd.widgetbaseDraw(&wtb, &wc)

		if st&STSelect != 0 {
			rd.R.Circle(
				float32(rt.Min.X)+float32(rt.Dx())*0.5,
				float32(rt.Min.Y)+float32(rt.Dy())*0.5,
				float32(rt.Dy())*0.2, 0, RGBA(wc.Item))
		}

		r.Min.X = textX
	}

	rd.TextInPad(r, w.Text, wc.Text, AlignLeft, false, 0)

	return r
}

func (rd *Renderer) wdField(w *WidgetSpec, r image.Rectangle, st int) image.Rectangle {
	if w.Kind == WidgetKindText {
		if w.State&WsEditing != 0 {
			st = STSelect | STTextInput
		}

		wc := WidgetState(&rd.Theme.Textfield, st)
		rd.WidgetTextbut(&wc, r, st, w.Corners)
		rd.TextIn(r, w.Text, wc.Text, AlignLeft, false)

		return r
	}

	if w.State&WsEditing != 0 { // The caller draws the text while editing.
		wc := WidgetState(&rd.Theme.Textfield, STSelect|STTextInput)
		rd.WidgetTextbut(&wc, r, STSelect, w.Corners)

		return r
	}

	var wc WCol

	if w.Kind == WidgetKindNumber {
		wc = WidgetState(&rd.Theme.Num, st)
		rd.WidgetNumbut(&wc, &r, st, w.Corners)
	} else {
		wc = WidgetState(&rd.Theme.Numslider, st)
		rd.WidgetNumslider(&wc, &r, st, w.Corners, w.Value)
	}

	rd.wdNumberTexts(r, w.Text, w.Text2, wc.Text)

	return r
}

func (rd *Renderer) wdMenu(w *WidgetSpec, r image.Rectangle, st int) image.Rectangle {
	if w.Kind == WidgetKindMenu {
		wc := WidgetState(&rd.Theme.Menu, st)
		rd.WidgetMenubut(&wc, &r, st, w.Corners)
		rd.wdTextIn(r, w.Text, wc.Text, w.textAlign(AlignLeft))

		return r
	}

	wc := WidgetState(&rd.Theme.Pulldown, st&^STSelect)
	pst := st

	if st&STSelect != 0 {
		pst = STHover
	}

	rd.WidgetPulldownbut(&wc, r, pst, w.Corners)
	rd.wdTextAt(w, r, w.Text, wc.Text, w.textAlign(AlignCenter))

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdMenuItem(w *WidgetSpec, r image.Rectangle) image.Rectangle {
	mst := 0
	if w.State&WsDisabled != 0 {
		mst = STDisabled
	}

	if w.State&WsHover != 0 {
		mst |= STHover
	}

	if w.State&(WsSelected|WsPressed) != 0 {
		mst |= STActiveDefault
	}

	wc := WidgetStateMenuItem(&rd.Theme.MenuItem, mst)
	if mst&(STHover|STActiveDefault) != 0 {
		wr := r
		rd.WidgetMenuItemBut(&wc, &wr)
	}

	check := int(w.Value)
	if check == 1 || check == 2 {
		s := scalar.IRound(0.6 * float32(rd.Unit()))
		cr := Pixels(int(w.Aux[0]-float32(s)*0.5), int(w.Aux[1]-float32(s)*0.5), s, s)
		cst := 0

		if check == 2 {
			cst = STSelect
		}

		oc := WidgetState(&rd.Theme.Option, cst)
		rd.WidgetOptionbut(&oc, &cr, cst)
	}

	rd.wdMenuText(w, r, wc.Text)

	if check == 3 {
		ac := wc.Text

		ac[3] = uint8(float32(ac[3]) * 0.8)
		rd.Icon(icons.RightArrow(), float32(r.Max.X)-0.5*float32(rd.Unit()),
			float32(r.Min.Y)+float32(r.Dy())*0.5, &ac, 1.0, 0.6*float32(rd.Unit()))
	}

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdMenuText(w *WidgetSpec, r image.Rectangle, tc [4]uint8) {
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	defer rd.ClipPop()

	rd.wdTextAt(w, r, w.Text, tc, AlignLeft)

	if w.Text2 == "" {
		return
	}

	sc := tc

	sc[3] = uint8(float32(sc[3]) * 0.75)

	sw := rd.TextWidth(w.Text2, false)
	right := float32(r.Max.X - rd.Pad())

	if w.TextRect[2] > 0 {
		right = w.TextRect[0] + w.TextRect[2]
	}

	rd.TextOut(right-sw, rd.TextBaseline(r), w.Text2, sc, false)
}

func (rd *Renderer) wdListItem(w *WidgetSpec, r image.Rectangle, st int) image.Rectangle {
	disclosure := w.Kind == WidgetKindDisclosure
	if !disclosure || st&(STHover|STSelect) != 0 {
		wc := WidgetState(&rd.Theme.ListItem, st&STSelect)
		rd.WidgetListItemBut(&wc, r, st&(STSelect|STHover))
	}

	tc := rd.Theme.ListItem.Text
	align := w.Align

	if disclosure {
		tc = rd.Theme.Text
		align = AlignLeft
	}

	if st&STSelect != 0 {
		tc = rd.Theme.ListItem.TextSel
	}

	tc = w.textColor(tc)

	if disclosure && w.Aux[0] > 0 {
		name := icons.DisclosureTriRight()
		if w.State&WsOpen != 0 {
			name = icons.DisclosureTriDown()
		}

		rd.Icon(name, w.Aux[0], float32(r.Min.Y)+float32(r.Dy())*0.5, &tc, 0.8, 0)
	}

	rd.wdTextAt(w, r, w.Text, tc, align)

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdSwatch(w *WidgetSpec, r image.Rectangle, st int) {
	wc := WidgetState(&rd.Theme.Regular, st)
	opaque := w.Color

	opaque[3] = 1
	rd.WidgetSwatch(&wc, r, st, w.Corners, opaque)

	if w.Color[3] < 1 {
		rd.ClipPush(r.Min.X+r.Dx()/2, r.Min.Y-2, r.Dx(), r.Dy()+4)
		rd.WidgetSwatch(&wc, r, st, w.Corners, w.Color)
		rd.ClipPop()
	}
}

func (rd *Renderer) wdTab(w *WidgetSpec, r image.Rectangle) image.Rectangle {
	active := w.State&WsSelected != 0
	tw := rd.Theme.Tab

	if !active && w.State&WsHover != 0 {
		WidgetActiveColor(&tw)
	}

	bg, tc := tw.Inner, tw.Text
	if active {
		bg, tc = tw.InnerSel, tw.TextSel
	}

	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()),
		rd.WidgetRadius(&rd.Theme.Tab), w.Corners, RGBA(bg))

	tc = w.textColor(tc)
	if w.TextRect[2] > 0 {
		tr := wdRect(w.TextRect)
		rd.TextInPad(tr, w.Text, tc, w.textAlign(AlignCenter), false, 0)

		return tr
	}

	rd.TextIn(r, w.Text, tc, AlignCenter, false)

	return r
}

func (rd *Renderer) wdPanelHeader(w *WidgetSpec, r image.Rectangle, st int) image.Rectangle {
	hh := r.Dy()
	uu := float32(rd.Unit())
	rad := rd.Theme.PanelRoundness * 0.5 * uu
	hc := rd.Theme.Regular

	hc.Inner = rd.Theme.PanelHeader

	if st&STHover != 0 {
		WidgetActiveColor(&hc)
	}

	rd.RoundBox(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(hh), rad, w.Corners,
		RGBA(hc.Inner))

	if w.State&WsFlat == 0 {
		rd.wdPanelArrow(w, r)
	}

	tr := image.Rectangle{Min: image.Pt(r.Min.X+int(1.1*uu)-rd.Pad(), r.Min.Y), Max: image.Pt(r.Max.X, r.Max.Y+2)}
	if w.TextRect[2] > 0 {
		tr.Max.X = scalar.IRound(w.TextRect[0] + w.TextRect[2])
	}

	style := rd.Shadow

	rd.Shadow = 3 // Change the shadow style without enabling shadows.
	rd.TextIn(tr, w.Text, w.textColor(rd.Theme.Text), AlignLeft, false)

	rd.Shadow = style

	c := RGBA(rd.Theme.PanelOutline)
	if c[3] > 0 {
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect:      [4]float32{float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(hh)},
			Rad:       rad,
			Radi:      rad - 1,
			Corners:   w.Corners,
			Outline:   c,
			Pixelsize: 1,
		})
	}

	return tr
}

func (rd *Renderer) wdPanelArrow(w *WidgetSpec, r image.Rectangle) {
	hh := float32(r.Dy())
	isz := float32(rd.IconSize())
	name := icons.RightArrow()
	offset := float32(0.17)

	if w.State&WsOpen != 0 {
		name = icons.DownArrowHlt()
		offset = 0.14
	}

	alpha := float32(0.8)
	if w.State&WsDisabled != 0 {
		alpha = 0.4
	}

	icy := float32(r.Min.Y) + hh - hh*offset - isz*0.5
	rd.Icon(name, float32(r.Min.X)+hh*0.2+isz*0.5, icy, &rd.Theme.Text, alpha, 0)
}

func (rd *Renderer) wdSeparator(r image.Rectangle, st int) {
	f := float32(1)
	if st&STDisabled != 0 {
		f = 0.5
	}

	c := RGBAAlpha(rd.Theme.Text, 0.15*f)
	if r.Dy() > r.Dx() {
		rd.FillF(float32(r.Min.X+r.Dx()/2), float32(r.Min.Y), 1, float32(r.Dy()), c)
	} else {
		rd.FillF(float32(r.Min.X), float32(r.Min.Y+r.Dy()/2), float32(r.Dx()), 1, c)
	}
}

func (rd *Renderer) wdLabel(w *WidgetSpec, r image.Rectangle) image.Rectangle {
	tc := w.textColor(rd.Theme.Text)
	if w.Color[3] >= 0 {
		for k := range 4 {
			tc[k] = uint8(scalar.ClampF(w.Color[k]*255+0.5, 0, 255))
		}
	}

	rd.wdTextAt(w, r, w.Text, tc, w.Align)

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) svgIconDraw(icon icons.Icon, cx, cy float32, c [4]float32, s float32, border uint8) {
	size := max(int(s+0.5), 1)
	cache := &rd.icons

	if rd.Ctx != nil && rd.Ctx.RD != nil {
		cache = &rd.Ctx.RD.icons
	}

	ib := cache.Bitmap(icon, size, c, border)

	if ib == nil {
		return
	}

	x := scalar.FloorF(cx - float32(ib.W)*0.5 + 0.5)
	y := scalar.FloorF(cy - float32(ib.H)*0.5 + 0.5)
	rd.R.DrawImage(x, y, float32(ib.W), float32(ib.H), ib, nil, c[3], 0)
}

func (rd *Renderer) textIconAlpha(
	r image.Rectangle,
	s string,
	icon icons.Icon,
	color [4]uint8,
	align int,
	alpha float32,
) {
	if icon.IsZero() {
		rd.TextIn(r, s, color, align, false)

		return
	}

	var tint *[4]uint8

	if icon.Tint() == nil {
		tint = &[4]uint8{color[0], color[1], color[2], 255}
	}

	if s == "" {
		rd.Icon(icon, TextIconCX(r, s), float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)

		return
	}

	// Reserve space on the left before aligning the label.
	rd.Icon(icon, textIconLeftCX(rd, r), float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)

	r.Min.X += rd.IconSize() + scalar.IRound(2*rd.Scale())
	rd.TextIn(r, s, color, align, false)
}

func (rd *Renderer) imageBounds(box [4]float32) image.Rectangle {
	bounds := image.Rectangle{
		Min: image.Pt(int(math.Floor(float64(box[0]))), int(math.Floor(float64(box[1])))),
		Max: image.Pt(int(math.Ceil(float64(box[0]+box[2]))), int(math.Ceil(float64(box[1]+box[3])))),
	}

	return bounds.Intersect(rd.Clip)
}

func (rd *Renderer) imageRefDraw(ctx *Context, r *imageRef, fit, frame int, box [4]float32, alpha float32) {
	if r == nil || rd.R == nil || box[2] <= 0 || box[3] <= 0 {
		return
	}

	target := imbuf.ImageFit{
		Fit: fit, BoxW: max(1, int(box[2]+0.5)), BoxH: max(1, int(box[3]+0.5)),
		PosX: 0.5, PosY: 0.5, Frame: max(0, frame),
	}
	bounds := rd.imageBounds(box)

	if bounds.Empty() {
		return
	}

	request := target
	if rd.ViewScale > 0 {
		request = r.zoomRaster(ctx, target)
	}

	ib, imgSource, cropped := r.drawFrame(ctx, bounds, request, frame == 0)
	if ib == nil {
		return
	}

	w, h := ib.X, ib.Y
	if cropped {
		w, h = ib.SrcX, ib.SrcY
		if w <= 0 || h <= 0 {
			return
		}
	}

	dst, src := imbuf.ImageFitApply(target, w, h)
	if cropped {
		src = cropImageSource(src, ib)
	}

	dst[0] += box[0]
	dst[1] += box[1]

	if dst[2] <= 0 || dst[3] <= 0 {
		return
	}

	imageNoteWaiter(ctx, imgSource, rd.imageBounds(dst))

	fi := 0
	if ib.Frames > 1 && frame > 0 {
		fi = min(frame-1, ib.Frames-1)
	}

	pm := ib.Pixmap(fi)
	if pm == nil {
		return
	}

	rd.R.DrawImage(dst[0], dst[1], dst[2], dst[3], pm, &src, alpha, 0)
}

// nodeImageDraw centers the image at its intrinsic size.
func (rd *Renderer) nodeImageDraw(n *Base, r image.Rectangle, alpha float32) {
	d := nodeImageData(n)
	if d == nil {
		return
	}

	w, h, ok := d.ImageSize()
	if !ok {
		return
	}

	box := [4]float32{
		float32(r.Min.X + (r.Dx()-w)/2), float32(r.Min.Y + (r.Dy()-h)/2),
		float32(w), float32(h),
	}
	ctx := rd.Ctx

	if ctx == nil {
		ctx = n.Ctx()
	}

	rd.imageRefDraw(ctx, d.ref, FitFill, d.ImageFrame, box, alpha)
}

func (rd *Renderer) closeShaders() {
	if rd.shaders != nil {
		rd.shaders.cache.Close()

		rd.shaders = nil
	}
}

func (rd *Renderer) maskedWidth(s string, n int, mask string) float32 {
	if mask == "" {
		return rd.TextWidth(s[:n], false)
	}

	return rd.TextWidth(MaskText(s, n, mask), false)
}

func (rd *Renderer) textFlags(bold bool) int {
	if bold {
		return gpu.FontBold | int(rd.TextMode())
	}

	return int(rd.TextMode())
}

// tipWrapLen breaks at the last space that fits or at a UTF-8 boundary within a word.
func (rd *Renderer) tipWrapLen(s string, maxw float32) int {
	if rd.TextWidth(s, false) <= maxw {
		return len(s)
	}

	brk := -1

	for i := 1; i < len(s); i++ {
		if s[i] == ' ' {
			if rd.TextWidth(s[:i], false) > maxw {
				break
			}

			brk = i
		}
	}

	if brk > 0 {
		return brk
	}

	i := 1
	for i < len(s) && s[i]&0xC0 == 0x80 {
		i++
	}

	for j := i; j < len(s); {
		k := j + 1
		for k < len(s) && s[k]&0xC0 == 0x80 {
			k++
		}

		if rd.TextWidth(s[:k], false) > maxw {
			break
		}

		i = k
		j = k
	}

	return i
}

// tooltipText measures wrapped text and draws it when r is provided.
func (rd *Renderer) tooltipText(ctx *Context, r *image.Rectangle) (width, height float32) {
	s := ""
	if ctx.tip.node != nil {
		s = ctx.tip.node.Desc
	}

	h := rd.LineHeight()
	padX, padY := h*tipPaddingX, h*tipPaddingY
	wrap := max(h, min(tipMaxWidth*ctx.Scale(), float32(ctx.WinW)-padX))

	var value [4]uint8

	for i := range 3 {
		value[i] = uint8(0.8*float32(rd.Theme.Tooltip.Text[i]) +
			0.2*float32(rd.Theme.Tooltip.Inner[i]) + 0.5)
	}

	value[3] = 255

	for para := 0; ; para++ {
		p, rest, hasNL := strings.Cut(s, "\n")

		for {
			n := rd.tipWrapLen(p, wrap)

			width = max(width, rd.TextWidth(p[:n], false))

			if r != nil {
				y := float32(r.Min.Y) + 0.5*padY + height
				lr := Pixels(r.Min.X, int(y), r.Dx(), int(h))
				color := value

				if para == 0 {
					color = rd.Theme.Tooltip.Text
				}

				rd.TextOut(float32(r.Min.X)+0.5*padX, rd.TextBaseline(lr), p[:n], color, false)
			}

			height += h

			p = strings.TrimLeft(p[n:], " ")
			if len(p) == 0 {
				break
			}
		}

		if !hasNL {
			break
		}

		if para == 0 {
			height += h * tipSpacer
		}

		s = rest
	}

	return width, height
}

func (rd *Renderer) drawTooltip(ctx *Context) {
	if !ctx.tip.shown || ctx.tip.node == nil || ctx.tip.node.Desc == "" {
		return
	}

	r := ctx.tip.rect
	rd.WidgetTooltipBack(r)
	rd.tooltipText(ctx, &r)
}

func (rd *Renderer) tracks() *paintTracks {
	n := rd.painting
	if n == nil || rd.Ctx == nil {
		return nil
	}

	if !rd.Ctx.AnimationsEnabled() {
		n.visuals = nil

		return nil
	}

	if n.visuals == nil {
		n.visuals = &paintTracks{}
	}

	return n.visuals
}

func (rd *Renderer) traceDraw(n *Base) {
	if rd.Ctx == nil {
		return
	}

	if tr := rd.Ctx.Trace; tr != nil && tr.Draw != nil {
		tr.Draw(n, rd.Clip)
	}
}
