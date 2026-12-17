// The gpu package: is BUI's software raster: a complete frame renderer with
// damage tracking, the role Blender's GPU module plays.
// Faithful port of upstream gpu/intern/gpu_raster.c (core primitives).
// Pixel layout: uint32 0x00RRGGBB, top-down rows, stride == width.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"image"
	"math"
	"slices"
)

// Damage tile granularity, as upstream gpu_raster.c.
const (
	tileW = 64
	tileH = 32
)

// Rounded-box corner masks, Blender's UI_CNR_*.
const (
	CornerTopLeft     = 1 << 0
	CornerTopRight    = 1 << 1
	CornerBottomRight = 1 << 2
	CornerBottomLeft  = 1 << 3
	CornerAll         = 15
)

// Raster is one frame of 0x00RRGGBB pixels plus the damage machinery.
type Raster struct {
	w, h       int
	pix        []uint32 // current frame
	prev       []uint32 // last presented frame, for damage
	pixCap     int
	fullDamage bool

	cx0, cy0, cx1, cy1 int // clip, exclusive max, always inside the buffer

	damage  [][4]int
	polyCov []float32
	polyXs  []float32

	// 0xFF000000 keeps alpha (premultiplied 0xAARRGGBB), else the alpha byte stays 0.
	alpha uint32

	// the font DrawText draws with (BUI_raster_set_font)
	fontFamily string
	fontFlags  int

	// stream mode: when non-nil, drawing operations emit geometry to the
	// sink instead of pixels, the GPU backend seam (gpu/stream.go).
	sink          Sink
	sinkClip      [4]int
	sinkClipValid bool
}

// paint is a color packed for the frame's alpha mode.
type paint struct {
	rgb uint32 // 0x00RRGGBB, or 0xFFRRGGBB in a raster that keeps alpha
	a   int    // 0..256
}

func clampi(v, lo, hi int) int {
	return min(max(v, lo), hi)
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}

	return v
}

// fminf returns the smaller of a and b; when one is NaN, the other (C libm fminf).
func fminf(a, b float32) float32 {
	if a < b {
		return a
	}
	if b < a {
		return b
	}
	if a == a { // a is not NaN
		return a
	}

	return b
}

// fmaxf returns the larger of a and b; when one is NaN, the other (C libm fmaxf).
func fmaxf(a, b float32) float32 {
	if a > b {
		return a
	}
	if b > a {
		return b
	}
	if a == a { // a is not NaN
		return a
	}

	return b
}

func absf(a float32) float32 {
	return float32(math.Abs(float64(a)))
}

func sqrtf(a float32) float32 {
	return float32(math.Sqrt(float64(a)))
}

func floorf(a float32) float32 {
	return float32(math.Floor(float64(a)))
}

func ceilf(a float32) float32 {
	return float32(math.Ceil(float64(a)))
}

func expf(a float32) float32 {
	return float32(math.Exp(float64(a)))
}

func atan2f(y, x float32) float32 {
	return float32(math.Atan2(float64(y), float64(x)))
}

// paintFrom packs a float color for alpha mode: 0xFF000000 when kept.
func paintFrom(alpha uint32, c [4]float32) paint {
	r := int(clampf(c[0], 0, 1)*255 + 0.5)
	g := int(clampf(c[1], 0, 1)*255 + 0.5)
	b := int(clampf(c[2], 0, 1)*255 + 0.5)

	return paint{
		rgb: uint32(r)<<16 | uint32(g)<<8 | uint32(b) | alpha,
		a:   int(clampf(c[3], 0, 1)*256 + 0.5),
	}
}

func keepAlpha(keep bool) uint32 {
	if keep {
		return 0xFF000000
	}

	return 0
}

// blend blends s over d with factor f in 0..256, rounded to the nearest.
func blend(d, s, f uint32, keep bool) uint32 {
	nf := 256 - f
	rb := (((s&0xFF00FF)*f + (d&0xFF00FF)*nf + 0x800080) >> 8) & 0xFF00FF
	if !keep {
		return rb | ((((s&0x00FF00)*f + (d&0x00FF00)*nf + 0x008000) >> 8) & 0x00FF00)
	}

	return rb | ((((s>>8)&0xFF00FF)*f + ((d>>8)&0xFF00FF)*nf + 0x800080) & 0xFF00FF00)
}

// putCov writes with coverage cov (0..1) scaled by paint alpha.
func putCov(px *uint32, p paint, cov float32, keep bool) {
	if cov <= 0 {
		return
	}
	f := int(cov*float32(p.a) + 0.5)
	if f >= 256 {
		*px = p.rgb
	} else if f > 0 {
		*px = blend(*px, p.rgb, uint32(f), keep)
	}
}

// NewRaster creates a frame of width x height pixels.
func NewRaster(width, height int) *Raster {
	r := &Raster{}
	r.alloc(width, height)

	return r
}

// BeginFrame starts a frame, resizing (and fully damaging) when the size changes.
func (r *Raster) BeginFrame(width, height int) {
	if width > 0 && height > 0 && (width != r.w || height != r.h) {
		r.alloc(width, height)
	}
	r.resetClip()
	if r.sink != nil {
		r.sinkClipValid = false
		r.sink.BeginFrame(r.w, r.h)
	}
}

// Width returns the frame width in pixels.
func (r *Raster) Width() int {
	return r.w
}

// Height returns the frame height in pixels.
func (r *Raster) Height() int {
	return r.h
}

// Pixels returns the current frame: 0x00RRGGBB (0xAARRGGBB premultiplied
// when SetAlpha is on), top-down, stride Width.
func (r *Raster) Pixels() []uint32 {
	return r.pix[:r.w*r.h]
}

// Image returns the current frame as an NRGBA image: opaque in the
// default mode, unpremultiplied straight alpha when SetAlpha is on.
func (r *Raster) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, r.w, r.h))
	for y := range r.h {
		row := r.pix[y*r.w : y*r.w+r.w]
		dst := img.Pix[y*img.Stride : y*img.Stride+4*r.w]
		if r.alpha == 0 {
			for x, v := range row {
				dst[4*x+0] = byte(v >> 16)
				dst[4*x+1] = byte(v >> 8)
				dst[4*x+2] = byte(v)
				dst[4*x+3] = 255
			}
			continue
		}

		for x, v := range row {
			a := int(v >> 24)
			dst[4*x+3] = byte(a)
			if a == 0 {
				continue // fully transparent: RGB carries nothing
			}
			pr, pg, pb := int(v>>16)&0xFF, int(v>>8)&0xFF, int(v)&0xFF
			if a != 255 {
				pr = min((pr*255+a/2)/a, 255) // clamp: external pixels may exceed a
				pg = min((pg*255+a/2)/a, 255)
				pb = min((pb*255+a/2)/a, 255)
			}
			dst[4*x+0], dst[4*x+1], dst[4*x+2] = byte(pr), byte(pg), byte(pb)
		}
	}

	return img
}

