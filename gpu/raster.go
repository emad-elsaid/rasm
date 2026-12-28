// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"image"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm/gpu/internal/software"
	"github.com/emad-elsaid/rasm/internal/colorfield"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

// Corner masks select which corners of a box to round.
const (
	CornerTopLeft     = 1 << 0
	CornerTopRight    = 1 << 1
	CornerBottomRight = 1 << 2
	CornerBottomLeft  = 1 << 3
	CornerAll         = 15
)

// Limit retained scratch per buffer after a burst without restricting the draw.
const maxScratchBytes = 1 << 20

// Raster draws into a software frame or forwards primitives to an attached sink.
type Raster struct {
	cpu        *software.Frame
	w, h       int
	fullDamage bool

	cx0, cy0, cx1, cy1 int // clip, exclusive max, always inside the buffer

	damage   [][4]int
	polyCov  []float32
	polyXs   []float32
	disc     *discCache
	geometry *GeometryCache
	scaled   *scaledImage

	// 0xFF000000 keeps alpha (premultiplied 0xAARRGGBB), else the alpha byte stays 0.
	alpha uint32

	text       *text.Resources
	fontFamily string
	fontFlags  int

	// stream mode: when non-nil, drawing operations emit geometry to the
	// sink instead of pixels, the GPU backend seam (gpu/stream.go).
	sink   Sink
	stream *sinkState
}

