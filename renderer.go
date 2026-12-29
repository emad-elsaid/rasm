// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"errors"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
)

// Renderer holds one context's raster, clip stack and text settings for a frame.
type Renderer struct {
	R         *gpu.Raster
	Ctx       *Context     // the context drawing, for image waiters
	Theme     *theme.Theme // this context's theme
	painting  *Base
	placing   *Base
	full      bool
	epoch     *LayoutEpoch
	Bounds    Bounds
	offset    image.Point
	positions []placement

	icons icons.Cache

	Clip image.Rectangle

	Foreground color.NRGBA // Default ink inherited by descendants.
	Background color.NRGBA // Current surface color, without an implicit fill.

	TextScale     float32 // Inherited font scale.
	TextDirection int     // FontLTR or FontRTL for a wrapped paragraph, zero for automatic.
	ViewScale     float32 // local pixels per unit in a zoomable view; zero uses the context scale
	Shadow        int     // 0 for none, 1 for widgets, 3 for titles.

	text        *text.Resources
	measureText func(string, int, float32, string) (float32, bool)
	metricsID   *byte

	stack      []image.Rectangle
	clipPeak   int
	frameStack []*Renderer
	prepared   map[*TimedImage]bool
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

		view := cmp.Or(ctx.RD.ViewScale, n.current.selected.scale)
		font := cmp.Or(n.current.selected.font, ctx.RD.TextScale)

		if view != ctx.RD.ViewScale || font != ctx.RD.TextScale {
			// Pointer and keyboard handlers need the same metrics as the last layout.
			local := *ctx.RD

			local.text = ctx.RD.TextResources()
			local.stack = slices.Clone(ctx.RD.stack)
			local.frameStack = nil
			local.ViewScale, local.TextScale = view, font

			return &local
		}

		return ctx.RD
	}

	return NewRenderer()
}

// DrawTextAt draws the shadow and text at whole-pixel coordinates without fitting to a box.
func DrawTextAt(rd *Renderer, x, baseline float32, s string, ink color.NRGBA, bold bool) {
	family, flags := rd.FontFamily(), rd.textFlags(bold)
	px := scalar.FloorF(x + 0.5)
	py := scalar.FloorF(baseline + 0.5)
	c := colors.RGBA(ink)
	// Both shadow styles use filtering.
	if rd.TextShadow() && (rd.Shadow == 1 || rd.Shadow == 3) {
		rd.R.SetFont(family, flags|gpu.FontShadow)

		sc := [4]float32{0, 0, 0, 0.5 * c[3]}
		rd.R.DrawText(px, py+1, s, rd.FontSize(), sc)
	}

	rd.R.SetFont(family, flags)
	rd.R.DrawText(px, py, s, rd.FontSize(), c)
}