// Invalidate forces the next EndFrame to report the full frame as damaged.
func (r *Raster) Invalidate() {
	r.fullDamage = true
}

// Damage returns the {x, y, w, h} rects that changed in the last EndFrame.
func (r *Raster) Damage() [][4]int {
	return r.damage
}

// SetAlpha makes the frame premultiplied 0xAARRGGBB, transparent where Clear
// cleared it; off (the default) keeps the frame opaque 0x00RRGGBB.
func (r *Raster) SetAlpha(on bool) {
	if on {
		r.alpha = 0xFF000000
	} else {
		r.alpha = 0
	}
	r.fullDamage = true
	if s, ok := r.sink.(alphaSink); ok {
		s.SetAlpha(on)
	}
	if r.sink != nil && r.fontFlags&int(TextLCD) != 0 {
		r.sink.Font(r.fontFamily, r.textFlags(r.fontFlags))
	}
}

// Alpha reports whether the frame keeps its alpha byte.
func (r *Raster) Alpha() bool {
	return r.alpha != 0
}

// Clear sets a rect to transparent (0), within the clip; stream mode
// forwards it through the sink's optional ClearRect extension.
func (r *Raster) Clear(x, y, w, h int) {
	if r.sink != nil {
		x0, y0, x1, y1, ok := r.clipBox(float32(x), float32(y), float32(x+w), float32(y+h))
		if ok {
			r.sink.ClearRect(x0, y0, x1-x0, y1-y0, [4]float32{})
		}

		return
	}
	x0, y0, x1, y1, ok := r.clipBox(float32(x), float32(y), float32(x+w), float32(y+h))
	if !ok {
		return
	}

	for py := y0; py < y1; py++ {
		clear(r.pix[py*r.w+x0 : py*r.w+x1])
	}
}

// SetClip clips subsequent drawing; w/h <= 0 removes the clip.
func (r *Raster) SetClip(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		r.resetClip()
	} else {
		r.cx0 = clampi(x, 0, r.w)
		r.cy0 = clampi(y, 0, r.h)
		r.cx1 = clampi(x+w, 0, r.w)
		r.cy1 = clampi(y+h, 0, r.h)
	}
	if r.sink != nil {
		r.sinkClipValid = false
		r.emitClip()
	}
}

// View shares pixels under a narrower clip; serialize drawing and run frames only on the parent.
func (r *Raster) View(x0, y0, x1, y1 int) Raster {
	dst := *r
	dst.cx0 = clampi(max(x0, r.cx0), 0, r.w)
	dst.cy0 = clampi(max(y0, r.cy0), 0, r.h)
	dst.cx1 = clampi(min(x1, r.cx1), dst.cx0, r.w)
	dst.cy1 = clampi(min(y1, r.cy1), dst.cy0, r.h)

	return dst
}

// EndFrame computes the damage list against the previous frame.
func (r *Raster) EndFrame() {
	if r.sink != nil {
		// the GPU path pushes the whole frame each time (gpu_raster.c)
		r.damage = r.damage[:0]
		r.damagePush(0, 0, r.w, r.h)
		r.fullDamage = false
		r.endSinkFrame()

		return
	}
	r.damage = r.damage[:0]
	total := r.w * r.h
	if r.fullDamage {
		r.damagePush(0, 0, r.w, r.h)
		copy(r.prev[:total], r.pix[:total])
		r.fullDamage = false
		r.endSinkFrame()

		return
	}

	r.damageTiles(0, 0, r.w, r.h)
	r.endSinkFrame()
}

// EndFrameRegion is EndFrame that only diffs tiles touching the region
// that was redrawn: the rest of the frame is known to be unchanged, so a
// partial redraw costs O(region), not O(window).
func (r *Raster) EndFrameRegion(rx, ry, rw, rh int) {
	if r.sink != nil {
		if r.fullDamage || rw <= 0 || rh <= 0 { // end_frame_region falls back to the full frame
			r.damage = r.damage[:0]
			r.damagePush(0, 0, r.w, r.h)
			r.fullDamage = false
			r.endSinkFrame()

			return
		}
		// the GPU path reports the region that was drawn
		r.damage = r.damage[:0]
		x0, y0, x1, y1 := clampi(rx, 0, r.w), clampi(ry, 0, r.h), clampi(rx+rw, 0, r.w), clampi(ry+rh, 0, r.h)
		if x1 > x0 && y1 > y0 {
			r.damagePush(x0, y0, x1-x0, y1-y0)
		}
		r.endSinkFrame()

		return
	}
	if r.fullDamage || rw <= 0 || rh <= 0 {
		r.EndFrame()

		return
	}
	r.damage = r.damage[:0]
	tx0 := clampi(rx, 0, r.w) / tileW * tileW
	ty0 := clampi(ry, 0, r.h) / tileH * tileH

	tx1, ty1 := clampi(rx+rw, 0, r.w), clampi(ry+rh, 0, r.h)
	r.damageTiles(tx0, ty0, tx1, ty1)
	r.endSinkFrame()
}

// FillRect fills an axis-aligned rect, anti-aliased on fractional edges.
func (r *Raster) FillRect(x, y, w, h float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamFillRect(x, y, w, h, rgba)

		return
	}
	r.fillRectKeep(x, y, w, h, rgba, r.alpha != 0)
}

func (p paint) span(row []uint32, a, b, factor int, keep bool) {
	if factor >= 256 {
		for i := a; i < b; i++ {
			row[i] = p.rgb
		}
	} else if factor > 0 {
		for i := a; i < b; i++ {
			row[i] = blend(row[i], p.rgb, uint32(factor), keep)
		}
	}
}

// FrameRect strokes an axis-aligned rect with non-overlapping sides, so
// translucent borders blend once.
func (r *Raster) FrameRect(x, y, w, h, t float32, rgba [4]float32) {
	if t <= 0 || w <= 0 || h <= 0 {
		return
	}
	if t*2 >= w || t*2 >= h {
		r.FillRect(x, y, w, h, rgba)

		return
	}
	r.FillRect(x, y, w, t, rgba)
	r.FillRect(x, y+h-t, w, t, rgba)
	r.FillRect(x, y+t, t, h-2*t, rgba)
	r.FillRect(x+w-t, y+t, t, h-2*t, rgba)
}

// RoundRect fills a rounded rect via signed-distance coverage; radius is
// clamped to the half extents, <= 0.25 degrades to FillRect.
func (r *Raster) RoundRect(x, y, w, h, radius float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamRoundRect(x, y, w, h, radius, rgba)

		return
	}
	r.roundRectKeep(x, y, w, h, radius, rgba, r.alpha != 0)
}