// paint is a color packed for the frame's alpha mode.
type paint struct {
	rgb uint32 // 0x00RRGGBB, or 0xFFRRGGBB in a raster that keeps alpha
	a   int    // 0..256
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

func packedRGB(r, g, b float32) uint32 {
	return uint32(scalar.Clamp(r, 0, 1)*255+0.5)<<16 |
		uint32(scalar.Clamp(g, 0, 1)*255+0.5)<<8 |
		uint32(scalar.Clamp(b, 0, 1)*255+0.5)
}

// paintFrom packs a float color for alpha mode: 0xFF000000 when kept.
func paintFrom(alpha uint32, c [4]float32) paint {
	return paint{
		rgb: packedRGB(c[0], c[1], c[2]) | alpha,
		a:   int(scalar.Clamp(c[3], 0, 1)*256 + 0.5),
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
	r.resize(width, height)

	return r
}

// BeginFrame starts a frame, resizing (and fully damaging) when the size changes.
func (r *Raster) BeginFrame(width, height int) {
	if width > 0 && height > 0 && (width != r.w || height != r.h) {
		r.resize(width, height)
	}

	r.resetClip()

	if r.sink != nil {
		r.stream.valid = false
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

// Pixels returns the top-down software frame, allocating it on demand without reading back a sink.
func (r *Raster) Pixels() []uint32 {
	if r.w == 0 || r.h == 0 {
		return nil
	}

	return r.software().Pixels()
}

// Sample reads a top-down packed pixel from the active target when it supports readback.
func (r *Raster) Sample(x, y int) (uint32, bool) {
	if r == nil {
		return 0, false
	}

	if x < 0 || y < 0 || x >= r.w || y >= r.h {
		return 0, false
	}

	if r.sink == nil {
		return r.Pixels()[y*r.w+x], true
	}

	s := sinkFunc(r.sink)
	if s == nil || s.SampleFunc == nil {
		return 0, false
	}

	return s.SampleFunc(x, y)
}

// Image returns the current frame as an NRGBA image: opaque in the
// default mode, unpremultiplied straight alpha when SetAlpha is on.
func (r *Raster) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, r.w, r.h))
	for y := range r.h {
		row := r.row(y)
		dst := img.Pix[y*img.Stride : y*img.Stride+4*r.w]

		if r.alpha == 0 {
			for x, v := range row {
				dst[4*x+0] = byte(v >> 16 & 255)
				dst[4*x+1] = byte(v >> 8 & 255)
				dst[4*x+2] = byte(v & 255)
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
	x0, y0 := max(x, r.cx0), max(y, r.cy0)
	x1, y1 := min(addSat(x, w), r.cx1), min(addSat(y, h), r.cy1)

	if x0 >= x1 || y0 >= y1 {
		return
	}

	if r.sink != nil {
		r.sink.ClearRect(x0, y0, x1-x0, y1-y0, [4]float32{})

		return
	}

	for py := y0; py < y1; py++ {
		clear(r.row(py)[x0:x1])
	}
}

// SetClip clips subsequent drawing; w/h <= 0 removes the clip.
func (r *Raster) SetClip(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		r.resetClip()
	} else {
		r.cx0 = scalar.Clamp(x, 0, r.w)
		r.cy0 = scalar.Clamp(y, 0, r.h)
		r.cx1 = scalar.Clamp(addSat(x, w), 0, r.w)
		r.cy1 = scalar.Clamp(addSat(y, h), 0, r.h)
	}

	if r.sink != nil {
		r.stream.valid = false
		r.emitClip()
	}
}

// View shares pixels under a narrower clip; serialize drawing and run frames only on the parent.
func (r *Raster) View(x0, y0, x1, y1 int) Raster {
	r.software()

	if r.sink != nil {
		r.geometryCache()
	}

	dst := *r

	dst.cx0 = scalar.Clamp(max(x0, r.cx0), 0, r.w)
	dst.cy0 = scalar.Clamp(max(y0, r.cy0), 0, r.h)
	dst.cx1 = scalar.Clamp(min(x1, r.cx1), dst.cx0, r.w)
	dst.cy1 = scalar.Clamp(min(y1, r.cy1), dst.cy0, r.h)

	return dst
}

// EndFrame computes damage and returns any error submitting the frame to its sink.
func (r *Raster) EndFrame() error {
	return r.EndFrameRegion(0, 0, r.w, r.h)
}

// EndFrameRegion is EndFrame that only diffs tiles touching the region
// that was redrawn: the rest of the frame is known to be unchanged, so a
// partial redraw costs O(region), not O(window).
func (r *Raster) EndFrameRegion(rx, ry, rw, rh int) error {
	if r.fullDamage || rw <= 0 || rh <= 0 {
		rx, ry, rw, rh = 0, 0, r.w, r.h
	}

	x0, y0 := scalar.Clamp(rx, 0, r.w), scalar.Clamp(ry, 0, r.h)
	x1, y1 := scalar.Clamp(addSat(rx, rw), 0, r.w), scalar.Clamp(addSat(ry, rh), 0, r.h)

	r.damage = r.damage[:0]

	if r.sink != nil {
		if x1 > x0 && y1 > y0 {
			r.damage = append(r.damage, [4]int{x0, y0, x1 - x0, y1 - y0})
		}

		r.fullDamage = false

		return r.endSinkFrame()
	}

	if r.w > 0 && r.h > 0 {
		r.damage = r.software().Damage(r.damage, r.fullDamage, x0, y0, x1, y1)
		r.fullDamage = false
	}

	return nil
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
	if a >= b || factor <= 0 {
		return
	}

	row = row[a:b]
	if factor >= 256 {
		for i := range row {
			row[i] = p.rgb
		}

		return
	}

	for i, dst := range row {
		row[i] = blend(dst, p.rgb, uint32(factor), keep)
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
			d = max(qx, qy) - rad
			if d <= -0.5 {
				row[px] = p.over(row[px], p.a, keep)

				continue
			}
		} else {
			mx, my := max(qx, 0), max(qy, 0)

			d = sqrtf(mx*mx+my*my) + min(max(qx, qy), 0) - rad
		}

		putCov(&row[px], p, scalar.Clamp(0.5-d, 0, 1), keep)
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
		return max(qx, qy) - rr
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

func widgetSpan(row []uint32, sy, x, y, w, h, safe float32, x0, x1 int, pInner paint, keep bool) (start, end int) {
	rowInside := (sy-y) >= safe && (y+h-sy) >= safe
	sa, sb := x1, x1 // interior span of this row, filled directly

	if rowInside {
		sa = scalar.Clamp(int(ceilf(x+safe-0.5)), x0, x1)
		sb = scalar.Clamp(int(floorf(x+w-safe-0.5))+1, x0, x1)

		if sb <= sa {
			sa, sb = x1, x1
		} else {
			pInner.span(row, sa, sb, pInner.a, keep)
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

// interior returns a conservative span of fully covered pixels, even with square corners.
func (b roundedBox) interior(y float32, x0, x1 int) (start, end int) {
	dy := absf(y - b.cy)
	if dy > b.hh-1 || max(absf(b.cx), absf(b.cy), b.hw, b.hh) > 1e6 {
		return x1, x1
	}

	half := b.hw - 1
	if q := dy - (b.hh - b.radius); q > 0 {
		rad := b.radius - 1

		half = b.hw - b.radius + sqrtf(max(0, rad*rad-q*q))
	}

	return scalar.Clamp(int(ceilf(b.cx-half)), x0, x1), scalar.Clamp(int(floorf(b.cx+half)), x0, x1)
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
		cov := scalar.Clamp(0.5-d, 0, 1)

		if inks.hasEmboss && sy > b.cy {
			// emboss: the same shape shifted 1px down, visible only outside
			de := b.distance(sx, sy-1)
			ecov := scalar.Clamp(0.5-de, 0, 1) - cov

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
			innerCov := scalar.Clamp(0.5-(d+ow), 0, 1)
			band := cov - innerCov

			if band > 0 {
				putCov(&row[px], inks.outline, band, keep)
			}
		}
	}
}

// WidgetBase draws an inset fill, an outline of width Pixelsize and a lower emboss shifted down one pixel.
func (r *Raster) WidgetBase(p *WidgetBase) {
	if r.sink != nil {
		r.streamWidgetBase(p)

		return
	}

	r.widgetBaseKeep(p, r.alpha != 0)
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
	co := scalar.Clamp(0.5-(ay-hh), 0, 1)
	ci := min(co, scalar.Clamp(0.5-(ay-hhi), 0, 1))
	ec := float32(0)

	if inks.hasEmboss && sy > cy {
		ec = scalar.Clamp(0.5-(absf(sy-px1-cy)-hh), 0, 1) - co
	}

	band := float32(0)
	if inks.hasOutline {
		band = co - ci
	}

	fillInner := inks.hasInner && ci > 0
	hasEdge := ec > 0 || band > 0

	if !hasEdge {
		if fillInner {
			pIn.span(row, 0, len(row), int(ci*float32(pIn.a)+0.5), keep)
		}

		return
	}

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
	start, end := scalar.Clamp(-3*sigma, low, high), scalar.Clamp(3*sigma, low, high)
	dy, k := (end-start)*0.25, float32(0.70710678)/sigma
	norm := dy / (2.50662827 * sigma)

	y, v := start+dy*0.5, float32(0)
	for i := 0; i < 4; i, y = i+1, y+dy {
		delta := min(hh-corner-absf(py-y), 0)
		curved := hw - corner + sqrtf(max(0, corner*corner-delta*delta))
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

	r.shadowKeep(shape, radius, box, boxRadius, max(sigma, 0), true, rgba, 1, r.alpha != 0)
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

func polygonRow(pts [][2]float32, xs, cov []float32, y, x0, x1 int) bool {
	n := len(pts)

	var counts [polySubsamples]int

	const subW = float32(1) / polySubsamples

	for i, j := 0, n-1; i < n; i, j = i+1, i {
		ay, by := pts[j][1], pts[i][1]
		if (ay <= float32(y) && by <= float32(y)) || (ay >= float32(y+1) && by >= float32(y+1)) {
			continue
		}

		for s := range polySubsamples {
			sy := float32(y) + (float32(s)+0.5)*subW
			if (ay <= sy && by > sy) || (by <= sy && ay > sy) {
				t := (sy - ay) / (by - ay)

				xs[s*n+counts[s]] = pts[j][0] + float32(t*(pts[i][0]-pts[j][0]))
				counts[s]++
			}
		}
	}

	hit := false

	for s, count := range counts {
		if count >= 2 && polygonSample(xs[s*n:s*n+count], cov, subW, x0, x1) {
			hit = true
		}
	}

	return hit
}

func polygonSample(xs, cov []float32, subW float32, x0, x1 int) bool {
	hit := false

	slices.Sort(xs)

	// even-odd spans with fractional horizontal coverage at the ends
	for k := 0; k+1 < len(xs); k += 2 {
		a, b := max(xs[k], float32(x0)), min(xs[k+1], float32(x1))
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

	rad := max(0.5, size*0.5)

	for i, point := range co {
		if i >= len(col) {
			break
		}

		r.Circle(point[0], point[1], rad, 0, col[i])
	}
}

func wheelColor(dx, dy, saturation, value float32) [4]float32 {
	r, g, b := colorfield.RGB(colorfield.Hue(dx, -dy), min(saturation, 1), value)

	return [4]float32{r, g, b, 1}
}

// HSVCircle draws a color wheel with red at the bottom, saturation increasing outward and brightness set by value.
func (r *Raster) HSVCircle(cx, cy, radius, value float32) {
	if r.sink != nil {
		r.streamHSVCircle(cx, cy, radius, value)

		return
	}

	r.drawDisc(disc{cx: cx, cy: cy, radius: radius, value: value})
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

	r.drawDisc(disc{cx: cx, cy: cy, radius: radius, light: light, rgba: rgba, sphere: true})
}

// DrawImage composites a filtered source rectangle in image pixels (nil for all) with alpha, copying aligned 1:1 samples exactly.
func (r *Raster) DrawImage(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if r.sink != nil {
		r.streamImage(x, y, w, h, img, src, alpha, flags)

		return
	}

	r.imageKeep(x, y, w, h, img, src, alpha, flags, r.alpha != 0)
}

// Mesh draws n/3 triangles: vertex vtx[idx[i]] translated by (ox, oy),
// colored col * texel(u, v) and blended source-over with straight alpha.
// Pixels whose centers fall inside a triangle are drawn (top-left rule,
// 1/256 px vertex precision, like D3D); anti-aliasing comes from the mesh
// itself. Clip (x0, y0, x1, y1 in vertex space, also translated) narrows
// the raster's clip to whole pixels like a scissor rectangle.
func (r *Raster) Mesh(vtx []MeshVertex, idx []uint16, tex *Texture, flags int, clip *[4]float32, ox, oy float32) {
	if r.sink != nil {
		r.streamMesh(vtx, idx, tex, flags, clip, ox, oy)

		return
	}

	meshIndexed(r, vtx, idx, tex, flags, clip, ox, oy)
}

// Mesh32 is Mesh with uint32 indices.
func (r *Raster) Mesh32(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, clip *[4]float32, ox, oy float32) {
	if r.sink != nil {
		r.streamMesh32(vtx, idx, tex, flags, clip, ox, oy)

		return
	}

	meshIndexed(r, vtx, idx, tex, flags, clip, ox, oy)
}

// SetGeometryCache shares sampled geometry with other rasters on the same UI goroutine.
func (r *Raster) SetGeometryCache(cache *GeometryCache) {
	r.geometry = cache
}

// AttachSink directs drawing to s and releases the previous software frame for a non-nil sink.
func (r *Raster) AttachSink(s Sink) {
	if s != nil {
		r.cpu = nil
		r.disc = nil
		r.scaled = nil
		r.stream = &sinkState{}
	} else if r.sink != nil {
		r.stream = nil
		r.Invalidate()
	}

	r.sink = s
	if s != nil {
		if state, ok := s.(textResourceSink); ok {
			state.SetTextResources(r.TextResources())
		}

		if state, ok := s.(alphaSink); ok {
			state.SetAlpha(r.alpha != 0)
		}

		s.Font(r.fontFamily, r.textFlags(r.fontFlags))
	}
}

// DetachSink stops forwarding drawing commands.
func (r *Raster) DetachSink() {
	r.AttachSink(nil)
}

// SinkAttached reports whether a drawing sink is active.
func (r *Raster) SinkAttached() bool {
	return r.sink != nil
}

// Device returns the attached native device, or nil for software and recording sinks.
func (r *Raster) Device() Device {
	if r != nil {
		if s := sinkFunc(r.sink); s != nil {
			return s.Device
		}
	}

	return nil
}

// DrawTarget composites the entire target with the current clip and the specified opacity.
func (r *Raster) DrawTarget(x, y, w, h float32, t Target, alpha float32) error {
	if r.Device() == nil {
		return ErrNoDevice
	}

	if w <= 0 || h <= 0 || !(alpha > 0) {
		return nil
	}

	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok || !r.emitClip() {
		return nil
	}

	s := sinkFunc(r.sink)
	if s == nil || s.DrawTargetFunc == nil {
		return ErrNoDevice
	}

	return s.DrawTargetFunc([4]float32{x, y, w, h}, t, min(alpha, 1))
}

// TextResources returns the raster's fonts and caches, private by default.
func (r *Raster) TextResources() *text.Resources {
	if r.text == nil {
		r.text = text.NewResources()
	}

	return r.text
}

// SetTextResources binds fonts to this raster and its sink; nil selects a new private owner.
func (r *Raster) SetTextResources(resources *text.Resources) {
	r.text = resources
	if s, ok := r.sink.(textResourceSink); ok {
		s.SetTextResources(r.TextResources())
	}
}

// SetFont selects the CSS family list and style flags used by DrawText.
func (r *Raster) SetFont(family string, flags int) {
	r.fontFamily = family
	r.fontFlags = flags

	if r.sink != nil {
		r.sink.Font(family, r.textFlags(flags))
	}
}

// DrawText draws a string at baseline position (x, y).
func (r *Raster) DrawText(x, y float32, s string, size float32, rgba [4]float32) bool {
	if s == "" {
		return true
	}

	flags := r.textFlags(r.fontFlags)
	fonts := r.TextResources()

	if r.sink != nil {
		run := fonts.Layout(r.fontFamily, flags, size, s)
		if run == nil || run.ColorPixels(packedRGB(rgba[0], rgba[1], rgba[2])) == nil {
			r.streamText(x, y, s, size, rgba)
		} else {
			r.DrawTextRun(x, y, run, rgba)
		}

		return true
	}

	run, advance := fonts.PrepareText(r.fontFamily, flags, size, s)

	if run == nil && advance == 0 {
		_, ok := fonts.MeasureText(r.fontFamily, flags, size, s)

		return ok
	}

	r.DrawTextRun(x, y, run, rgba)

	return true
}

// DrawTextRun draws a prepared run at (x, y) using the run's font registry.
func (r *Raster) DrawTextRun(x, y float32, run *text.Run, rgba [4]float32) {
	run = run.Drawable()

	owner, family, original, size, content := run.Source()

	if owner == nil {
		return
	}

	flags := r.textFlags(original)
	ink := packedRGB(rgba[0], rgba[1], rgba[2])

	if run.Contextual() && flags&int(TextLCD) != 0 && r.drawContextualLCD(x, y, run, rgba, ink) {
		return
	}

	if img, dx, dy := runPixmap(x, y, run, ink); img != nil {
		r.DrawImage(dx, dy, float32(img.W), float32(img.H), img, nil, rgba[3], ImageNearest)

		return
	}

	if r.sink != nil {
		if s, ok := r.sink.(textResourceSink); ok && owner != r.text {
			s.SetTextResources(owner)
			defer s.SetTextResources(r.TextResources())
		}

		if family != r.fontFamily || flags != r.textFlags(r.fontFlags) {
			r.sink.Font(family, flags)
			defer r.sink.Font(r.fontFamily, r.textFlags(r.fontFlags))
		}

		r.streamText(x, y, content, size, rgba)

		return
	}

	if flags != original && !run.Contextual() {
		run, _ = owner.PrepareText(family, flags, size, content)
	}

	r.drawTextRunKeep(x, y, run, rgba, r.alpha != 0)
}

// MeasureText uses the attached backend's metrics when it provides them.
func (r *Raster) MeasureText(family string, flags int, size float32, s string) (float32, bool) {
	if measure := r.MeasureTextFunc(); measure != nil {
		return measure(family, flags, size, s)
	}

	return r.TextResources().MeasureText(family, flags, size, s)
}

// MeasureTextFunc returns the backend callback when it supplies its own metrics.
func (r *Raster) MeasureTextFunc() func(string, int, float32, string) (float32, bool) {
	if r == nil || r.sink == nil {
		return nil
	}

	if s := sinkFunc(r.sink); s != nil && s.MeasureTextFunc == nil {
		return nil
	}

	if _, ok := r.sink.(*CommandBuffer); ok {
		return nil
	}

	return r.sink.MeasureText
}

// TextMetricsID identifies the attached backend metrics, or nil for local fonts.
func (r *Raster) TextMetricsID() *byte {
	if r.MeasureTextFunc() == nil {
		return nil
	}

	return &r.stream.metricsID
}

// clipBox clips an integer bbox [x0,x1) x [y0,y1); ok is false when empty.
func (r *Raster) clipBox(fx0, fy0, fx1, fy1 float32) (x0, y0, x1, y1 int, ok bool) {
	if !(fx1 > fx0) || !(fy1 > fy0) {
		return 0, 0, 0, 0, false
	}

	// Guard against NaN / huge values before converting to int.
	fx0 = scalar.Clamp(fx0, -1e6, 1e6)
	fy0 = scalar.Clamp(fy0, -1e6, 1e6)
	fx1 = scalar.Clamp(fx1, -1e6, 1e6)
	fy1 = scalar.Clamp(fy1, -1e6, 1e6)
	x0 = scalar.Clamp(int(floorf(fx0)), r.cx0, r.cx1)
	y0 = scalar.Clamp(int(floorf(fy0)), r.cy0, r.cy1)
	x1 = scalar.Clamp(int(ceilf(fx1)), r.cx0, r.cx1)
	y1 = scalar.Clamp(int(ceilf(fy1)), r.cy0, r.cy1)

	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

func (r *Raster) resetClip() {
	r.cx0, r.cy0, r.cx1, r.cy1 = 0, 0, r.w, r.h
}

func (r *Raster) resize(w, h int) {
	r.w, r.h = max(1, w), max(1, h)
	r.fullDamage = true

	if r.sink != nil {
		r.cpu = nil
	} else if r.cpu != nil {
		r.cpu = software.New(r.w, r.h, r.cpu)
	}

	r.resetClip()
}

func (r *Raster) row(y int) []uint32 {
	return r.Pixels()[y*r.w : y*r.w+r.w]
}

func (r *Raster) software() *software.Frame {
	if r.cpu == nil {
		r.cpu = software.New(r.w, r.h, nil)
	}

	return r.cpu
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
	ix0 := scalar.Clamp(int(ceilf(fx0)), x0, x1)
	ix1 := scalar.Clamp(int(floorf(fx1)), ix0, x1)

	for py := y0; py < y1; py++ {
		cy := min(fy1, float32(py)+1) - max(fy0, float32(py))
		if cy <= 0 {
			continue
		}

		row := r.row(py)

		for px := x0; px < ix0; px++ {
			cx := min(fx1, float32(px)+1) - max(fx0, float32(px))
			putCov(&row[px], p, cx*cy, keep)
		}

		factor := 256
		if !(cy >= 1 && p.a >= 256) {
			factor = int(cy*float32(p.a) + 0.5)
		}

		p.span(row, ix0, ix1, factor, keep)

		for px := ix1; px < x1; px++ {
			cx := min(fx1, float32(px)+1) - max(fx0, float32(px))
			putCov(&row[px], p, cx*cy, keep)
		}
	}
}

func (r *Raster) roundRectKeep(x, y, w, h, radius float32, rgba [4]float32, keep bool) {
	if w <= 0 || h <= 0 {
		return
	}

	hw, hh := w*0.5, h*0.5
	rad := min(radius, hw, hh)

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
		row := r.row(py)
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
			sa = scalar.Clamp(int(ceilf(cx-ih-0.5)), x0, x1)
			sb = scalar.Clamp(int(floorf(cx+ih-0.5))+1, x0, x1)

			if sb > sa {
				p.span(row, sa, sb, p.a, keep)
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

	ext := radius + max(lineWidth, 0) + 1
	x0, y0, x1, y1, ok := r.clipBox(cx-ext, cy-ext, cx+ext, cy+ext)

	if !ok {
		return
	}

	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}

	halfLW := lineWidth * 0.5
	inner := radius - max(halfLW, 0)
	core := roundedBox{cx, cy, inner, inner, inner, CornerAll}

	for py := y0; py < y1; py++ {
		row := r.row(py)
		dy := float32(py) + 0.5 - cy

		left, right := core.interior(float32(py)+0.5, x0, x1)
		if lineWidth <= 0 {
			p.span(row, left, right, p.a, keep)
		}

		for px := x0; px < x1; px++ {
			if px == left && left < right {
				px = right - 1

				continue
			}

			dx := float32(px) + 0.5 - cx
			dist := sqrtf(dx*dx + dy*dy)

			var cov float32

			if lineWidth > 0 {
				cov = scalar.Clamp(halfLW-absf(dist-radius)+0.5, 0, 1)
			} else {
				cov = scalar.Clamp(radius-dist+0.5, 0, 1)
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
		xa, xb := min(x1, x2), max(x1, x2)
		r.fillRectKeep(xa, y1-(width-1)*0.5, max(xb-xa, 1), width, rgba, keep)

		return
	}

	if x1 == x2 {
		ya, yb := min(y1, y2), max(y1, y2)
		r.fillRectKeep(x1-(width-1)*0.5, ya, width, max(yb-ya, 1), rgba, keep)

		return
	}

	// diagonal: anti-aliased capsule between pixel centers
	ax, ay, bx, by := x1+0.5, y1+0.5, x2+0.5, y2+0.5
	hw := width * 0.5
	ix0, iy0, ix1, iy1, ok := r.clipBox(
		min(ax, bx)-hw-1, min(ay, by)-hw-1,
		max(ax, bx)+hw+1, max(ay, by)+hw+1)

	if !ok {
		return
	}

	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}

	vx, vy := bx-ax, by-ay
	len2 := vx*vx + vy*vy
	slope := vx / vy
	reach := (hw + 1) * (1 + absf(slope))

	for py := iy0; py < iy1; py++ {
		row := r.row(py)
		wy := float32(py) + 0.5 - ay

		left, right := ix0, ix1
		if reach < float32(ix1-ix0) && len2 < 1e12 {
			center := ax + slope*wy

			left = max(left, int(floorf(center-reach)))
			right = min(right, int(ceilf(center+reach)))
		}

		for px := left; px < right; px++ {
			wx := float32(px) + 0.5 - ax
			t := scalar.Clamp((wx*vx+wy*vy)/len2, 0, 1)
			ex, ey := wx-vx*t, wy-vy*t
			d := sqrtf(ex*ex+ey*ey) - hw
			putCov(&row[px], p, scalar.Clamp(0.5-d, 0, 1), keep)
		}
	}
}

func widgetInnerColors(top, bottom *[4]float32) (upper, lower *[4]float32) {
	if top == nil {
		top = bottom
	}

	if bottom == nil {
		bottom = top
	}

	return top, bottom
}

func (r *Raster) widgetKeep(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32, keep bool,
) {
	if w <= 0 || h <= 0 {
		return
	}

	hw, hh := w*0.5, h*0.5
	rad := scalar.Clamp(radius, 0, min(hw, hh))
	cx, cy := x+hw, y+hh
	ow := float32(0)

	if outline != nil {
		ow = max(outlineWidth, 0)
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

	top, bot := widgetInnerColors(innerTop, innerBottom)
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
		row := r.row(py)
		sy := float32(py) + 0.5

		if gradient {
			t := scalar.Clamp((sy-y)/h, 0, 1)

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

	px1 := p.pixelSize()
	hw, hh, cx, cy := w*0.5, h*0.5, x+w*0.5, y+h*0.5
	rad := scalar.Clamp(p.Rad, 0, min(hw, hh))
	hwi, hhi := hw-px1, hh-px1
	radi := scalar.Clamp(p.Radi, 0, max(0, min(hwi, hhi)))

	inks := p.paints(keep)
	if !inks.hasInner && !inks.hasOutline && !inks.hasEmboss {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(x-1, y-1, x+w+1, y+h+px1+1)
	if !ok {
		return
	}

	gradient := p.Inner1 != p.Inner2
	outer := roundedBox{cx, cy, hw, hh, rad, p.Corners}
	inner := roundedBox{cx, cy, hwi, hhi, radi, p.Corners}

	// columns farther than this from the edges never see a corner
	cornerw := max(rad, radi) + px1 + 1
	spanA := scalar.Clamp(int(ceilf(x+cornerw-0.5)), x0, x1)
	spanB := scalar.Clamp(int(floorf(x+w-cornerw-0.5))+1, spanA, x1)

	exact := p.AlphaChecker || (gradient && p.ShadeHorizontal)
	if exact {
		spanA, spanB = x1, x1
	}

	for py := y0; py < y1; py++ {
		row := r.row(py)
		sy := float32(py) + 0.5

		if gradient && !p.ShadeHorizontal {
			t := scalar.Clamp((sy-(y+px1))/max(1, h-2*px1), 0, 1)

			inks.inner = p.shade(t, keep)
		}

		a, b := spanA, spanB

		if !exact {
			left, right := inner.interior(sy, x0, x1)
			if right-left > b-a {
				a, b = outer.interior(sy, left, right)
			}
		}

		if a < b {
			inks.baseSpan(row[a:b], sy, cy, hh, hhi, px1, keep)
		}

		// corner columns (and everything on the exact path): full SDF
		p.baseEdges(row, x0, x1, a, b, sy, outer, inner, px1, inks, gradient, keep)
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

	ext := max(lineWidth, 0) + 1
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
		row := r.row(py)
		dy := (float32(py) + 0.5 - cy) / ry

		for px := x0; px < x1; px++ {
			dx := (float32(px) + 0.5 - cx) / rx
			// first-order distance: (|p/r| - 1) / |grad|, accurate near the edge
			k := sqrtf(dx*dx + dy*dy)
			gx, gy := dx/rx, dy/ry
			g := sqrtf(gx*gx + gy*gy)
			d := -min(rx, ry)

			if g > 0 {
				d = (k - 1) * k / g
			}

			var cov float32

			if lineWidth > 0 {
				cov = scalar.Clamp(halfLW-absf(d)+0.5, 0, 1)
			} else {
				cov = scalar.Clamp(0.5-d, 0, 1)
			}

			putCov(&row[px], p, cov, keep)
		}
	}
}

func (r *Raster) shadowKeep(shape [4]float32, rad float32, box [4]float32,
	brad, size float32, gauss bool, rgba [4]float32, gain float32, keep bool,
) {
	x, y, w, h := shape[0], shape[1], shape[2], shape[3]
	if w <= 0 || h <= 0 {
		return
	}

	if rgba[3] <= 0 || gain <= 0 || (!gauss && size <= 0) {
		return
	}

	reach := shadowReach(size, gauss)
	x0, y0, x1, y1, ok := r.clipBox(x-reach, y-reach, x+w+reach, y+h+reach)

	if !ok {
		return
	}

	hw, hh := w*0.5, h*0.5
	caster := roundedBox{x + hw, y + hh, hw, hh, scalar.Clamp(rad, 0, min(hw, hh)), CornerAll}

	bhw, bhh := max(box[2], 0)*0.5, max(box[3], 0)*0.5
	occluder := roundedBox{box[0] + bhw, box[1] + bhh, bhw, bhh, scalar.Clamp(brad, 0, min(bhw, bhh)), CornerAll}

	p := paintFrom(keepAlpha(keep), rgba)

	for py := y0; py < y1; py++ {
		row := r.row(py)
		sy := float32(py) + 0.5
		left, right := occluder.interior(sy, x0, x1)

		for px := x0; px < x1; px++ {
			if px == left && left < right {
				px = right - 1

				continue
			}

			sx := float32(px) + 0.5
			// only outside the box (it covers the inside)
			dbox := occluder.distance(sx, sy)
			if dbox <= -0.5 {
				continue
			}

			t := caster.shadowCoverage(sx, sy, size, gauss)
			putCov(&row[px], p, t*gain*scalar.Clamp(0.5+dbox, 0, 1), keep)
		}
	}
}

func (b roundedBox) shadowCoverage(x, y, size float32, gauss bool) float32 {
	if gauss {
		if size < 0.25 {
			return scalar.Clamp(0.5-b.distance(x, y), 0, 1)
		}

		return shadowGauss(x-b.cx, y-b.cy, b.hw, b.hh, b.radius, size)
	}

	t := 1 - scalar.Clamp(b.distance(x, y)/size, 0, 1)

	return t * t * (3 - 2*t)
}

func shadowReach(size float32, gauss bool) float32 {
	if gauss {
		return 3*size + 1
	}

	return size + 1
}

func polygonScratch(buf *[]float32, n int) []float32 {
	if n > maxScratchBytes/4 {
		return make([]float32, n)
	}

	if cap(*buf) < n {
		*buf = make([]float32, n)
	}

	return (*buf)[:n]
}

func (r *Raster) polygonKeep(pts [][2]float32, rgba [4]float32, keep bool) {
	n := len(pts)
	if n < 3 {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(polygonBounds(pts))
	if !ok {
		return
	}

	p := paintFrom(keepAlpha(keep), rgba)
	if p.a <= 0 {
		return
	}

	span := x1 - x0
	cov := polygonScratch(&r.polyCov, span+1)
	xs := polygonScratch(&r.polyXs, n*polySubsamples)

	for py := y0; py < y1; py++ {
		clear(cov)

		if !polygonRow(pts, xs, cov, py, x0, x1) {
			continue
		}

		row := r.row(py)[x0:x1]

		for x, c := range cov[:span] {
			if c >= 1 {
				row[x] = p.over(row[x], p.a, keep)
			} else if c > 0 {
				putCov(&row[x], p, c, keep)
			}
		}
	}
}

func polygonBounds(pts [][2]float32) (minX, minY, maxX, maxY float32) {
	minx, miny := pts[0][0], pts[0][1]
	maxx, maxy := minx, miny

	for _, pt := range pts[1:] {
		minx = min(minx, pt[0])
		maxx = max(maxx, pt[0])
		miny = min(miny, pt[1])
		maxy = max(maxy, pt[1])
	}

	return minx, miny, maxx, maxy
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
		min(v[0][0], v[1][0], v[2][0]), min(v[0][1], v[1][1], v[2][1]),
		max(v[0][0], v[1][0], v[2][0]), max(v[0][1], v[1][1], v[2][1]))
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
		row := r.row(py)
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

type disc struct {
	cx, cy, radius, value float32
	sphere                bool
	light                 [3]float32
	rgba                  [4]float32
}

type discCache struct {
	key    disc
	bounds image.Rectangle
	pixels []discPixel
}

type discPixel struct {
	rgb    uint32
	factor uint32
}

func (w *discCache) draw(r *Raster, bounds image.Rectangle) {
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := r.row(y)[bounds.Min.X:bounds.Max.X]
		start := (y-w.bounds.Min.Y)*w.bounds.Dx() + bounds.Min.X - w.bounds.Min.X

		for i, p := range w.pixels[start : start+len(row)] {
			if p.factor == 256 {
				row[i] = p.rgb | r.alpha
			} else if p.factor > 0 {
				row[i] = blend(row[i], p.rgb|r.alpha, p.factor, r.alpha != 0)
			}
		}
	}
}

func (r *Raster) drawDisc(key disc) {
	cx, cy, radius := key.cx, key.cy, key.radius
	if radius <= 0 {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1)
	if !ok {
		return
	}

	bounds := image.Rect(x0, y0, x1, y1)
	w := r.disc

	if w != nil && w.key == key && bounds.In(w.bounds) {
		w.draw(r, bounds)

		return
	}

	var pixels []discPixel

	if bounds.Dx() <= maxScratchBytes/8/bounds.Dy() {
		if w == nil {
			w = &discCache{}
			r.disc = w
		}

		n := bounds.Dx() * bounds.Dy()
		if cap(w.pixels) < n {
			pixels = make([]discPixel, n)
		} else {
			pixels = w.pixels[:n]
			clear(pixels)
		}

		*w = discCache{key, bounds, pixels}
	}

	lighting := newSphereLighting(key.light, key.rgba)

	for py := y0; py < y1; py++ {
		row := r.row(py)
		dy := float32(py) + 0.5 - cy

		for px := x0; px < x1; px++ {
			dx := float32(px) + 0.5 - cx
			p, cov := key.sample(dx, dy, &lighting)

			if cov <= 0 {
				continue
			}

			if pixels != nil {
				pixels[(py-y0)*bounds.Dx()+px-x0] = discPixel{p.rgb, uint32(cov*float32(p.a) + 0.5)}
			}

			p.rgb |= r.alpha
			putCov(&row[px], p, cov, r.alpha != 0)
		}
	}
}

func (r *Raster) gradientKeep(x, y, w, h float32, tl, tr, br, bl [4]float32, keep bool) {
	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}

	repeat := tl == bl && tr == br && tl[3] == 1 && tr[3] == 1

	for py := y0; py < y1; py++ {
		row := r.row(py)
		if repeat && py != y0 {
			copy(row[x0:x1], r.row(y0)[x0:x1])

			continue
		}

		v := scalar.Clamp((float32(py)+0.5-y)/h, 0, 1)

		var left, right [4]float32

		for k := range 4 {
			left[k] = tl[k] + (bl[k]-tl[k])*v
			right[k] = tr[k] + (br[k]-tr[k])*v
		}

		if left == right {
			p := paintFrom(keepAlpha(keep), left)
			p.span(row, x0, x1, p.a, keep)

			continue
		}

		if left[3] == 1 && right[3] == 1 {
			for px := x0; px < x1; px++ {
				u := scalar.Clamp((float32(px)+0.5-x)/w, 0, 1)

				row[px] = keepAlpha(keep) | packedRGB(
					left[0]+(right[0]-left[0])*u,
					left[1]+(right[1]-left[1])*u,
					left[2]+(right[2]-left[2])*u,
				)
			}

			continue
		}

		for px := x0; px < x1; px++ {
			u := scalar.Clamp((float32(px)+0.5-x)/w, 0, 1)

			var c [4]float32

			for k := range 4 {
				c[k] = left[k] + (right[k]-left[k])*u
			}

			putCov(&row[px], paintFrom(keepAlpha(keep), c), 1, keep)
		}
	}
}

// Cache one filtered rectangle before compositing, only for immutable image frames.
func (r *Raster) scaledPixels(img *Pixmap, m imageMapping, ga uint32, keep bool) ([]uint32, bool) {
	width, height := m.x1-m.x0, m.y1-m.y0
	if img.Key == (PixmapKey{}) || img.Stream != 0 || width > maxScratchBytes/4/height {
		return nil, false
	}

	if r.scaled == nil {
		r.scaled = &scaledImage{}
	}

	s := r.scaled
	if s.key == img.Key && s.mapping == m {
		for y := m.y0; y < m.y1; y++ {
			row := r.row(y)[m.x0:m.x1]
			start := (y - m.y0) * width

			for i, c := range s.pixels[start : start+width] {
				putImagePx(&row[i], c, ga, keep)
			}
		}

		return nil, true
	}

	n := width * height
	if cap(s.pixels) < n {
		s.pixels = make([]uint32, n)
	}

	s.key, s.mapping = img.Key, m
	s.pixels = s.pixels[:n]

	return s.pixels, false
}

func (r *Raster) imageKeep(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int, keep bool) {
	if !pixmapStorageOK(img) || !(alpha > 0) {
		return
	}

	x0, y0, x1, y1, ok := r.clipBox(x, y, x+w, y+h)
	if !ok {
		return
	}

	// the source rectangle, inside the image
	sx, sy := float32(0), float32(0)
	sw, sh := float32(img.W), float32(img.H)

	if src != nil {
		sx = scalar.Clamp(src[0], 0, float32(img.W))
		sy = scalar.Clamp(src[1], 0, float32(img.H))
		sw = scalar.Clamp(src[2], 0, float32(img.W)-sx)
		sh = scalar.Clamp(src[3], 0, float32(img.H)-sy)

		if !(sw > 0) || !(sh > 0) {
			return
		}
	}

	alpha = scalar.Clamp(alpha, 0, 1)

	ga := uint32(alpha*256 + 0.5)
	nearest := flags&ImageNearest != 0
	m := imageMapping{x, y, w, h, sx, sy, sw, sh, x0, y0, x1, y1}

	if img.Format != PixmapARGB {
		if (img.W|img.H)&1 != 0 {
			return // NV12 is even-sized
		}

		r.rasterNV12(img, m, ga, nearest, keep)

		return
	}

	// 1:1 on whole pixels: a copy with blending
	if m.aligned() {
		for py := y0; py < y1; py++ {
			row := r.row(py)

			off := (py-int(y)+int(sy))*img.W + int(sx) - int(x)
			for px := x0; px < x1; px++ {
				putImagePx(&row[px], img.PX[off+px], ga, keep)
			}
		}

		return
	}

	r.scaleARGB(img, m, ga, nearest, keep)
}

func (r *Raster) scaleARGB(img *Pixmap, m imageMapping, ga uint32, nearest, keep bool) {
	var pixels []uint32

	if !nearest {
		var drawn bool

		pixels, drawn = r.scaledPixels(img, m, ga, keep)

		if drawn {
			return
		}
	}

	ix0, iy0, ix1, iy1 := m.texelBounds(img)
	kx, ky := m.sw/m.w, m.sh/m.h

	for py := m.y0; py < m.y1; py++ {
		row := r.row(py)
		// texel space, centers at .5
		v := m.sy + (float32(py)+0.5-m.y)*ky
		if !nearest {
			v -= 0.5
		}

		ty := int(floorf(v))
		fy := uint32(0)

		if !nearest {
			fy = uint32((v - float32(ty)) * 256)
		}

		ta, tb := scalar.Clamp(ty, iy0, iy1), scalar.Clamp(ty+1, iy0, iy1)
		ra := img.PX[ta*img.W : ta*img.W+img.W]
		rb := img.PX[tb*img.W : tb*img.W+img.W]

		for px := m.x0; px < m.x1; px++ {
			u := m.sx + (float32(px)+0.5-m.x)*kx
			if !nearest {
				u -= 0.5
			}

			tx := int(floorf(u))

			var c uint32

			if nearest {
				c = ra[scalar.Clamp(tx, ix0, ix1)]
			} else {
				fx := uint32((u - float32(tx)) * 256)
				xa, xb := scalar.Clamp(tx, ix0, ix1), scalar.Clamp(tx+1, ix0, ix1)

				c = bilerp(ra[xa], ra[xb], rb[xa], rb[xb], fx, fy)
				if pixels != nil {
					pixels[(py-m.y0)*(m.x1-m.x0)+px-m.x0] = c
				}
			}

			putImagePx(&row[px], c, ga, keep)
		}
	}
}

// rasterNV12 draws a video frame: 1:1 per-pixel, or scaled with bilinear
// luma and bilinear chroma at half resolution (texel centers at .5).
func (r *Raster) rasterNV12(img *Pixmap, m imageMapping, ga uint32, nearest, keep bool) {
	coefficients := yuvCoefficients(img.Format)
	k := &coefficients

	iw := img.W
	uv := iw * img.H

	if m.aligned() {
		// 1:1: one luma sample and its chroma pair per pixel
		ox, oy := int(m.sx)-int(m.x), int(m.sy)-int(m.y)

		for py := m.y0; py < m.y1; py++ {
			row := r.row(py)
			ty := py + oy
			yOff := ty * iw
			uvOff := uv + (ty>>1)*iw

			if ga >= 256 {
				opaqueNV12(row, img, k, m.x0, m.x1, ox, yOff, uvOff, keep)

				continue
			}

			for px := m.x0; px < m.x1; px++ {
				tx := px + ox
				ci := uvOff + (tx & ^1)
				putImagePx(&row[px], yuvArgb(k, int(img.NV12[yOff+px+ox]),
					int(img.NV12[ci]), int(img.NV12[ci+1])), ga, keep)
			}
		}

		return
	}

	r.scaleNV12(img, k, m, ga, nearest, keep)
}

func (r *Raster) scaleNV12(img *Pixmap, k *[5]int, m imageMapping, ga uint32, nearest, keep bool) {
	iw := img.W
	uv := iw * img.H
	// scaled: texel coordinates in 16.16 fixed point, stepped per pixel
	ix0, iy0, ix1, iy1 := m.texelBounds(img)
	kx, ky := m.sw/m.w, m.sh/m.h

	bias := float32(0)
	if !nearest {
		bias = 0.5
	}

	du := int64(kx * 65536)
	ub := int64(bias * 65536)

	for py := m.y0; py < m.y1; py++ {
		row := r.row(py)
		v := m.sy + (float32(py)+0.5-m.y)*ky
		vy, vc := v-bias, v*0.5-0.5
		ty, tc := int(floorf(vy)), int(floorf(vc))
		fy := 0

		if !nearest {
			fy = int((vy - float32(ty)) * 256)
		}

		fcy := int((vc - float32(tc)) * 256)
		ya := img.NV12[scalar.Clamp(ty, iy0, iy1)*iw : scalar.Clamp(ty, iy0, iy1)*iw+iw]
		yb := img.NV12[scalar.Clamp(ty+1, iy0, iy1)*iw : scalar.Clamp(ty+1, iy0, iy1)*iw+iw]
		caRow := scalar.Clamp(tc, iy0>>1, iy1>>1) * iw
		cbRow := scalar.Clamp(tc+1, iy0>>1, iy1>>1) * iw
		ca := img.NV12[uv+caRow : uv+caRow+iw]
		cb := img.NV12[uv+cbRow : uv+cbRow+iw]

		u := int64((m.sx + (float32(m.x0)+0.5-m.x)*kx) * 65536)
		line := nv12Scanline{ya, yb, ca, cb, fy, fcy, ix0, ix1}
		line.blend(row[m.x0:m.x1], k, u, du, ub, ga, keep)
	}
}

// meshTriangle fills one triangle: pixel centers inside (top-left rule),
// clipped to [cx0, cx1) x [cy0, cy1).
func (r *Raster) meshTriangle(va, vb, vc *MeshVertex, ox, oy float32,
	t *Texture, nearest bool, cx0, cy0, cx1, cy1 int, keep bool,
) {
	X := [3]int64{meshFx(va.X + ox), meshFx(vb.X + ox), meshFx(vc.X + ox)}
	Y := [3]int64{meshFx(va.Y + oy), meshFx(vb.Y + oy), meshFx(vc.Y + oy)}
	v := [3]*MeshVertex{va, vb, vc}
	area := (X[1]-X[0])*(Y[2]-Y[0]) - (Y[1]-Y[0])*(X[2]-X[0])

	if area == 0 {
		return
	}

	if area < 0 { // make it clockwise on screen (positive area, y down)
		X[1], X[2] = X[2], X[1]
		Y[1], Y[2] = Y[2], Y[1]
		v[1], v[2] = v[2], v[1]
		area = -area
	}

	x0, x1 := meshBounds(X, cx0, cx1)
	y0, y1 := meshBounds(Y, cy0, cy1)

	if x0 >= x1 || y0 >= y1 {
		return
	}

	A, B, E0, bias := meshEdges(X, Y, x0, y0)

	col := [3][4]float32{colUnpack(v[0].Col), colUnpack(v[1].Col), colUnpack(v[2].Col)}

	flatCol := v[0].Col == v[1].Col && v[1].Col == v[2].Col
	flatUV := t == nil || (v[0].U == v[1].U && v[1].U == v[2].U &&
		v[0].V == v[1].V && v[1].V == v[2].V)
	inv := 1 / float64(area)
	tflat, flat := meshFlatColor(v[0], t, flatUV, nearest, col[0])
	flatAll := flatCol && flatUV

	if flatAll && !(flat[3] > 0) {
		return
	}

	for py := y0; py < y1; py++ {
		e0 := E0[0] + B[0]*int64(py-y0)
		e1 := E0[1] + B[1]*int64(py-y0)
		e2 := E0[2] + B[2]*int64(py-y0)
		row := r.row(py)

		for px := x0; px < x1; px, e0, e1, e2 = px+1, e0+A[0], e1+A[1], e2+A[2] {
			if e0+bias[0] < 0 || e1+bias[1] < 0 || e2+bias[2] < 0 {
				continue
			}

			if flatAll {
				putStraight(keep, &row[px], &flat)

				continue
			}

			// barycentric weights of vertices 0, 1, 2
			c := meshColor(v, col, t, tflat, nearest, flatCol, flatUV, e0, e1, inv)
			putStraight(keep, &row[px], &c)
		}
	}
}

func (r *Raster) meshClip(clip *[4]float32, ox, oy float32) (cx0, cy0, cx1, cy1 int) {
	cx0, cy0, cx1, cy1 = r.cx0, r.cy0, r.cx1, r.cy1

	if clip != nil { // Truncate scissor bounds to whole pixels.
		fx0 := scalar.Clamp(clip[0]+ox, -1e6, 1e6)
		fy0 := scalar.Clamp(clip[1]+oy, -1e6, 1e6)
		fx1 := scalar.Clamp(clip[2]+ox, -1e6, 1e6)
		fy1 := scalar.Clamp(clip[3]+oy, -1e6, 1e6)

		cx0 = max(int(fx0), cx0)
		cy0 = max(int(fy0), cy0)
		cx1 = min(int(fx1), cx1)
		cy1 = min(int(fy1), cy1)
	}

	return cx0, cy0, cx1, cy1
}

// clipEmpty reports a clip that cannot draw; the sink has no empty-scissor
// representation (w/h <= 0 means "no clip"), so emission must skip.
func (r *Raster) clipEmpty() bool {
	return r.cx0 >= r.cx1 || r.cy0 >= r.cy1
}

// endSinkFrame closes the frame the sink saw begun in BeginFrame.
func (r *Raster) endSinkFrame() error {
	s := r.stream
	if s.peak < cap(s.spare.col)/4 {
		s.spare = streamBatch{}
	}

	s.peak = 0

	return r.sink.EndFrame()
}

// emitClip reports whether the same sink remains attached after the scissor callback.
func (r *Raster) emitClip() bool {
	if r.sink == nil {
		return false
	}

	c := [4]int{r.cx0, r.cy0, r.cx1 - r.cx0, r.cy1 - r.cy0}
	if c[0] == 0 && c[1] == 0 && c[2] == r.w && c[3] == r.h {
		c = [4]int{}
	}

	if r.stream.valid && r.stream.rect == c {
		return true
	}

	return r.setSinkScissor(c)
}

func (r *Raster) setSinkScissor(c [4]int) bool {
	state := r.stream

	state.rect, state.valid = c, true
	r.sink.Scissor(c[0], c[1], c[2], c[3])

	return r.stream == state
}

func (r *Raster) geometryCache() *GeometryCache {
	if r.geometry == nil {
		r.geometry = new(GeometryCache)
	}

	return r.geometry
}

func (r *Raster) takeBatch() streamBatch {
	if r.stream == nil {
		return streamBatch{}
	}

	b := r.stream.spare

	r.stream.spare = streamBatch{}

	return b
}

func (r *Raster) emitBatch(b *streamBatch) {
	if len(b.co) < 3 || r.clipEmpty() || !r.emitClip() {
		return
	}

	r.emitRawBatch(b)
}

func (r *Raster) emitRawBatch(b *streamBatch) {
	if len(b.co) < 3 || r.sink == nil {
		return
	}

	state := r.stream
	f := sinkFunc(r.sink)
	borrow := f != nil && f.BorrowTriangles

	r.sink.Triangles(b.co, b.col)

	if borrow && int64(cap(b.co))*8+int64(cap(b.col))*16 <= maxScratchBytes {
		state.peak = max(state.peak, len(b.col))
		state.spare = streamBatch{co: b.co[:0], col: b.col[:0]}
	}
}

func (r *Raster) streamWidget(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32,
) {
	if w <= 0 || h <= 0 {
		return
	}

	hw, hh := w*0.5, h*0.5
	rad := scalar.Clamp(radius, 0, min(hw, hh))
	ow := float32(0)

	if outline != nil {
		ow = max(outlineWidth, 0)
	}

	hasEmboss := emboss != nil && emboss[3] > 0
	emb := float32(1)

	if hasEmboss {
		emb = 2
	}

	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+emb); !ok {
		return
	}

	top, bot := widgetInnerColors(innerTop, innerBottom)
	arcs := r.geometryCache().corners(arcSegs(rad))
	outer := roundedPath(x, y, w, h, rad, corners, arcs)
	center := vec2{x + hw, y + hh}

	if hasEmboss {
		b := r.takeBatch()
		b.fringe(outer, y+hh, 1, *emboss)
		r.emitBatch(&b)
	}

	if top != nil {
		r.streamWidgetFill(outer, center, top, bot, y, h)
	}

	if outline != nil && outline[3] > 0 && ow > 0 {
		if w-2*ow > 0 && h-2*ow > 0 {
			inner := roundedPath(x+ow, y+ow, w-2*ow, h-2*ow, rad-ow, corners, arcs)
			b := r.takeBatch()
			b.ribbon(outer, inner, *outline)
			r.emitBatch(&b)
		} else {
			// The band covers the whole shape.
			b := r.takeBatch()
			b.fan(outer, center, *outline, nil)
			r.emitBatch(&b)
		}
	}
}

func (r *Raster) streamWidgetFill(outer []vec2, center vec2, top, bot *[4]float32, y, h float32) {
	cols := make([][4]float32, len(outer))

	gradient := bot != nil && *top != *bot
	for i, p := range outer {
		if gradient {
			t := scalar.Clamp((p[1]-y)/h, 0, 1)

			cols[i] = lerp4(*top, *bot, t)
		} else {
			cols[i] = *top
		}
	}

	cc := cols[0]
	if gradient {
		cc = lerp4(*top, *bot, scalar.Clamp((center[1]-y)/h, 0, 1))
	}

	b := r.takeBatch()
	b.fan(outer, center, cc, cols)
	r.emitBatch(&b)
}

func (r *Raster) streamWidgetBase(p *WidgetBase) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	if w <= 0 || h <= 0 {
		return
	}

	px1 := p.pixelSize()
	hw, hh := w*0.5, h*0.5
	rad := scalar.Clamp(p.Rad, 0, min(hw, hh))
	hwi, hhi := hw-px1, hh-px1
	radi := scalar.Clamp(p.Radi, 0, max(0, min(hwi, hhi)))

	hasInner := p.Inner1[3] > 0 || p.Inner2[3] > 0 || p.AlphaChecker
	hasOutline := p.Outline[3] > 0
	hasEmboss := p.Emboss[3] > 0

	if !hasInner && !hasOutline && !hasEmboss {
		return
	}

	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+px1+1); !ok {
		return
	}

	if hasInner && r.emitRoundedRect(*p, rad, radi, px1) {
		return
	}

	arcs := r.geometryCache().corners(arcSegs(max(rad, radi)))
	outer := roundedPath(x, y, w, h, rad, p.Corners, arcs)
	inner := roundedPath(x+px1, y+px1, w-2*px1, h-2*px1, radi, p.Corners, arcs)

	if hasInner && (w-2*px1 <= 0 || h-2*px1 <= 0) {
		hasInner = false
	}

	if hasEmboss {
		b := r.takeBatch()
		b.fringe(outer, y+hh, px1, p.Emboss)
		r.emitBatch(&b)
	}

	if hasInner {
		// CPU order: the checker (or plain background), then the inner
		// color, then the outline ribbon.
		if p.AlphaChecker {
			r.streamChecker(p, inner, px1, radi)
		}

		r.streamBaseFill(p, inner, px1)
	}

	if hasOutline && px1 > 0 {
		if w-2*px1 > 0 && h-2*px1 > 0 {
			b := r.takeBatch()
			b.ribbon(outer, inner, p.Outline)
			r.emitBatch(&b)
		} else {
			b := r.takeBatch()
			b.fan(outer, vec2{x + hw, y + hh}, p.Outline, nil)
			r.emitBatch(&b)
		}
	}
}

func (r *Raster) streamChecker(p *WidgetBase, inner []vec2, px1, radi float32) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	hw, hh := w*0.5, h*0.5
	hwi, hhi := hw-px1, hh-px1
	mean := lerp4(colorfield.Checker(false), colorfield.Checker(true), 0.5)
	base := r.takeBatch()
	base.fan(inner, vec2{x + hw, y + hh}, mean, nil)
	r.emitBatch(&base)

	iw, ih := w-2*px1, h-2*px1
	ix, iy := x+px1, y+px1
	cx0, cy0, cx1, cy1, ok := r.clipBox(ix, iy, ix+iw, iy+ih)

	if !ok {
		return
	}

	x0 := ix + max(0, floorf(float32(cx0)-ix))
	y0 := iy + max(0, floorf(float32(cy0)-iy))
	x1, y1 := ix+ceilf(float32(cx1)-ix), iy+ceilf(float32(cy1)-iy)
	box := roundedBox{x + hw, y + hh, hwi, hhi, radi, p.Corners}
	cells := r.takeBatch()

	for sy := y0; sy < y1; {
		row, bottom := checkerSpan(sy, y, y1)
		for sx := x0; sx < x1; {
			col, right := checkerSpan(sx, x, x1)
			cells.checkerCell(box, sx, sy, right, bottom, colorfield.Checker((row+col)&1 != 0))

			sx = right
		}

		sy = bottom
	}

	r.emitBatch(&cells)
}

func (r *Raster) streamBaseFill(p *WidgetBase, inner []vec2, px1 float32) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	cc := p.Inner1
	ctr := vec2{x + w*0.5, y + h*0.5}

	var cols [][4]float32

	if p.Inner1 != p.Inner2 {
		cols = make([][4]float32, len(inner))

		shade := func(q vec2) [4]float32 {
			var t float32

			if p.ShadeHorizontal {
				t = scalar.Clamp((q[0]-(x+px1))/max(1, w-2*px1), 0, 1)
			} else {
				t = scalar.Clamp((q[1]-(y+px1))/max(1, h-2*px1), 0, 1)
			}

			return lerp4(p.Inner1, p.Inner2, t)
		}

		cc = shade(ctr)
		for i, q := range inner {
			cols[i] = shade(q)
		}
	}

	if cc[3] > 0 {
		b := r.takeBatch()
		b.fan(inner, ctr, cc, cols)
		r.emitBatch(&b)
	}
}

func (r *Raster) streamGradient(x, y, w, h float32, tl, tr, br, bl [4]float32) {
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	b := r.takeBatch()
	// Constant opacity makes a one-axis ramp linear even after premultiplication.
	horizontal := tl == bl && tr == br
	vertical := tl == tr && bl == br
	linear := tl[3] == br[3] && (horizontal || vertical)

	if linear && normalizedColor(tl) && normalizedColor(br) {
		b.tri(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, tl, tr, br)
		b.tri(vec2{x, y}, vec2{x + w, y + h}, vec2{x, y + h}, tl, br, bl)
		r.emitBatch(&b)

		return
	}

	const grid = 8

	at := func(i, j int) vec2 {
		return vec2{x + w*float32(i)/grid, y + h*float32(j)/grid}
	}

	col := func(i, j int) [4]float32 {
		p := at(i, j)

		return gradColor(x, y, w, h, tl, tr, br, bl, p[0], p[1])
	}
	for j := range grid {
		for i := range grid {
			p00, p10 := at(i, j), at(i+1, j)
			p11, p01 := at(i+1, j+1), at(i, j+1)
			c00, c10, c11, c01 := col(i, j), col(i+1, j), col(i+1, j+1), col(i, j+1)
			b.tri(p00, p10, p11, c00, c10, c11)
			b.tri(p00, p11, p01, c00, c11, c01)
		}
	}

	r.emitBatch(&b)
}

func (r *Raster) streamHSVCircle(cx, cy, radius, value float32) {
	if radius <= 0 {
		return
	}

	if _, _, _, _, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1); !ok {
		return
	}

	n := circleSegs(radius, radius)
	at := func(px, py float32) [4]float32 {
		dx, dy := px-cx, py-cy
		dist := sqrtf(dx*dx + dy*dy)

		return wheelColor(dx, dy, dist/radius, value)
	}
	// Hue stays constant along each radius while saturation varies linearly.
	const rings = 6

	prev := ellipsePath(cx, cy, 0, 0, n)
	b := r.takeBatch()

	for k := 1; k <= rings; k++ {
		f := float32(k) / rings

		path := ellipsePath(cx, cy, radius*f, radius*f, n)
		for i := range n {
			j := (i + 1) % n
			c00, c10 := at(prev[i][0], prev[i][1]), at(prev[j][0], prev[j][1])
			c11, c01 := at(path[j][0], path[j][1]), at(path[i][0], path[i][1])
			b.tri(prev[i], prev[j], path[j], c00, c10, c11)
			b.tri(prev[i], path[j], path[i], c00, c11, c01)
		}

		prev = path
	}

	r.emitBatch(&b)
}

func (r *Raster) streamFillRect(x, y, w, h float32, rgba [4]float32) {
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	if !(rgba[3] > 0) {
		return
	}

	b := r.takeBatch()
	b.quad(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, vec2{x, y + h}, rgba)
	r.emitBatch(&b)
}

func (r *Raster) emitRoundedRect(p WidgetBase, rad, radi, inset float32) bool {
	f := sinkFunc(r.sink)
	if f == nil || f.RoundedRectFunc == nil || p.AlphaChecker {
		return false
	}

	// Beyond 2^16 a float32 step exceeds one 8-bit coverage level at a box edge.
	if max(absf(p.Rect[0]), absf(p.Rect[1]), p.Rect[2], p.Rect[3], inset) >= 1<<16 {
		return false
	}

	draw := f.RoundedRectFunc

	if r.emitClip() {
		p.Rad, p.Radi, p.Pixelsize = rad, radi, inset
		draw(p)
	}

	return true
}

func (r *Raster) streamRoundRect(x, y, w, h, radius float32, rgba [4]float32) {
	if w <= 0 || h <= 0 {
		return
	}

	rad := min(radius, min(w, h)*0.5)
	if rad <= 0.25 {
		r.streamFillRect(x, y, w, h, rgba)

		return
	}

	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	if !(rgba[3] > 0) {
		return
	}

	box := WidgetBase{Rect: [4]float32{x, y, w, h}, Corners: CornerAll, Inner1: rgba, Inner2: rgba}
	if r.emitRoundedRect(box, rad, rad, 0) {
		return
	}

	path := roundedPath(x, y, w, h, rad, CornerAll, r.geometryCache().corners(arcSegs(rad)))
	b := r.takeBatch()
	b.fan(path, vec2{x + w*0.5, y + h*0.5}, rgba, nil)
	r.emitBatch(&b)
}

func (r *Raster) streamCircle(cx, cy, radius, lineWidth float32, rgba [4]float32) {
	if radius <= 0 {
		return
	}

	ext := radius + max(lineWidth, 0) + 1
	if _, _, _, _, ok := r.clipBox(cx-ext, cy-ext, cx+ext, cy+ext); !ok {
		return
	}

	if !(rgba[3] > 0) {
		return
	}

	segs := circleSegs(radius, radius)
	b := r.takeBatch()

	if lineWidth > 0 {
		half := lineWidth * 0.5
		ro, ri := radius+half, max(radius-half, 0)
		no := curveSegs(ro, 2*math.Pi, 6, 16)
		outer := ellipsePath(cx, cy, ro, ro, no)
		inner := ellipsePath(cx, cy, ri, ri, no)
		b.ribbon(outer, inner, rgba)
	} else {
		b.fan(ellipsePath(cx, cy, radius, radius, segs), vec2{cx, cy}, rgba, nil)
	}

	r.emitBatch(&b)
}

func (r *Raster) streamEllipse(cx, cy, rx, ry, lineWidth float32, rgba [4]float32) {
	rx, ry = absf(rx), absf(ry)
	if rx <= 0 || ry <= 0 {
		return
	}

	if absf(rx-ry) < 1e-3 {
		r.streamCircle(cx, cy, rx, lineWidth, rgba)

		return
	}

	ext := max(lineWidth, 0) + 1
	if _, _, _, _, ok := r.clipBox(cx-rx-ext, cy-ry-ext, cx+rx+ext, cy+ry+ext); !ok {
		return
	}

	if !(rgba[3] > 0) {
		return
	}

	b := r.takeBatch()

	if lineWidth > 0 {
		half := lineWidth * 0.5
		no := circleSegs(rx, ry)
		outer, inner := ellipseRing(cx, cy, rx, ry, half, no)
		b.ribbon(outer, inner, rgba)
	} else {
		b.fan(ellipsePath(cx, cy, rx, ry, circleSegs(rx, ry)), vec2{cx, cy}, rgba, nil)
	}

	r.emitBatch(&b)
}

// streamLine emits axis-aligned quads, one-pixel diagonal lines or capsule fans for thicker diagonals.
func (r *Raster) streamLine(x1, y1, x2, y2, width float32, rgba [4]float32) {
	if width <= 0 {
		width = 1
	}

	if y1 == y2 {
		xa, xb := min(x1, x2), max(x1, x2)
		r.streamFillRect(xa, y1-(width-1)*0.5, max(xb-xa, 1), width, rgba)

		return
	}

	if x1 == x2 {
		ya, yb := min(y1, y2), max(y1, y2)
		r.streamFillRect(x1-(width-1)*0.5, ya, width, max(yb-ya, 1), rgba)

		return
	}

	ax, ay, bx, by := x1+0.5, y1+0.5, x2+0.5, y2+0.5
	hw := width * 0.5

	_, _, _, _, ok := r.clipBox(
		min(ax, bx)-hw-1, min(ay, by)-hw-1,
		max(ax, bx)+hw+1, max(ay, by)+hw+1)
	if !ok {
		return
	}

	if !(rgba[3] > 0) {
		return
	}

	if width <= 1 {
		if !r.emitClip() {
			return
		}

		r.sink.Lines([][2]float32{{ax, ay}, {bx, by}},
			[][4]float32{rgba, rgba})

		return
	}

	segs := curveSegs(hw, 2*math.Pi, 24, 16)
	nx, ny := lineNormal(ax, ay, bx, by)
	b := r.takeBatch()
	b.lineCap(ax, ay, hw, segs, rgba)
	b.lineCap(bx, by, hw, segs, rgba)
	b.quad(vec2{ax + nx*hw, ay + ny*hw}, vec2{bx + nx*hw, by + ny*hw},
		vec2{bx - nx*hw, by - ny*hw}, vec2{ax - nx*hw, ay - ny*hw}, rgba)
	r.emitBatch(&b)
}

func (r *Raster) streamImage(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if img == nil || img.W <= 0 || img.H <= 0 || !(alpha > 0) {
		return
	}

	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}

	if !r.emitClip() {
		return
	}

	if f := sinkFunc(r.sink); f == nil || f.ImageFunc != nil {
		r.sink.Image(x, y, w, h, img, src, alpha, flags)

		return
	}

	if !pixmapStorageOK(img) {
		return // the CPU draws nothing from short storage
	}

	c, ok := fallbackColor(img, src)
	if !ok {
		return
	}

	c[3] = scalar.Clamp(c[3]*alpha, 0, 1)
	if c[3] <= 0 {
		return
	}

	b := r.takeBatch()
	b.quad(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, vec2{x, y + h}, c)
	r.emitBatch(&b)
}

func (r *Raster) streamMesh(vtx []MeshVertex, idx []uint16, tex *Texture, flags int, clip *[4]float32, ox, oy float32) {
	r.streamMeshIdx(vtx, len(idx), func(i int) uint32 { return uint32(idx[i]) }, tex, flags, clip, ox, oy)
}

func (r *Raster) streamMesh32(
	vtx []MeshVertex,
	idx []uint32,
	tex *Texture,
	flags int,
	clip *[4]float32,
	ox, oy float32,
) {
	r.streamMeshIdx(vtx, len(idx), func(i int) uint32 { return idx[i] }, tex, flags, clip, ox, oy)
}

// streamMeshIdx emits a mesh through the sink: the textured path uses the
// Mesh extension (texture, UVs, flags), untextured meshes keep the plain
// triangle list.
func (r *Raster) streamMeshIdx(vtx []MeshVertex, n int, at func(int) uint32,
	tex *Texture, flags int, clip *[4]float32, ox, oy float32,
) {
	if len(vtx) == 0 || n < 3 || r.sink == nil {
		return
	}

	t := meshTex(tex)
	f := sinkFunc(r.sink)
	textured := t != nil && (f == nil || f.MeshFunc != nil)
	cx0, cy0, cx1, cy1 := r.meshClip(clip, ox, oy)

	if cx0 >= cx1 || cy0 >= cy1 {
		return
	}

	state := r.stream
	if clip != nil {
		if !r.setSinkScissor([4]int{cx0, cy0, cx1 - cx0, cy1 - cy0}) {
			return
		}
	} else if !r.emitClip() {
		return
	}

	if textured {
		ids := meshIndices(uint64(len(vtx)), n, at)
		if len(ids) >= 3 {
			r.sink.Mesh(vtx, ids, tex, flags, ox, oy)
		}
	} else {
		b := r.takeBatch()

		for i := 0; i+2 < n; i += 3 {
			a, c, d := at(i), at(i+1), at(i+2)
			if uint64(max(a, c, d)) >= uint64(len(vtx)) {
				continue
			}

			va, vc, vd := vtx[a], vtx[c], vtx[d]
			b.tri(vec2{va.X + ox, va.Y + oy}, vec2{vc.X + ox, vc.Y + oy},
				vec2{vd.X + ox, vd.Y + oy}, colUnpack(va.Col), colUnpack(vc.Col), colUnpack(vd.Col))
		}

		// raw: the per-mesh box scissor set above must survive emitClip
		r.emitRawBatch(&b)
	}

	if clip != nil && r.stream == state {
		r.stream.valid = false
		r.emitClip()
	}
}

func (r *Raster) streamText(x, y float32, s string, size float32, rgba [4]float32) {
	if r.sink == nil || !(rgba[3] > 0) || r.clipEmpty() {
		return
	}

	if r.emitClip() {
		r.sink.Text(x, y, s, size, rgba)
	}
}

func (r *Raster) streamPolygon(pts [][2]float32, rgba [4]float32) {
	if len(pts) < 3 || !(rgba[3] > 0) {
		return
	}

	minx, maxx := pts[0][0], pts[0][0]

	miny, maxy := pts[0][1], pts[0][1]
	for _, p := range pts[1:] {
		minx, maxx = min(minx, p[0]), max(maxx, p[0])
		miny, maxy = min(miny, p[1]), max(maxy, p[1])
	}

	if _, _, _, _, ok := r.clipBox(minx, miny, maxx, maxy); !ok {
		return
	}

	b := r.takeBatch()

	evenOddTris(pts, func(a, c, d vec2) { b.tri(a, c, d, rgba, rgba, rgba) })
	r.emitBatch(&b)
}

func (r *Raster) streamTriangles(co [][2]float32, col [][4]float32) {
	if r.sink == nil || r.clipEmpty() {
		return
	}

	n := min(len(co), len(col))
	if n < 3 {
		return
	}

	if r.emitClip() {
		r.sink.Triangles(co[:n], col[:n])
	}
}

func (r *Raster) streamPoints(co [][2]float32, col [][4]float32, size float32) {
	if r.sink == nil || len(co) == 0 || len(col) < len(co) ||
		r.clipEmpty() {
		return
	}

	if r.emitClip() {
		r.sink.Points(co, col, size)
	}
}

// streamShadowCells emits one quad per covered pixel to preserve the exact falloff and box mask.
func (r *Raster) streamShadowCells(bbox [4]float32, rgba [4]float32,
	alphaAt func(px, py float32) float32,
) {
	x0, y0, x1, y1, ok := r.clipBox(bbox[0], bbox[1], bbox[0]+bbox[2], bbox[1]+bbox[3])
	if !ok {
		return
	}

	b := r.takeBatch()

	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			a := alphaAt(float32(px)+0.5, float32(py)+0.5)
			if !(a > 0) {
				continue
			}

			c := rgba

			c[3] = rgba[3] * a

			if !(c[3] > 0) {
				continue
			}

			b.quad(vec2{float32(px), float32(py)}, vec2{float32(px + 1), float32(py)},
				vec2{float32(px + 1), float32(py + 1)}, vec2{float32(px), float32(py + 1)}, c)
		}
	}

	r.emitBatch(&b)
}

func (r *Raster) streamShadow(x, y, w, h, radius, size, alpha float32) {
	if size <= 0 || alpha <= 0 {
		return
	}

	shape := [4]float32{x, y + size*0.25, w, h}
	box := [4]float32{x, y, w, h}
	hw, hh := w*0.5, h*0.5
	rad := scalar.Clamp(radius, 0, min(hw, hh))
	cx, cy := x+hw, y+size*0.25+hh
	reach := size + 1
	bbox := [4]float32{x - reach, shape[1] - reach, w + 2*reach, h + 2*reach}
	r.streamShadowCells(bbox, [4]float32{0, 0, 0, alpha}, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, radius)
		if !ok {
			return 0
		}

		d := sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll)
		if d >= size {
			return 0
		}

		t := 1 - scalar.Clamp(d/size, 0, 1)

		return t * t * (3 - 2*t) * mask
	})
}

func (r *Raster) streamBoxShadow(shape [4]float32, radius, sigma float32, rgba [4]float32,
	box [4]float32, boxRadius float32,
) {
	sigma = max(sigma, 0)

	if shape[2] <= 0 || shape[3] <= 0 || rgba[3] <= 0 {
		return
	}

	reach := 3*sigma + 1
	bbox := [4]float32{
		shape[0] - reach, shape[1] - reach,
		shape[2] + 2*reach, shape[3] + 2*reach,
	}
	hw, hh := shape[2]*0.5, shape[3]*0.5
	cx, cy := shape[0]+hw, shape[1]+hh
	rad := scalar.Clamp(radius, 0, min(hw, hh))

	r.streamShadowCells(bbox, rgba, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, boxRadius)
		if !ok {
			return 0
		}

		if sigma < 0.25 {
			return scalar.Clamp(0.5-sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll), 0, 1) * mask
		}

		return shadowGauss(px-cx, py-cy, hw, hh, rad, sigma) * mask
	})
}