func rendererWithTheme(t *theme.Theme) *Renderer {
	return &Renderer{TextScale: 1, Shadow: 1, Theme: t, Foreground: t.Text, Background: t.RegionBg}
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
	palette := rd.ThemeSnapshot()

	rd.Foreground, rd.Background = palette.Text, palette.RegionBg
	rd.prepared = nil
	rd.clipPeak = 0
	rd.R = r

	if r != nil {
		if rd.Ctx != nil && r.SinkAttached() {
			r.SetGeometryCache(Cache[gpu.GeometryCache](rd.Ctx))
		}

		r.SetTextResources(rd.TextResources())
		r.SetFont(rd.FontFamily(), rd.textFlags(false))
	}

	rd.measureText = r.MeasureTextFunc()
	if id := r.TextMetricsID(); id != rd.metricsID {
		rd.metricsID = id
		rd.epoch = nil
	}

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

	prepared := rd.prepared

	rd.prepared = nil

	for v, redraw := range prepared {
		if redraw {
			v.Invalidate()
		}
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
func (rd *Renderer) Fill(x, y, w, h float32, c color.NRGBA) {
	rd.R.FillRect(x, y, w, h, colors.RGBA(c))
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
func (rd *Renderer) TextMode() text.Mode {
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

// TextResources returns the renderer's override or the application font registry.
func (rd *Renderer) TextResources() *text.Resources {
	if rd.text == nil && rd.Ctx != nil {
		c := rd.Ctx.cacheOwner()
		if c.fonts == nil {
			c.fonts = text.NewResources()
		}

		return c.fonts
	}

	if rd.text == nil {
		rd.text = text.NewResources()
	}

	return rd.text
}

// SetTextResources overrides the font registry; nil restores the default.
func (rd *Renderer) SetTextResources(resources *text.Resources) {
	rd.text = resources
	if rd.R != nil {
		rd.R.SetTextResources(rd.TextResources())
	}
}

// UsesBackendMetrics reports whether the backend overrides local glyph advances.
func (rd *Renderer) UsesBackendMetrics() bool {
	return rd.measureText != nil
}

// TextMetricsID identifies the backend metrics retained between frames, or nil for local fonts.
func (rd *Renderer) TextMetricsID() *byte {
	return rd.metricsID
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

// TextLayout resolves a line using the same font and size as TextOut.
func (rd *Renderer) TextLayout(s string, bold bool) *text.Run {
	return rd.TextResources().Layout(rd.FontFamily(), rd.textFlags(bold), rd.FontSize(), s)
}

// TextWidth returns the width in pixels, using an estimate if measurement fails.
func (rd *Renderer) TextWidth(s string, bold bool) float32 {
	w, ok := rd.MeasureText(rd.FontFamily(), rd.textFlags(bold), rd.FontSize(), s)
	if !ok {
		return float32(len(s)) * rd.FontSize() * 0.55
	}

	return w
}

// Shape builds a themed rounded rectangle for drawing or further styling.
func (rd *Renderer) Shape(rect image.Rectangle, corners int, rad float32, w *theme.WCol) gpu.WidgetBase {
	px := rd.Px()
	p := gpu.WidgetBase{Pixelsize: px}
	radi := rad - px
	hnum := 2

	if corners&(CnrTL|CnrTR) == (CnrTL|CnrTR) || corners&(CnrBR|CnrBL) == (CnrBR|CnrBL) {
		hnum = 1
	}

	vnum := 2
	if corners&(CnrTL|CnrBL) == (CnrTL|CnrBL) || corners&(CnrTR|CnrBR) == (CnrTR|CnrBR) {
		vnum = 1
	}

	minsize := min(rect.Dx()*hnum, rect.Dy()*vnum)
	if 2*rad > float32(minsize) {
		rad = 0.5 * float32(minsize)
	}

	if 2*(radi+1) > float32(minsize) {
		radi = 0.5*float32(minsize) - px
	}

	p.Rect = [4]float32{float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy())}
	p.Rad = rad
	p.Radi = max(0, radi)
	p.Corners = corners

	if w.Shaded == 0 {
		p.Inner1 = colors.RGBA(w.Inner)
		p.Inner2 = p.Inner1
	} else {
		top, down := shadeColors4(w.Inner, w.Shadetop, w.Shadedown)

		p.Inner1, p.Inner2 = colors.RGBA(top), colors.RGBA(down)
	}

	if w.BorderExtra > -1 {
		p.Outline = colors.RGBA(w.Outline)
	}

	if w.Outline.A != 0 && w.NoEmboss == 0 {
		p.Emboss = colors.RGBA(rd.Theme.Emboss)
	}

	p.Corners &^= int(w.SquareCorners)
	if w.BorderExtra != 0 {
		width := scalar.Clamp(1+w.BorderExtra, 0, 16)
		if width > 0 {
			p.Pixelsize = rd.Px() * width
		} else {
			p.Pixelsize = 0.01
		}

		p.Radi = max(0, p.Rad-p.Pixelsize)
	}

	return p
}

// Box draws a rounded rectangle using the palette's corner radius.
func (rd *Renderer) Box(rect image.Rectangle, corners int, w *theme.WCol) {
	shape := rd.Shape(rect, corners, rd.WidgetRadius(w), w)
	rd.R.WidgetBase(&shape)
}

// Chevron draws a mirrored arrowhead, reversing direction for a negative size.
func (rd *Renderer) Chevron(cx, cy, size float32, vertical bool, ink color.NRGBA) {
	uv := [5][2]float32{{0.05, 0.63}, {0.63, 0.63}, {0.79, 0.79}, {0.79, 0.8}, {0.05, 0.8}}

	for _, sign := range [2]float32{-1, 1} {
		var pts [5][2]float32

		for i, p := range uv {
			x := -0.6 + (0.6/0.85)*(p[0]+p[1])
			y := sign * (0.6 / 0.85) * (p[1] - p[0])

			if vertical {
				x, y = y-0.05, x
			}

			pts[i] = [2]float32{cx + x*size, cy + y*size}
		}

		rd.R.Polygon(pts[:], colors.RGBA(ink))
	}
}

// OutlineRect draws the theme's regular outline around the node.
func (rd *Renderer) OutlineRect() {
	b := rd.Bounds
	wb := gpu.WidgetBase{
		Rect:      [4]float32{float32(b.X), float32(b.Y), float32(b.W), float32(b.H)},
		Corners:   CnrAll,
		Outline:   colors.RGBA(rd.Theme.Regular.Outline),
		Pixelsize: 1,
	}
	rd.R.WidgetBase(&wb)
}

// FitLen returns the longest prefix that fits without splitting a grapheme.
func (rd *Renderer) FitLen(s string, width float32, bold bool) int {
	if rd.measureText == nil {
		if run := rd.TextLayout(s, bold); run != nil {
			return run.Fit(width)
		}
	}

	end, _ := fitMeasured(rd, s, width, bold)

	return end
}

func fitMeasured(rd *Renderer, s string, width float32, bold bool) (end, brk int) {
	for end < len(s) {
		if s[end] == ' ' {
			brk = end
		}

		next, ok := text.StrCursorStepNextUTF8(s, end)
		if !ok || rd.TextWidth(s[:next], bold) > width {
			break
		}

		end = next
	}

	return end, brk
}

// WrapLen prefers line breaks and keeps whole graphemes together.
func (rd *Renderer) WrapLen(s string, maxw float32, bold bool) int {
	if rd.TextWidth(s, bold) <= maxw {
		return len(s)
	}

	if rd.measureText == nil {
		for end := range rd.TextLayout(s, bold).Wrap(maxw) {
			return end
		}

		return len(s)
	}

	end, brk := fitMeasured(rd, s, maxw, bold)
	if brk > 0 {
		return brk
	}

	if end == 0 {
		end, _ = text.StrCursorStepNextUTF8(s, 0)
	}

	return end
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

// Icon draws an icon centered at (cx, cy).
func (rd *Renderer) Icon(icon icons.Icon, cx, cy float32, ink *color.NRGBA, alpha, size float32) {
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
	case ink != nil:
		c = colors.RGBA(*ink)
	case tint != nil:
		c = *tint
		border = rd.Theme.IconBorder
	default:
		c = colors.RGBA(rd.Foreground)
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
func (rd *Renderer) DisclosureArrow(key any, open bool, cx, cy float32, tintColor color.NRGBA, alpha, size float32) {
	f := rd.Tween(key, float32(scalar.Btoi(open)), rd.Theme.Motion.Expansion)
	if f == 0 || f == 1 {
		name := icons.RightArrow()
		if f == 1 {
			name = icons.DownArrowHlt()
		}

		rd.Icon(name, cx, cy, &tintColor, alpha, size)

		return
	}

	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size/8, float32(s)*size/8

	ink := colors.RGBAAlpha(tintColor, alpha)
	for _, side := range [...]float32{-2, 2} {
		rd.R.Line(cx-x-side*y, cy-y+side*x, cx+x, cy+y, size/16, ink)
	}
}

// TurningTriangle turns a right-facing arrow through a fraction of a quarter turn.
func (rd *Renderer) TurningTriangle(f, cx, cy float32, ink [4]float32, size float32) {
	if size <= 0 {
		size = float32(rd.IconSize())
	}

	s, c := math.Sincos(float64(f) * math.Pi / 2)
	x, y := float32(c)*size*.25, float32(s)*size*.25
	rd.R.Polygon([][2]float32{
		{cx - x*.65 + y, cy - y*.65 - x},
		{cx - x*.65 - y, cy - y*.65 + x},
		{cx + x, cy + y},
	}, ink)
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

// DrawNodeImage centers the widget's image at its intrinsic size in r.
func (rd *Renderer) DrawNodeImage(d *ImageData, r image.Rectangle, alpha float32) {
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
		ctx = d.owner.Ctx()
	}

	rd.imageRefDraw(ctx, d.ref, FitFill, d.ImageFrame, box, alpha)
}

// DrawNodeImageFit draws a specific image frame with explicit fitting and destination bounds.
func (rd *Renderer) DrawNodeImageFit(d *ImageData, fit, frame int, box [4]float32, alpha float32) {
	if d.HasImage() {
		rd.imageRefDraw(d.owner.Ctx(), d.ref, fit, frame, box, alpha)
	}
}

// ScrollerDraw paints the track and thumb using the current theme and fade level.
func (rd *Renderer) ScrollerDraw(track, thumb image.Rectangle, alpha int, pressed bool) {
	alphaFac := (float32(alpha)/255.0)*(1.0-0.4) + 0.4
	wc := rd.Theme.Scroll

	if wc.Inner.A == 0 {
		wc.Inner.A = uint8(0.25 * float32(alpha))
	} else {
		wc.Inner.A = uint8(float32(wc.Inner.A) * alphaFac)
	}

	wc.Item.A = uint8(float32(wc.Item.A) * alphaFac)
	wc.Outline.A = 0 // also disables the emboss
	rd.DrawTrack(track, thumb, wc, pressed)
}

// DrawTrack draws a scrollbar track and thumb, inferring orientation from rect.
func (rd *Renderer) DrawTrack(rect, slider image.Rectangle, style theme.WCol, pressed bool) {
	w := &style
	horizontal := rect.Dx() > rect.Dy()
	rad := w.Roundness * float32(rect.Dy())

	if !horizontal {
		rad = w.Roundness * float32(rect.Dx())
	}

	if horizontal {
		swapShade(w)
	}

	track := rd.Shape(rect, CnrAll, rad, w)

	track.ShadeHorizontal = !horizontal
	rd.R.WidgetBase(&track)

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
		w.Inner = colors.Shade(w.Inner, 5)
	}

	w.NoEmboss = 1

	thumb := rd.Shape(slider, CnrAll, rad, w)

	thumb.ShadeHorizontal = !horizontal
	rd.R.WidgetBase(&thumb)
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
func (rd *Renderer) WidgetRadius(w *theme.WCol) float32 {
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
func (rd *Renderer) ThemeSnapshot() *theme.Theme {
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

// Tween samples a visual at draw time, using a stable comparable key local to this widget.
func (rd *Renderer) Tween(key any, target float32, timing theme.Transition) float32 {
	return rd.TweenFrom(key, target, target, timing)
}

// TweenFrom uses initial only on the first draw of a widget-local visual.
func (rd *Renderer) TweenFrom(key any, initial, target float32, timing theme.Transition) float32 {
	v := rd.tracks()
	if v == nil {
		return target
	}

	if math.IsNaN(float64(target)) || math.IsInf(float64(target), 0) {
		delete(v.values, key)

		return target
	}

	if math.IsNaN(float64(initial)) || math.IsInf(float64(initial), 0) {
		initial = target
	}

	t := paintChannel(&v.values, key, initial)

	return t.sample(rd, target, timing, lerpPaint)
}

// WidgetState animates the widget's primary colors during drawing; use the package-level [WidgetState] for immediate colors.
func (rd *Renderer) WidgetState(palette *theme.WCol, state int) theme.WCol {
	w := WidgetState(palette, state)
	if state&STNoEmboss != 0 {
		w.Text = rd.Theme.Text
		if state&STDisabled != 0 {
			w.Text.A /= 2
		} else if state&(STHover|STSelect) != 0 {
			w.Text = rd.Theme.TextHi
		}
	}

	return rd.ItemState(nil, w, state)
}

// ItemState animates each row or part independently using a stable, comparable key and its target colors.
func (rd *Renderer) ItemState(key any, target theme.WCol, state int) theme.WCol {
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

// LayoutEpoch identifies the current measurement pass for width-dependent caches.
func (rd *Renderer) LayoutEpoch() *LayoutEpoch {
	if rd.Ctx != nil {
		return rd.Ctx.measureEpoch
	}

	if rd.epoch == nil {
		rd.epoch = new(LayoutEpoch)
	}

	return rd.epoch
}

// Place includes a child result at a relative offset and returns its constrained size.
func (rd *Renderer) Place(child LayoutResult, x, y float32) (w, h float32) {
	if child.node == nil {
		return 0, 0
	}

	rd.positions = append(rd.positions, placement{result: child, x: x, y: y})

	return child.Size()
}

// Omit clears a child's previous placement when the parent layout is selected.
func (rd *Renderer) Omit(child Widget) {
	rd.positions = append(rd.positions, placement{result: LayoutResult{node: child.BaseWidget()}, omitted: true})
}

// Translate moves the current drawing origin and descendants without moving hit targets.
func (rd *Renderer) Translate(dx, dy int) {
	rd.offset = rd.offset.Add(image.Pt(dx, dy))
	rd.Bounds = rd.Bounds.translated(dx, dy)
}

// Offset converts window coordinates to paint coordinates for a translated subtree.
func (rd *Renderer) Offset() image.Point {
	return rd.offset
}

func (rd *Renderer) evaluate(n *Base, c Constraints, font float32, previous []placement) LayoutResult {
	if geom := n.Geom; geom != nil {
		if geom.Reqw > 0 {
			c.MaxWidth, _ = c.Clamp(geom.Reqw, 0)
		}

		if c.MinWidth == c.MaxWidth && geom.Reqh > 0 {
			_, h := c.Clamp(0, geom.Reqh)

			c.MinHeight, c.MaxHeight = h, h
		}
	}

	start := len(rd.positions)
	oldFont := rd.TextScale

	rd.TextScale = font

	defer func() {
		rd.TextScale = oldFont
		clear(rd.positions[start:])

		rd.positions = rd.positions[:start]
	}()

	var w, h float32

	if l, ok := n.widget.(Layouter); ok {
		w, h = l.Layout(rd, c)
	} else {
		h = rd.LayoutUnit()
		w = 4 * h
	}

	if rd.Ctx != nil && rd.Ctx.closed {
		return LayoutResult{}
	}

	if geom := n.Geom; geom != nil {
		if geom.Reqw > 0 {
			w = geom.Reqw
		}

		if geom.Reqh > 0 {
			h = geom.Reqh
		}
	}

	result := LayoutResult{node: n, font: font, scale: rd.ViewScale, children: previous}

	result.PreferredWidth, result.preferredHeight = w, h
	result.W, result.H = c.Clamp(w, h)

	if children := rd.positions[start:]; !samePlacements(previous, children) {
		result.children = slices.Clone(children)
	}

	return result
}

func (rd *Renderer) pushFrame(frame *Renderer) {
	frame.takeIdleStorage(rd)

	rd.frameStack = append(rd.frameStack, frame)
}

func (rd *Renderer) popFrame(frame *Renderer) {
	n := len(rd.frameStack)
	if n == 0 || rd.frameStack[n-1] != frame {
		panic("rasm: render frame stack corrupted")
	}

	rd.frameStack[n-1] = nil
	rd.frameStack = rd.frameStack[:n-1]
	rd.takeIdleStorage(frame)
}

// Move unused storage, never sharing clip history between active frames.
func (rd *Renderer) takeIdleStorage(from *Renderer) {
	if len(rd.stack) == 0 && len(from.stack) == 0 && cap(from.stack) > cap(rd.stack) {
		rd.stack, from.stack = from.stack, nil
	}

	if len(rd.positions) == 0 && len(from.positions) == 0 && cap(from.positions) > cap(rd.positions) {
		rd.positions, from.positions = from.positions, nil
	}
}

func (rd *Renderer) currentFrame() *Renderer {
	if rd != nil && len(rd.frameStack) > 0 {
		return rd.frameStack[len(rd.frameStack)-1]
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

func (rd *Renderer) svgIconDraw(icon icons.Icon, cx, cy float32, c [4]float32, s float32, border uint8) {
	size := max(int(s+0.5), 1)
	cache := &rd.icons

	if rd.Ctx != nil {
		cache = Cache[icons.Cache](rd.Ctx)
	}

	ib := cache.Bitmap(icon, size, c, border)

	if ib == nil {
		return
	}

	x := scalar.FloorF(cx - float32(ib.W)*0.5 + 0.5)
	y := scalar.FloorF(cy - float32(ib.H)*0.5 + 0.5)
	rd.R.DrawImage(x, y, float32(ib.W), float32(ib.H), ib, nil, c[3], 0)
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

	if ctx != nil && r.kind == imageRefSource && frame == 0 && ctx.imagePass.cache != ctx.ImageCache() {
		defer ctx.imagePass.begin(ctx.ImageCache()).endPass()
	}

	rd.prepareTimed(ctx, r.timed, bounds)

	ib, sub, cropped := r.drawFrame(ctx, target, frame == 0, rd.ViewScale > 0)
	if ib == nil {
		sub.register(ctx, bounds, gpu.PixmapKey{})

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

	sub.register(ctx, rd.imageBounds(dst), ib.Key)

	pm := ib.Pixmap(max(0, min(target.Frame, ib.Frames)-1))
	if pm == nil {
		return
	}

	rd.R.DrawImage(dst[0], dst[1], dst[2], dst[3], pm, &src, alpha, 0)
}

func (rd *Renderer) prepareTimed(ctx *Context, v *TimedImage, bounds image.Rectangle) {
	if v == nil {
		return
	}

	imageNoteTimed(ctx, v, bounds)

	if _, ok := rd.prepared[v]; ok || v.Prepare == nil {
		return
	}

	if rd.prepared == nil {
		rd.prepared = make(map[*TimedImage]bool)
	}

	rd.prepared[v] = false
	if v.Prepare() {
		rd.prepared[v] = true
	}
}

func (rd *Renderer) closeShaders() {
	if rd.shaders != nil {
		rd.shaders.cache.Close()

		rd.shaders = nil
	}
}

func (rd *Renderer) textFlags(bold bool) int {
	flags := int(rd.TextMode()) | rd.TextDirection&(gpu.FontLTR|gpu.FontRTL)
	if bold {
		return gpu.FontBold | flags
	}

	return flags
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