func roundEdges(row []uint32, x0, x1, sa, sb int, cx, bx, qy, rad float32, p paint, keep bool) {
	for px := x0; px < x1; px++ {
		if px == sa {
			px = sb - 1 // skip the solid span
			continue
		}
		qx := absf(float32(px)+0.5-cx) - bx
		var d float32
		if qx <= 0 && qy <= 0 {
			d = fmaxf(qx, qy) - rad
			if d <= -0.5 {
				row[px] = p.over(row[px], int(p.a), keep)
				continue
			}
		} else {
			mx, my := fmaxf(qx, 0), fmaxf(qy, 0)
			d = sqrtf(mx*mx+my*my) + fminf(fmaxf(qx, qy), 0) - rad
		}
		putCov(&row[px], p, clampf(0.5-d, 0, 1), keep)
	}
}

// Circle draws a filled disc, or a ring when lineWidth > 0.
func (r *Raster) Circle(cx, cy, radius, lineWidth float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamCircle(cx, cy, radius, lineWidth, rgba)

		return
	}
	r.circleKeep(cx, cy, radius, lineWidth, rgba, r.alpha != 0)
}

// Line draws an anti-aliased capsule between pixel centers; axis-aligned
// lines are pixel-exact spans (integer coords address the pixel
// right/below).
func (r *Raster) Line(x1, y1, x2, y2, width float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamLine(x1, y1, x2, y2, width, rgba)

		return
	}
	r.lineKeep(x1, y1, x2, y2, width, rgba, r.alpha != 0)
}

// sdWidgetBox is the signed distance of a rounded box with per-corner radii;
// straight edges need no sqrt, only true corner pixels do.
func sdWidgetBox(sx, sy, cx, cy, hw, hh, rad float32, corners int) float32 {
	px, py := sx-cx, sy-cy
	var bit int

	switch {
	case py < 0 && px < 0:
		bit = CornerTopLeft
	case py < 0:
		bit = CornerTopRight
	case px < 0:
		bit = CornerBottomLeft
	default:
		bit = CornerBottomRight
	}
	rr := float32(0)
	if corners&bit != 0 {
		rr = rad
	}
	qx, qy := absf(px)-(hw-rr), absf(py)-(hh-rr)
	if qx <= 0 || qy <= 0 {
		return fmaxf(qx, qy) - rr
	}

	return sqrtf(qx*qx+qy*qy) - rr
}

// Widget draws one legacy widget base in a single pass: inner fill shaded
// from innerTop to innerBottom, an outline inside the edge, and an emboss
// line below the box. Corners not in corners are square. Colors may be nil.
func (r *Raster) Widget(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32,
) {
	if r.sink != nil {
		r.streamWidget(x, y, w, h, radius, corners,
			innerTop, innerBottom, outline, outlineWidth, emboss)

		return
	}
	r.widgetKeep(x, y, w, h, radius, corners,
		innerTop, innerBottom, outline, outlineWidth, emboss, r.alpha != 0)
}

func widgetSpan(row []uint32, sy, x, y, w, h, safe float32, x0, x1 int, pInner paint, keep bool) (int, int) {
	rowInside := (sy-y) >= safe && (y+h-sy) >= safe
	sa, sb := x1, x1 // interior span of this row, filled directly
	if rowInside {
		sa = clampi(int(ceilf(x+safe-0.5)), x0, x1)
		sb = clampi(int(floorf(x+w-safe-0.5))+1, x0, x1)
		if sb <= sa {
			sa, sb = x1, x1
		} else {
			pInner.span(row, sa, sb, int(pInner.a), keep)
		}
	}

	return sa, sb
}

type roundedBox struct {
	cx, cy, hw, hh, radius float32
	corners                int
}

func (b roundedBox) distance(x, y float32) float32 {
	return sdWidgetBox(x, y, b.cx, b.cy, b.hw, b.hh, b.radius, b.corners)
}

type widgetPaint struct {
	inner, outline, emboss          paint
	hasInner, hasOutline, hasEmboss bool
}

func (b roundedBox) drawEdges(row []uint32, x0, x1, sa, sb int, sy, ow float32, inks widgetPaint, keep bool) {
	for px := x0; px < x1; px++ {
		if px == sa {
			px = sb - 1 // skip the interior span
			continue
		}
		sx := float32(px) + 0.5
		d := b.distance(sx, sy)
		cov := clampf(0.5-d, 0, 1)
		if inks.hasEmboss && sy > b.cy {
			// emboss: the same shape shifted 1px down, visible only outside
			de := b.distance(sx, sy-1)
			ecov := clampf(0.5-de, 0, 1) - cov
			if ecov > 0 {
				putCov(&row[px], inks.emboss, ecov, keep)
			}
		}
		if cov <= 0 {
			continue
		}
		if inks.hasInner {
			putCov(&row[px], inks.inner, cov, keep)
		}
		if ow > 0 {
			// outline band: inside the edge, ow pixels wide
			innerCov := clampf(0.5-(d+ow), 0, 1)
			band := cov - innerCov
			if band > 0 {
				putCov(&row[px], inks.outline, band, keep)
			}
		}
	}
}

// WidgetBase is Blender's widget-base shader (WidgetBaseParameters), in
// screen space (y down).
type WidgetBase struct {
	Rect            [4]float32 // x, y, w, h of the outer shape
	Rad, Radi       float32    // outer / inner corner radius
	Corners         int        // Corner* mask
	Inner1          [4]float32 // shade start: top (or left when ShadeHorizontal)
	Inner2          [4]float32 // shade end: bottom (or right)
	Outline         [4]float32
	Emboss          [4]float32
	ShadeHorizontal bool    // Blender's shade_dir == 0
	AlphaChecker    bool    // checkerboard under the inner color
	Pixelsize       float32 // U.pixelsize
}

// WidgetBase draws one Blender widget base: outer shape inset by pixelsize
// is the inner shape, the band between is the outline, the outer shape
// shifted down one pixel (bottom half only) is the emboss.
func (r *Raster) WidgetBase(p *WidgetBase) {
	if r.sink != nil {
		r.streamWidgetBase(p)

		return
	}
	r.widgetBaseKeep(p, r.alpha != 0)
}

func (p *WidgetBase) shade(t float32, keep bool) paint {
	return paintFrom(keepAlpha(keep), lerp4(p.Inner1, p.Inner2, t))
}

func (p paint) over(dst uint32, factor int, keep bool) uint32 {
	if factor <= 0 {
		return dst
	}
	if factor >= 256 {
		return p.rgb
	}

	return blend(dst, p.rgb, uint32(factor), keep)
}

func (inks widgetPaint) baseSpan(row []uint32, sy, cy, hh, hhi, px1 float32, keep bool) {
	pIn, pOut, pEmb := inks.inner, inks.outline, inks.emboss
	ay := absf(sy - cy)
	co := clampf(0.5-(ay-hh), 0, 1)
	ci := fminf(co, clampf(0.5-(ay-hhi), 0, 1))
	ec := float32(0)
	if inks.hasEmboss && sy > cy {
		ec = clampf(0.5-(absf(sy-px1-cy)-hh), 0, 1) - co
	}

	band := float32(0)
	if inks.hasOutline {
		band = co - ci
	}

	fillInner := inks.hasInner && ci > 0
	hasEdge := ec > 0 || band > 0
	if !hasEdge && fillInner && ci >= 1 && pIn.a >= 256 {
		for i := range row {
			row[i] = pIn.rgb // opaque interior: plain store
		}
	} else if hasEdge || fillInner {
		fe := int(ec*float32(pEmb.a) + 0.5)
		fi := 0
		if fillInner {
			fi = int(ci*float32(pIn.a) + 0.5)
		}
		fo := int(band*float32(pOut.a) + 0.5)

		for i := range row {
			d := pEmb.over(row[i], fe, keep)
			d = pIn.over(d, fi, keep)
			row[i] = pOut.over(d, fo, keep)
		}
	}
}