func (r *Raster) streamSphere(cx, cy, radius float32, light [3]float32, rgba [4]float32) {
	if radius <= 0 || rgba[3] <= 0 {
		return
	}

	bounds := *r
	bounds.resetClip()

	x0, y0, x1, y1, ok := bounds.clipBox(cx-radius, cy-radius, cx+radius, cy+radius)
	if !ok || x1 <= r.cx0 || y1 <= r.cy0 {
		return
	}

	// Skip whole tiles without moving the subdivision grid on partial redraws.
	x0 += max(0, r.cx0-x0) / sphereSide * sphereSide
	y0 += max(0, r.cy0-y0) / sphereSide * sphereSide

	lighting := newSphereLighting(light, rgba)
	b := r.takeBatch()

	var tile sphereTile

	for y := y0; y < min(y1, r.cy1); y += sphereSide {
		for x := x0; x < min(x1, r.cx1); x += sphereSide {
			tile.x, tile.y = x, y

			tile.w, tile.h = min(sphereSide, x1-x), min(sphereSide, y1-y)
			tile.fill(&lighting, cx, cy, radius)
			tile.emit(&b, 0, 0, sphereSide)
		}
	}

	r.emitBatch(&b)
}

func (r *Raster) drawContextualLCD(x, y float32, run *text.Run, rgba [4]float32, ink uint32) bool {
	if run.LCDMask() == nil || run.ColorPixels(ink) != nil {
		return false
	}

	var draw func(float32, float32, *text.Run, [4]float32)

	switch s := r.sink.(type) {
	case nil:
		r.drawTextRunKeep(x, y, run, rgba, false)

		return true
	case *CommandBuffer:
		draw = s.lcdText
	case *FuncSink:
		draw = s.lcdTextFunc
	}

	if draw == nil {
		return false
	}

	if rgba[3] > 0 && !r.clipEmpty() && r.emitClip() {
		draw(x, y, run, rgba)
	}

	return true
}