func (p *WidgetBase) paintInterior(dst *uint32, sx, sy, px1, ci float32, pIn paint, gradient, keep bool) {
	x, y, w := p.Rect[0], p.Rect[1], p.Rect[2]
	if p.AlphaChecker {
		// checkerColorAndSize: 100/255 and 160/255, 8 px cells
		cell := (int((sx-x)/8) + int((sy-y)/8)) & 1
		g := float32(100) / 255
		if cell != 0 {
			g = float32(160) / 255
		}
		putCov(dst, paintFrom(keepAlpha(keep), [4]float32{g, g, g, 1}), ci, keep)
	}

	pi := pIn
	if gradient && p.ShadeHorizontal {
		t := clampf((sx-(x+px1))/fmaxf(1, w-2*px1), 0, 1)
		pi = p.shade(t, keep)
	}
	putCov(dst, pi, ci, keep)
}

func (p *WidgetBase) baseEdges(
	row []uint32,
	x0, x1, spanA, spanB int,
	sy float32,
	outer, inner roundedBox,
	px1 float32,
	inks widgetPaint,
	gradient, keep bool,
) {
	for px := x0; px < x1; px++ {
		if px == spanA && spanA < spanB {
			px = spanB - 1
			continue
		}

		sx := float32(px) + 0.5
		d := outer.distance(sx, sy)
		co := clampf(0.5-d, 0, 1)
		if inks.hasEmboss && sy > outer.cy {
			de := outer.distance(sx, sy-px1)
			ec := clampf(0.5-de, 0, 1) - co
			if ec > 0 {
				putCov(&row[px], inks.emboss, ec, keep)
			}
		}
		if co <= 0 {
			continue
		}

		di := inner.distance(sx, sy)
		ci := fminf(co, clampf(0.5-di, 0, 1))
		if inks.hasInner && ci > 0 {
			p.paintInterior(&row[px], sx, sy, px1, ci, inks.inner, gradient, keep)
		}
		if inks.hasOutline && co-ci > 0 {
			putCov(&row[px], inks.outline, co-ci, keep)
		}
	}
}

// Ellipse draws an axis-aligned ellipse, filled or a ring when lineWidth
// > 0; it degrades to Circle when the radii are near equal.
func (r *Raster) Ellipse(cx, cy, rx, ry, lineWidth float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamEllipse(cx, cy, rx, ry, lineWidth, rgba)

		return
	}
	r.ellipseKeep(cx, cy, rx, ry, lineWidth, rgba, r.alpha != 0)
}

// erfApprox is erf to 5e-4 (Abramowitz & Stegun 7.1.27).
func erfApprox(x float32) float32 {
	s := float32(1)
	if x < 0 {
		s = -1
	}
	a := absf(x)
	t := 1 + (0.278393+(0.230389+0.078108*(a*a))*a)*a
	t *= t

	return s - s/(t*t)
}

// shadowGauss: a rounded box blurred by a gaussian of sigma, at (px, py)
// from its centre: exact along x (erf), four samples along y (Evan
// Wallace, "Fast Rounded Rectangle Shadows").
func shadowGauss(px, py, hw, hh, corner, sigma float32) float32 {
	low, high := py-hh, py+hh
	start, end := clampf(-3*sigma, low, high), clampf(3*sigma, low, high)
	dy, k := (end-start)*0.25, float32(0.70710678)/sigma
	norm := dy / (2.50662827 * sigma)

	y, v := start+dy*0.5, float32(0)
	for i := 0; i < 4; i, y = i+1, y+dy {
		delta := fminf(hh-corner-absf(py-y), 0)
		curved := hw - corner + sqrtf(fmaxf(0, corner*corner-delta*delta))
		along := 0.5 * (erfApprox((px+curved)*k) - erfApprox((px-curved)*k))
		v += along * expf(-(y*y)/(2*sigma*sigma)) * norm
	}

	return v
}

// Shadow draws a soft drop shadow around a rounded box, fading out over
// size pixels from alpha; light comes from above, so it sits lower.
func (r *Raster) Shadow(x, y, w, h, radius, size, alpha float32) {
	if r.sink != nil {
		r.streamShadow(x, y, w, h, radius, size, alpha)

		return
	}
	if size <= 0 || alpha <= 0 {
		return
	}
	shape := [4]float32{x, y + size*0.25, w, h}
	box := [4]float32{x, y, w, h}
	r.shadowKeep(shape, radius, box, radius, size, false, [4]float32{0, 0, 0, 1}, alpha, r.alpha != 0)
}

// BoxShadow draws a CSS box-shadow: the rounded shape blurred by a
// gaussian of sigma, drawn only outside the rounded box, which covers it.
func (r *Raster) BoxShadow(
	shape [4]float32,
	radius, sigma float32,
	rgba [4]float32,
	box [4]float32,
	boxRadius float32,
) {
	if r.sink != nil {
		r.streamBoxShadow(shape, radius, sigma, rgba, box, boxRadius)

		return
	}
	r.shadowKeep(shape, radius, box, boxRadius, fmaxf(sigma, 0), true, rgba, 1, r.alpha != 0)
}

// polySubsamples is the vertical supersampling of Polygon.
const polySubsamples = 4

// Polygon fills a polygon (even-odd rule), anti-aliased by subsampling.
func (r *Raster) Polygon(pts [][2]float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamPolygon(pts, rgba)

		return
	}
	r.polygonKeep(pts, rgba, r.alpha != 0)
}

func polygonSample(pts [][2]float32, xs, cov []float32, sy, subW float32, x0, x1 int) bool {
	n := len(pts)
	hit := false
	nx := 0

	for i, j := 0, n-1; i < n; i, j = i+1, i {
		ay, by := pts[j][1], pts[i][1]
		if (ay <= sy && by > sy) || (by <= sy && ay > sy) {
			t := (sy - ay) / (by - ay)
			xs[nx] = pts[j][0] + t*(pts[i][0]-pts[j][0])
			nx++
		}
	}
	if nx < 2 {
		return false
	}
	slices.Sort(xs[:nx])
	// even-odd spans with fractional horizontal coverage at the ends
	for k := 0; k+1 < nx; k += 2 {
		a, b := fmaxf(xs[k], float32(x0)), fminf(xs[k+1], float32(x1))
		if b <= a {
			continue
		}
		hit = true
		ia, ib := int(floorf(a)), int(floorf(b))
		if ia == ib {
			cov[ia-x0] += (b - a) * subW
			continue
		}

		cov[ia-x0] += (float32(ia) + 1 - a) * subW
		for x := ia + 1; x < ib; x++ {
			cov[x-x0] += subW
		}
		if ib < x1 {
			cov[ib-x0] += (b - float32(ib)) * subW
		}
	}

	return hit
}

// edgeFn is a triangle edge cross product; positive is the left side.
func edgeFn(ax, ay, bx, by, px, py float32) float32 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}

// isTopLeft reports a top or left edge, for the top-left fill rule.
func isTopLeft(ax, ay, bx, by float32) bool {
	// for counter-clockwise (in y-down space: positive area) winding
	return (ay == by && bx < ax) || (by > ay)
}

func outsideEdge(weight float32, topLeft bool) bool {
	return weight < 0 || (weight == 0 && !topLeft)
}

// Triangles fills count/3 triangles with per-vertex colors, by the
// top-left rule: no pixel is covered twice, shared edges belong to one.
func (r *Raster) Triangles(co [][2]float32, col [][4]float32) {
	if r.sink != nil {
		r.streamTriangles(co, col)

		return
	}
	r.trianglesKeep(co, col, r.alpha != 0)
}

// Points draws a filled disc per coordinate: size 1 means one pixel
// visible, radius is max(size/2, 0.5).
func (r *Raster) Points(co [][2]float32, col [][4]float32, size float32) {
	if r.sink != nil {
		r.streamPoints(co, col, size)

		return
	}
	if len(col) < len(co) {
		co = co[:len(col)]
	}

	rad := fmaxf(0.5, size*0.5)
	for i := range co {
		r.Circle(co[i][0], co[i][1], rad, 0, col[i])
	}
}

// hsvToRGBf is Blender's hsv to rgb, hue in turns.
func hsvToRGBf(h, s, v float32) [3]float32 {
	h -= floorf(h)
	h6 := h * 6
	r := clampf(absf(h6-3)-1, 0, 1)
	g := clampf(2-absf(h6-2), 0, 1)
	b := clampf(2-absf(h6-4), 0, 1)

	return [3]float32{((r-1)*s + 1) * v, ((g-1)*s + 1) * v, ((b-1)*s + 1) * v}
}

// HSVCircle draws Blender's color wheel (ui_hsvcircle_vals_from_pos):
// hue from the angle measured from up, red at the bottom; saturation
// grows outward; value is the brightness.
func (r *Raster) HSVCircle(cx, cy, radius, value float32) {
	if r.sink != nil {
		r.streamHSVCircle(cx, cy, radius, value)

		return
	}
	r.hsvCircleKeep(cx, cy, radius, value, r.alpha != 0)
}

// Gradient fills a rect with bilinear corner colors (tl, tr, br, bl).
func (r *Raster) Gradient(x, y, w, h float32, tl, tr, br, bl [4]float32) {
	if r.sink != nil {
		r.streamGradient(x, y, w, h, tl, tr, br, bl)

		return
	}
	r.gradientKeep(x, y, w, h, tl, tr, br, bl, r.alpha != 0)
}

// Sphere draws a lit normal ball (a color-field preview): light points at
// the light, y up, z toward the viewer; shading is diffuse plus a ^16
// specular.
func (r *Raster) Sphere(cx, cy, radius float32, light [3]float32, rgba [4]float32) {
	if r.sink != nil {
		r.streamSphere(cx, cy, radius, light, rgba)

		return
	}
	r.sphereKeep(cx, cy, radius, light, rgba, r.alpha != 0)
}

// clipBox clips an integer bbox [x0,x1) x [y0,y1); ok is false when empty.
func (r *Raster) clipBox(fx0, fy0, fx1, fy1 float32) (x0, y0, x1, y1 int, ok bool) {
	if !(fx1 > fx0) || !(fy1 > fy0) {
		return 0, 0, 0, 0, false
	}
	// Guard against NaN / huge values before converting to int.
	fx0 = clampf(fx0, -1e6, 1e6)
	fy0 = clampf(fy0, -1e6, 1e6)
	fx1 = clampf(fx1, -1e6, 1e6)
	fy1 = clampf(fy1, -1e6, 1e6)
	x0 = clampi(int(floorf(fx0)), r.cx0, r.cx1)
	y0 = clampi(int(floorf(fy0)), r.cy0, r.cy1)
	x1 = clampi(int(ceilf(fx1)), r.cx0, r.cx1)
	y1 = clampi(int(ceilf(fy1)), r.cy0, r.cy1)

	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

func (r *Raster) resetClip() {
	r.cx0, r.cy0, r.cx1, r.cy1 = 0, 0, r.w, r.h
}

func (r *Raster) alloc(w, h int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	r.w, r.h = w, h
	need := w * h
	r.fullDamage = true
	if r.pix != nil && r.prev != nil && need <= r.pixCap && r.pixCap <= 2*need {
		// a drag-resize reuses the buffers; only the pixels start clear
		clear(r.pix[:need])
		r.resetClip()

		return
	}
	r.pixCap = need + need/8 // slack: the next sizes of a drag fit
	r.pix = make([]uint32, r.pixCap)
	r.prev = make([]uint32, r.pixCap)
	r.resetClip()
}

// damagePush appends a damage rect, merging with the one above when it is
// the same column span directly on top (common for tall widgets).
func (r *Raster) damagePush(x, y, w, h int) {
	if n := len(r.damage); n > 0 {
		last := &r.damage[n-1]
		if last[0] == x && last[2] == w && last[1]+last[3] == y {
			last[3] += h

			return
		}
	}
	r.damage = append(r.damage, [4]int{x, y, w, h})
}

func (r *Raster) damageTiles(tx0, ty0, tx1, ty1 int) {
	for ty := ty0; ty < ty1; ty += tileH {
		th := tileH
		if ty+tileH > r.h {
			th = r.h - ty
		}
		runX := -1
		// one step past the last tile closes a run touching the right edge
		for tx := tx0; tx < tx1+tileW; tx += tileW {
			dirty := tx < tx1 && r.tileChanged(tx, ty, th)
			if dirty && runX < 0 {
				runX = tx
			} else if !dirty && runX >= 0 {
				end := min(tx, r.w)
				r.damagePush(runX, ty, end-runX, th)

				for y := ty; y < ty+th; y++ {
					o := y*r.w + runX
					copy(r.prev[o:o+end-runX], r.pix[o:o+end-runX])
				}
				runX = -1
			}
		}
	}
}

func (r *Raster) tileChanged(tx, ty, th int) bool {
	tw := min(tileW, r.w-tx)
	for y := ty; y < ty+th; y++ {
		o := y*r.w + tx
		if !slices.Equal(r.pix[o:o+tw], r.prev[o:o+tw]) {
			return true
		}
	}

	return false
}

func (r *Raster) fillRectKeep(x, y, w, h float32, rgba [4]float32, keep bool) {
	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}

	fx0, fx1, fy0, fy1 := x, x+w, y, y+h
	for py := y0; py < y1; py++ {
		cy := fminf(fy1, float32(py)+1) - fmaxf(fy0, float32(py))
		if cy <= 0 {
			continue
		}
		row := r.pix[py*r.w : py*r.w+r.w]
		// fully covered interior span
		ix0 := clampi(int(ceilf(fx0)), x0, x1)

		ix1 := clampi(int(floorf(fx1)), x0, x1)
		for px := x0; px < ix0 && px < x1; px++ {
			cx := fminf(fx1, float32(px)+1) - fmaxf(fx0, float32(px))
			putCov(&row[px], p, cx*cy, keep)
		}
		factor := 256
		if !(cy >= 1 && p.a >= 256) {
			factor = int(cy*float32(p.a) + 0.5)
		}
		p.span(row, ix0, ix1, factor, keep)
		// trailing partial column(s); when the rect sits inside one pixel
		// the leading loop already covered it (ix1 < ix0)
		from := max(ix1, ix0)
		for px := from; px < x1; px++ {
			cx := fminf(fx1, float32(px)+1) - fmaxf(fx0, float32(px))
			putCov(&row[px], p, cx*cy, keep)
		}
	}
}