func (r *Raster) textFlags(flags int) int {
	if r.alpha != 0 {
		return flags &^ int(TextLCD)
	}

	return flags
}

func (r *Raster) drawTextRunKeep(x, y float32, run *text.Run, rgba [4]float32, keep bool) {
	p := paintFrom(keepAlpha(keep), rgba)
	mask, mw, mh, ox, oy, ok := run.Mask()

	if !ok || p.a <= 0 || p.a > 256 {
		return
	}

	lcd := run.LCDMask()
	alpha := uint32(p.a)
	dx := int(floorf(x+0.5)) - ox
	dy := int(floorf(y+0.5)) - oy
	x0, x1 := scalar.Clamp(dx, r.cx0, r.cx1), scalar.Clamp(dx+mw, r.cx0, r.cx1)

	y0, y1 := scalar.Clamp(dy, r.cy0, r.cy1), scalar.Clamp(dy+mh, r.cy0, r.cy1)
	for py := y0; py < y1; py++ {
		row := r.row(py)

		midx := (py-dy)*mw - dx

		for px := x0; px < x1; px++ {
			if lcd != nil {
				i := 4 * (midx + px)

				row[px] = blendLCD(row[px], p.rgb, alpha, lcd[i:i+4])

				continue
			}

			cov := uint32(mask[midx+px])
			if cov == 0 {
				continue
			}

			fac := alpha * (cov + (cov >> 7)) >> 8
			if fac >= 256 {
				row[px] = p.rgb
			} else if fac > 0 {
				row[px] = blend(row[px], p.rgb, fac, keep)
			}
		}
	}
}

func (d *disc) sample(dx, dy float32, lighting *sphereLighting) (paint, float32) {
	if d.sphere {
		nx, ny := dx/d.radius, -dy/d.radius
		d2 := nx*nx + ny*ny
		cov := scalar.Clamp((1-sqrtf(d2))*d.radius+0.5, 0, 1)

		if cov <= 0 {
			return paint{}, 0
		}

		return paintFrom(0, lighting.shade(nx, ny, d2)), cov
	}

	dist := sqrtf(dx*dx + dy*dy)
	cov := scalar.Clamp(d.radius-dist+0.5, 0, 1)

	if cov <= 0 {
		return paint{}, 0
	}

	return paintFrom(0, wheelColor(dx, dy, dist/d.radius, d.value)), cov
}