func (r *Raster) roundRectKeep(x, y, w, h, radius float32, rgba [4]float32, keep bool) {
	if w <= 0 || h <= 0 {
		return
	}
	hw, hh := w*0.5, h*0.5
	rad := fminf(radius, fminf(hw, hh))
	if rad <= 0.25 {
		r.fillRectKeep(x, y, w, h, rgba, keep)

		return
	}
	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}
	cx, cy := x+hw, y+hh
	bx, by := hw-rad, hh-rad
	rin := rad - 0.5 // coverage is exactly 1 inside this radius

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		qy := absf(float32(py)+0.5-cy) - by
		// half-width (from cx) of this row's fully covered span; the SDF
		// only runs on the anti-aliased rim
		ih := float32(-1)
		if rin > 0 {
			if qy <= 0 {
				ih = bx + rin
			} else if qy < rin {
				ih = bx + sqrtf(rin*rin-qy*qy)
			}
		}
		sa, sb := x1, x0 // solid span [sa, sb)
		if ih >= 0 {
			sa = clampi(int(ceilf(cx-ih-0.5)), x0, x1)
			sb = clampi(int(floorf(cx+ih-0.5))+1, x0, x1)
			if sb > sa {
				p.span(row, sa, sb, int(p.a), keep)
			} else {
				sa, sb = x1, x0
			}
		}

		roundEdges(row, x0, x1, sa, sb, cx, bx, qy, rad, p, keep)
	}
}

func (r *Raster) circleKeep(cx, cy, radius, lineWidth float32, rgba [4]float32, keep bool) {
	if radius <= 0 {
		return
	}
	ext := radius + fmaxf(lineWidth, 0) + 1
	x0, y0, x1, y1, ok := r.clipBox(cx-ext, cy-ext, cx+ext, cy+ext)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}
	halfLW := lineWidth * 0.5

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		dy := float32(py) + 0.5 - cy

		for px := x0; px < x1; px++ {
			dx := float32(px) + 0.5 - cx
			dist := sqrtf(dx*dx + dy*dy)
			var cov float32
			if lineWidth > 0 {
				cov = clampf(halfLW-absf(dist-radius)+0.5, 0, 1)
			} else {
				cov = clampf(radius-dist+0.5, 0, 1)
			}
			putCov(&row[px], p, cov, keep)
		}
	}
}

func (r *Raster) lineKeep(x1, y1, x2, y2, width float32, rgba [4]float32, keep bool) {
	if width <= 0 {
		width = 1
	}
	if y1 == y2 {
		xa, xb := fminf(x1, x2), fmaxf(x1, x2)
		r.fillRectKeep(xa, y1-(width-1)*0.5, fmaxf(xb-xa, 1), width, rgba, keep)

		return
	}
	if x1 == x2 {
		ya, yb := fminf(y1, y2), fmaxf(y1, y2)
		r.fillRectKeep(x1-(width-1)*0.5, ya, width, fmaxf(yb-ya, 1), rgba, keep)

		return
	}
	// diagonal: anti-aliased capsule between pixel centers
	ax, ay, bx, by := x1+0.5, y1+0.5, x2+0.5, y2+0.5
	hw := width * 0.5
	ix0, iy0, ix1, iy1, ok := r.clipBox(
		fminf(ax, bx)-hw-1, fminf(ay, by)-hw-1,
		fmaxf(ax, bx)+hw+1, fmaxf(ay, by)+hw+1)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}
	vx, vy := bx-ax, by-ay
	len2 := vx*vx + vy*vy

	for py := iy0; py < iy1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		wy := float32(py) + 0.5 - ay

		for px := ix0; px < ix1; px++ {
			wx := float32(px) + 0.5 - ax
			t := clampf((wx*vx+wy*vy)/len2, 0, 1)
			ex, ey := wx-vx*t, wy-vy*t
			d := sqrtf(ex*ex+ey*ey) - hw
			putCov(&row[px], p, clampf(0.5-d, 0, 1), keep)
		}
	}
}

func (r *Raster) widgetKeep(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32, keep bool,
) {
	if w <= 0 || h <= 0 {
		return
	}
	hw, hh := w*0.5, h*0.5
	rad := clampf(radius, 0, fminf(hw, hh))
	cx, cy := x+hw, y+hh
	ow := float32(0)
	if outline != nil {
		ow = fmaxf(outlineWidth, 0)
	}
	hasEmboss := emboss != nil && emboss[3] > 0
	emb := float32(1)
	if hasEmboss {
		emb = 2
	}
	x0, y0, x1, y1, ok := r.clipBox(x-1, y-1, x+w+1, y+h+emb)
	if !ok {
		return
	}
	top := innerTop
	if top == nil {
		top = innerBottom
	}
	bot := innerBottom
	if bot == nil {
		bot = innerTop
	}
	gradient := top != nil && bot != nil && *top != *bot
	box := roundedBox{cx, cy, hw, hh, rad, corners}
	inks := widgetPaint{hasInner: top != nil, hasEmboss: hasEmboss, hasOutline: ow > 0}
	if top != nil {
		inks.inner = paintFrom(keepAlpha(keep), *top)
	}
	if outline != nil {
		inks.outline = paintFrom(keepAlpha(keep), *outline)
	}
	if hasEmboss {
		inks.emboss = paintFrom(keepAlpha(keep), *emboss)
	}
	// fully covered interior margin: no SDF needed farther than this
	safe := rad + ow + 1

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5
		if gradient {
			t := clampf((sy-y)/h, 0, 1)

			inks.inner = paintFrom(keepAlpha(keep), lerp4(*top, *bot, t))
		}
		sa, sb := widgetSpan(row, sy, x, y, w, h, safe, x0, x1, inks.inner, keep)
		box.drawEdges(row, x0, x1, sa, sb, sy, ow, inks, keep)
	}
}

func (r *Raster) widgetBaseKeep(p *WidgetBase, keep bool) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	if w <= 0 || h <= 0 {
		return
	}

	px1 := p.Pixelsize
	if !(px1 > 0) { // as C: NaN pixelsize falls back to 1
		px1 = 1
	}

	hw, hh, cx, cy := w*0.5, h*0.5, x+w*0.5, y+h*0.5
	rad := clampf(p.Rad, 0, fminf(hw, hh))
	hwi, hhi := hw-px1, hh-px1
	radi := clampf(p.Radi, 0, fmaxf(0, fminf(hwi, hhi)))

	hasInner := p.Inner1[3] > 0 || p.Inner2[3] > 0 || p.AlphaChecker
	hasOutline := p.Outline[3] > 0
	hasEmboss := p.Emboss[3] > 0
	if !hasInner && !hasOutline && !hasEmboss {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(x-1, y-1, x+w+1, y+h+px1+1)
	if !ok {
		return
	}

	gradient := p.Inner1 != p.Inner2
	perPixelInner := p.AlphaChecker || (gradient && p.ShadeHorizontal)
	outer := roundedBox{cx, cy, hw, hh, rad, p.Corners}
	inner := roundedBox{cx, cy, hwi, hhi, radi, p.Corners}
	inks := widgetPaint{
		inner:    paintFrom(keepAlpha(keep), p.Inner1),
		outline:  paintFrom(keepAlpha(keep), p.Outline),
		emboss:   paintFrom(keepAlpha(keep), p.Emboss),
		hasInner: hasInner, hasOutline: hasOutline, hasEmboss: hasEmboss,
	}

	// columns farther than this from the edges never see a corner
	cornerw := fmaxf(rad, radi) + px1 + 1
	ma := clampi(int(ceilf(x+cornerw-0.5)), x0, x1)

	mb := clampi(int(floorf(x+w-cornerw-0.5))+1, ma, x1)
	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5
		if gradient && !p.ShadeHorizontal {
			t := clampf((sy-(y+px1))/fmaxf(1, h-2*px1), 0, 1)
			inks.inner = p.shade(t, keep)
		}

		// middle columns: row-constant coverage
		spanA, spanB := ma, mb
		if perPixelInner {
			spanA, spanB = x1, x1 // rare: checker / horizontal shading
		}
		if spanA < spanB {
			inks.baseSpan(row[spanA:spanB], sy, cy, hh, hhi, px1, keep)
		}

		// corner columns (and everything on the exact path): full SDF
		p.baseEdges(row, x0, x1, spanA, spanB, sy, outer, inner, px1, inks, gradient, keep)
	}
}

func (r *Raster) ellipseKeep(cx, cy, rx, ry, lineWidth float32, rgba [4]float32, keep bool) {
	rx, ry = absf(rx), absf(ry)
	if rx <= 0 || ry <= 0 {
		return
	}
	if absf(rx-ry) < 1e-3 {
		r.circleKeep(cx, cy, rx, lineWidth, rgba, keep)

		return
	}
	ext := fmaxf(lineWidth, 0) + 1
	x0, y0, x1, y1, ok := r.clipBox(cx-rx-ext, cy-ry-ext, cx+rx+ext, cy+ry+ext)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}
	halfLW := lineWidth * 0.5

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		dy := (float32(py) + 0.5 - cy) / ry

		for px := x0; px < x1; px++ {
			dx := (float32(px) + 0.5 - cx) / rx
			// first-order distance: (|p/r| - 1) / |grad|, accurate near the edge
			k := sqrtf(dx*dx + dy*dy)
			gx, gy := dx/rx, dy/ry
			g := sqrtf(gx*gx + gy*gy)
			d := -fminf(rx, ry)
			if g > 0 {
				d = (k - 1) * k / g
			}
			var cov float32
			if lineWidth > 0 {
				cov = clampf(halfLW-absf(d)+0.5, 0, 1)
			} else {
				cov = clampf(0.5-d, 0, 1)
			}
			putCov(&row[px], p, cov, keep)
		}
	}
}

func (r *Raster) shadowKeep(
	shape [4]float32,
	rad float32,
	box [4]float32,
	brad, size float32,
	gauss bool,
	rgba [4]float32,
	gain float32,
	keep bool,
) {
	x, y, w, h := shape[0], shape[1], shape[2], shape[3]
	if w <= 0 || h <= 0 {
		return
	}
	if rgba[3] <= 0 || gain <= 0 || (!gauss && size <= 0) {
		return
	}
	reach := size + 1
	if gauss {
		reach = 3*size + 1
	}
	x0, y0, x1, y1, ok := r.clipBox(x-reach, y-reach, x+w+reach, y+h+reach)
	if !ok {
		return
	}
	hw, hh, cx, cy := w*0.5, h*0.5, x+w*0.5, y+h*0.5
	rad = clampf(rad, 0, fminf(hw, hh))
	bhw, bhh := fmaxf(box[2], 0)*0.5, fmaxf(box[3], 0)*0.5
	bcx, bcy := box[0]+bhw, box[1]+bhh
	brad = clampf(brad, 0, fminf(bhw, bhh))
	p := paintFrom(keepAlpha(keep), rgba)
	hard := gauss && size < 0.25

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5

		for px := x0; px < x1; px++ {
			sx := float32(px) + 0.5
			// only outside the box (it covers the inside)
			dbox := sdWidgetBox(sx, sy, bcx, bcy, bhw, bhh, brad, CornerAll)
			if dbox <= -0.5 {
				continue
			}
			var t float32

			switch {
			case hard:
				t = clampf(0.5-sdWidgetBox(sx, sy, cx, cy, hw, hh, rad, CornerAll), 0, 1)
			case gauss:
				t = shadowGauss(sx-cx, sy-cy, hw, hh, rad, size)
			default:
				d := sdWidgetBox(sx, sy, cx, cy, hw, hh, rad, CornerAll)
				if d >= size {
					continue
				}
				t = 1 - clampf(d/size, 0, 1)
				t = t * t * (3 - 2*t) // smoothstep falloff
			}
			putCov(&row[px], p, t*gain*clampf(0.5+dbox, 0, 1), keep)
		}
	}
}

func (r *Raster) polygonKeep(pts [][2]float32, rgba [4]float32, keep bool) {
	n := len(pts)
	if n < 3 {
		return
	}
	minx, maxx := pts[0][0], pts[0][0]

	miny, maxy := pts[0][1], pts[0][1]
	for i := 1; i < n; i++ {
		minx = fminf(minx, pts[i][0])
		maxx = fmaxf(maxx, pts[i][0])
		miny = fminf(miny, pts[i][1])
		maxy = fmaxf(maxy, pts[i][1])
	}
	x0, y0, x1, y1, ok := r.clipBox(minx, miny, maxx, maxy)
	if !ok {
		return
	}
	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}
	span := x1 - x0
	if cap(r.polyCov) < span+1 {
		r.polyCov = make([]float32, span+1)
	} else {
		r.polyCov = r.polyCov[:span+1]
	}
	if cap(r.polyXs) < n {
		r.polyXs = make([]float32, n)
	} else {
		r.polyXs = r.polyXs[:n]
	}
	cov, xs := r.polyCov, r.polyXs
	subW := float32(1) / polySubsamples

	for py := y0; py < y1; py++ {
		clear(cov)
		hit := false

		for s := range polySubsamples {
			sy := float32(py) + (float32(s)+0.5)*subW
			if polygonSample(pts, xs, cov, sy, subW, x0, x1) {
				hit = true
			}
		}
		if !hit {
			continue
		}

		row := r.pix[py*r.w : py*r.w+r.w]
		for x := range span {
			putCov(&row[x0+x], p, fminf(cov[x], 1), keep)
		}
	}
}

func (r *Raster) trianglesKeep(co [][2]float32, col [][4]float32, keep bool) {
	count := min(len(col), len(co))
	for i := 0; i+2 < count; i += 3 {
		v := [3][2]float32{co[i], co[i+1], co[i+2]}
		c := [3][4]float32{col[i], col[i+1], col[i+2]}
		r.colorTriangle(v, c, keep)
	}
}

func (r *Raster) colorTriangle(v [3][2]float32, c [3][4]float32, keep bool) {
	area := edgeFn(v[0][0], v[0][1], v[1][0], v[1][1], v[2][0], v[2][1])
	if area == 0 || area != area { // zero or NaN
		return
	}
	if area < 0 {
		v[1], v[2] = v[2], v[1]
		c[1], c[2] = c[2], c[1]
		area = -area
	}
	x0, y0, x1, y1, ok := r.clipBox(
		fminf(v[0][0], fminf(v[1][0], v[2][0])), fminf(v[0][1], fminf(v[1][1], v[2][1])),
		fmaxf(v[0][0], fmaxf(v[1][0], v[2][0])), fmaxf(v[0][1], fmaxf(v[1][1], v[2][1])))
	if !ok {
		return
	}
	flat := c[0] == c[1] && c[1] == c[2]
	flatP := paintFrom(keepAlpha(keep), c[0])
	tl0 := isTopLeft(v[1][0], v[1][1], v[2][0], v[2][1])
	tl1 := isTopLeft(v[2][0], v[2][1], v[0][0], v[0][1])
	tl2 := isTopLeft(v[0][0], v[0][1], v[1][0], v[1][1])
	invArea := 1 / area

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5

		for px := x0; px < x1; px++ {
			sx := float32(px) + 0.5
			w0 := edgeFn(v[1][0], v[1][1], v[2][0], v[2][1], sx, sy)
			w1 := edgeFn(v[2][0], v[2][1], v[0][0], v[0][1], sx, sy)
			w2 := edgeFn(v[0][0], v[0][1], v[1][0], v[1][1], sx, sy)
			if outsideEdge(w0, tl0) || outsideEdge(w1, tl1) || outsideEdge(w2, tl2) {
				continue
			}
			if flat {
				putCov(&row[px], flatP, 1, keep)
			} else {
				var rgba [4]float32

				b0, b1, b2 := w0*invArea, w1*invArea, w2*invArea
				for k := range 4 {
					rgba[k] = c[0][k]*b0 + c[1][k]*b1 + c[2][k]*b2
				}
				putCov(&row[px], paintFrom(keepAlpha(keep), rgba), 1, keep)
			}
		}
	}
}

func (r *Raster) hsvCircleKeep(cx, cy, radius, value float32, keep bool) {
	if radius <= 0 {
		return
	}
	x0, y0, x1, y1, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1)
	if !ok {
		return
	}
	inv2pi := float32(0.15915494309189535)

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		dy := float32(py) + 0.5 - cy

		for px := x0; px < x1; px++ {
			dx := float32(px) + 0.5 - cx
			dist := sqrtf(dx*dx + dy*dy)
			cov := clampf(radius-dist+0.5, 0, 1)
			if cov <= 0 {
				continue
			}
			hue := atan2f(dx, -dy)*inv2pi + 0.5
			rgb := hsvToRGBf(hue, fminf(dist/radius, 1), value)
			putCov(&row[px], paintFrom(keepAlpha(keep), [4]float32{rgb[0], rgb[1], rgb[2], 1}), cov, keep)
		}
	}
}

func (r *Raster) gradientKeep(x, y, w, h float32, tl, tr, br, bl [4]float32, keep bool) {
	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		v := clampf((float32(py)+0.5-y)/h, 0, 1)

		var left, right [4]float32
		for k := range 4 {
			left[k] = tl[k] + (bl[k]-tl[k])*v
			right[k] = tr[k] + (br[k]-tr[k])*v
		}

		for px := x0; px < x1; px++ {
			u := clampf((float32(px)+0.5-x)/w, 0, 1)

			var c [4]float32
			for k := range 4 {
				c[k] = left[k] + (right[k]-left[k])*u
			}
			putCov(&row[px], paintFrom(keepAlpha(keep), c), 1, keep)
		}
	}
}

func (r *Raster) sphereKeep(cx, cy, radius float32, light [3]float32, rgba [4]float32, keep bool) {
	if radius <= 0 {
		return
	}
	x0, y0, x1, y1, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1)
	if !ok {
		return
	}
	L := light
	length := sqrtf(L[0]*L[0] + L[1]*L[1] + L[2]*L[2])
	if length > 0 {
		L[0] /= length
		L[1] /= length
		L[2] /= length
	} else {
		L[2] = 1
	}
	// half vector for a viewer looking down -z
	H := [3]float32{L[0], L[1], L[2] + 1}
	hl := sqrtf(H[0]*H[0] + H[1]*H[1] + H[2]*H[2])
	if hl > 0 {
		H[0] /= hl
		H[1] /= hl
		H[2] /= hl
	}

	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]

		ny := -(float32(py) + 0.5 - cy) / radius // up is +y
		for px := x0; px < x1; px++ {
			nx := (float32(px) + 0.5 - cx) / radius
			d2 := nx*nx + ny*ny
			cov := clampf((1-sqrtf(d2))*radius+0.5, 0, 1)
			if cov <= 0 {
				continue
			}
			nz := sqrtf(fmaxf(0, 1-d2))
			diff := fmaxf(0, nx*L[0]+ny*L[1]+nz*L[2])
			spec := fmaxf(0, nx*H[0]+ny*H[1]+nz*H[2])
			spec *= spec
			spec *= spec
			spec = spec * spec * spec * spec // ^16

			var c [4]float32
			for k := range 3 {
				c[k] = rgba[k]*(0.12+0.88*diff) + 0.6*spec
			}
			c[3] = rgba[3]
			putCov(&row[px], paintFrom(keepAlpha(keep), c), cov, keep)
		}
	}
}
