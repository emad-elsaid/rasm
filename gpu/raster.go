// Package gpu is BUI's software raster: a complete frame renderer with
// damage tracking, the role Blender's GPU module plays.
// Faithful port of upstream gpu/intern/gpu_raster.c (core primitives).
// Pixel layout: uint32 0x00RRGGBB, top-down rows, stride == width.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"image"
	"math"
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

	damage [][4]int

	// 0xFF000000 keeps alpha (premultiplied 0xAARRGGBB), else the alpha byte stays 0.
	alpha uint32
}

// paint is a color packed for the frame's alpha mode.
type paint struct {
	rgb uint32 // 0x00RRGGBB, or 0xFFRRGGBB in a raster that keeps alpha
	a   int    // 0..256
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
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

func absf(a float32) float32 { return float32(math.Abs(float64(a))) }

func sqrtf(a float32) float32 { return float32(math.Sqrt(float64(a))) }

func floorf(a float32) float32 { return float32(math.Floor(float64(a))) }

func ceilf(a float32) float32 { return float32(math.Ceil(float64(a))) }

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
}

// Width returns the frame width in pixels.
func (r *Raster) Width() int { return r.w }

// Height returns the frame height in pixels.
func (r *Raster) Height() int { return r.h }

// Pixels returns the current frame: 0x00RRGGBB (0xAARRGGBB premultiplied
// when SetAlpha is on), top-down, stride Width.
func (r *Raster) Pixels() []uint32 { return r.pix[:r.w*r.h] }

// Image returns the current frame as an NRGBA image: opaque in the
// default mode, unpremultiplied straight alpha when SetAlpha is on.
func (r *Raster) Image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, r.w, r.h))
	for y := 0; y < r.h; y++ {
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
func (r *Raster) Invalidate() { r.fullDamage = true }

// Damage returns the {x, y, w, h} rects that changed in the last EndFrame.
func (r *Raster) Damage() [][4]int { return r.damage }

// SetAlpha makes the frame premultiplied 0xAARRGGBB, transparent where Clear
// cleared it; off (the default) keeps the frame opaque 0x00RRGGBB.
func (r *Raster) SetAlpha(on bool) {
	if on {
		r.alpha = 0xFF000000
	} else {
		r.alpha = 0
	}
	r.fullDamage = true
}

// Alpha reports whether the frame keeps its alpha byte.
func (r *Raster) Alpha() bool { return r.alpha != 0 }

// Clear sets a rect to transparent (0), within the clip.
func (r *Raster) Clear(x, y, w, h int) {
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
		return
	}
	r.cx0 = clampi(x, 0, r.w)
	r.cy0 = clampi(y, 0, r.h)
	r.cx1 = clampi(x+w, 0, r.w)
	r.cy1 = clampi(y+h, 0, r.h)
}

// View narrows dst to a band of r sharing its pixels: drawing only touches
// pix inside the clip. Views over disjoint rectangles may be drawn in
// parallel; they never run frames, damage or present.
func (r *Raster) View(dst *Raster, x0, y0, x1, y1 int) {
	*dst = *r
	dst.cx0 = clampi(max(x0, r.cx0), 0, r.w)
	dst.cy0 = clampi(max(y0, r.cy0), 0, r.h)
	dst.cx1 = clampi(min(x1, r.cx1), dst.cx0, r.w)
	dst.cy1 = clampi(min(y1, r.cy1), dst.cy0, r.h)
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

// EndFrame computes the damage list against the previous frame.
func (r *Raster) EndFrame() {
	r.damage = r.damage[:0]
	total := r.w * r.h
	if r.fullDamage {
		r.damagePush(0, 0, r.w, r.h)
		copy(r.prev[:total], r.pix[:total])
		r.fullDamage = false
		return
	}
	for ty := 0; ty < r.h; ty += tileH {
		th := tileH
		if ty+tileH > r.h {
			th = r.h - ty
		}
		runX := -1
		// one step past the last tile acts as a sentinel that closes a run
		// touching the right edge, for any width.
		for tx := 0; tx < r.w+tileW; tx += tileW {
			dirty := false
			if tx < r.w {
				tw := tileW
				if tx+tileW > r.w {
					tw = r.w - tx
				}
				for y := ty; y < ty+th; y++ {
					o := y*r.w + tx
					if !rowEqual(r.pix[o:o+tw], r.prev[o:o+tw]) {
						dirty = true
						break
					}
				}
			}
			if dirty && runX < 0 {
				runX = tx
			} else if !dirty && runX >= 0 {
				end := tx
				if tx >= r.w {
					end = r.w
				}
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

func rowEqual(a, b []uint32) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// FillRect fills an axis-aligned rect, anti-aliased on fractional edges.
func (r *Raster) FillRect(x, y, w, h float32, rgba [4]float32) {
	r.fillRectKeep(x, y, w, h, rgba, r.alpha != 0)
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
		if cy >= 1 && p.a >= 256 {
			for px := ix0; px < ix1; px++ {
				row[px] = p.rgb
			}
		} else {
			f := int(cy*float32(p.a) + 0.5)
			if f >= 256 {
				for px := ix0; px < ix1; px++ {
					row[px] = p.rgb
				}
			} else if f > 0 {
				for px := ix0; px < ix1; px++ {
					row[px] = blend(row[px], p.rgb, uint32(f), keep)
				}
			}
		}
		// trailing partial column(s); when the rect sits inside one pixel
		// the leading loop already covered it (ix1 < ix0)
		from := ix1
		if ix1 <= ix0 {
			from = ix0
		}
		for px := from; px < x1; px++ {
			cx := fminf(fx1, float32(px)+1) - fmaxf(fx0, float32(px))
			putCov(&row[px], p, cx*cy, keep)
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
	r.roundRectKeep(x, y, w, h, radius, rgba, r.alpha != 0)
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
				if p.a >= 256 {
					for px := sa; px < sb; px++ {
						row[px] = p.rgb
					}
				} else {
					for px := sa; px < sb; px++ {
						row[px] = blend(row[px], p.rgb, uint32(p.a), keep)
					}
				}
			} else {
				sa, sb = x1, x0
			}
		}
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
					if p.a >= 256 {
						row[px] = p.rgb
					} else {
						row[px] = blend(row[px], p.rgb, uint32(p.a), keep)
					}
					continue
				}
			} else {
				mx, my := fmaxf(qx, 0), fmaxf(qy, 0)
				d = sqrtf(mx*mx+my*my) + fminf(fmaxf(qx, qy), 0) - rad
			}
			putCov(&row[px], p, clampf(0.5-d, 0, 1), keep)
		}
	}
}

// Circle draws a filled disc, or a ring when lineWidth > 0.
func (r *Raster) Circle(cx, cy, radius, lineWidth float32, rgba [4]float32) {
	r.circleKeep(cx, cy, radius, lineWidth, rgba, r.alpha != 0)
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

// Line draws an anti-aliased capsule between pixel centers; axis-aligned
// lines are pixel-exact spans (integer coords address the pixel
// right/below).
func (r *Raster) Line(x1, y1, x2, y2, width float32, rgba [4]float32) {
	r.lineKeep(x1, y1, x2, y2, width, rgba, r.alpha != 0)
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

// sdWidgetBox is the signed distance of a rounded box with per-corner radii;
// straight edges need no sqrt, only true corner pixels do.
func sdWidgetBox(sx, sy, cx, cy, hw, hh, rad float32, corners int) float32 {
	px, py := sx-cx, sy-cy
	var bit int
	if py < 0 {
		if px < 0 {
			bit = CornerTopLeft
		} else {
			bit = CornerTopRight
		}
	} else {
		if px < 0 {
			bit = CornerBottomLeft
		} else {
			bit = CornerBottomRight
		}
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
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32) {
	r.widgetKeep(x, y, w, h, radius, corners,
		innerTop, innerBottom, outline, outlineWidth, emboss, r.alpha != 0)
}

func (r *Raster) widgetKeep(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32, keep bool) {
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
	hasEmboss := emboss != nil && (*emboss)[3] > 0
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
	pInner := paint{}
	if top != nil {
		pInner = paintFrom(keepAlpha(keep), *top)
	}
	var pOut, pEmb paint
	if outline != nil {
		pOut = paintFrom(keepAlpha(keep), *outline)
	}
	if hasEmboss {
		pEmb = paintFrom(keepAlpha(keep), *emboss)
	}
	// fully covered interior margin: no SDF needed farther than this
	safe := rad + ow + 1
	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5
		if gradient {
			t := clampf((sy-y)/h, 0, 1)
			var c [4]float32
			for k := 0; k < 4; k++ {
				c[k] = (*top)[k] + ((*bot)[k]-(*top)[k])*t
			}
			pInner = paintFrom(keepAlpha(keep), c)
		}
		rowInside := (sy-y) >= safe && (y+h-sy) >= safe
		sa, sb := x1, x1 // interior span of this row, filled directly
		if rowInside {
			sa = clampi(int(ceilf(x+safe-0.5)), x0, x1)
			sb = clampi(int(floorf(x+w-safe-0.5))+1, x0, x1)
			if sb <= sa {
				sa, sb = x1, x1
			} else if top != nil {
				if pInner.a >= 256 {
					for px := sa; px < sb; px++ {
						row[px] = pInner.rgb
					}
				} else if pInner.a > 0 {
					for px := sa; px < sb; px++ {
						row[px] = blend(row[px], pInner.rgb, uint32(pInner.a), keep)
					}
				}
			}
		}
		for px := x0; px < x1; px++ {
			if px == sa {
				px = sb - 1 // skip the interior span
				continue
			}
			sx := float32(px) + 0.5
			d := sdWidgetBox(sx, sy, cx, cy, hw, hh, rad, corners)
			cov := clampf(0.5-d, 0, 1)
			if hasEmboss && sy > cy {
				// emboss: the same shape shifted 1px down, visible only outside
				de := sdWidgetBox(sx, sy-1, cx, cy, hw, hh, rad, corners)
				ecov := clampf(0.5-de, 0, 1) - cov
				if ecov > 0 {
					putCov(&row[px], pEmb, ecov, keep)
				}
			}
			if cov <= 0 {
				continue
			}
			if top != nil {
				putCov(&row[px], pInner, cov, keep)
			}
			if ow > 0 {
				// outline band: inside the edge, ow pixels wide
				innerCov := clampf(0.5-(d+ow), 0, 1)
				band := cov - innerCov
				if band > 0 {
					putCov(&row[px], pOut, band, keep)
				}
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
	r.widgetBaseKeep(p, r.alpha != 0)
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
	pOut := paintFrom(keepAlpha(keep), p.Outline)
	pEmb := paintFrom(keepAlpha(keep), p.Emboss)
	pIn := paintFrom(keepAlpha(keep), p.Inner1)
	// columns farther than this from the edges never see a corner
	cornerw := fmaxf(rad, radi) + px1 + 1
	ma := clampi(int(ceilf(x+cornerw-0.5)), x0, x1)
	mb := clampi(int(floorf(x+w-cornerw-0.5))+1, ma, x1)
	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		sy := float32(py) + 0.5
		if gradient && !p.ShadeHorizontal {
			t := clampf((sy-(y+px1))/fmaxf(1, h-2*px1), 0, 1)
			var c [4]float32
			for k := 0; k < 4; k++ {
				c[k] = p.Inner1[k] + (p.Inner2[k]-p.Inner1[k])*t
			}
			pIn = paintFrom(keepAlpha(keep), c)
		}
		// middle columns: row-constant coverage
		spanA, spanB := ma, mb
		if perPixelInner {
			spanA, spanB = x1, x1 // rare: checker / horizontal shading
		}
		if spanA < spanB {
			ay := absf(sy - cy)
			co := clampf(0.5-(ay-hh), 0, 1)
			ci := fminf(co, clampf(0.5-(ay-hhi), 0, 1))
			ec := float32(0)
			if hasEmboss && sy > cy {
				ec = clampf(0.5-(absf(sy-px1-cy)-hh), 0, 1) - co
			}
			band := float32(0)
			if hasOutline {
				band = co - ci
			}
			fillInner := hasInner && ci > 0
			if !(ec > 0) && !(band > 0) && fillInner && ci >= 1 && pIn.a >= 256 {
				for i := spanA; i < spanB; i++ {
					row[i] = pIn.rgb // opaque interior: plain store
				}
			} else if ec > 0 || band > 0 || fillInner {
				fe := int(ec*float32(pEmb.a) + 0.5)
				fi := 0
				if fillInner {
					fi = int(ci*float32(pIn.a) + 0.5)
				}
				fo := int(band*float32(pOut.a) + 0.5)
				for i := spanA; i < spanB; i++ {
					d := row[i]
					if fe > 0 {
						if fe >= 256 {
							d = pEmb.rgb
						} else {
							d = blend(d, pEmb.rgb, uint32(fe), keep)
						}
					}
					if fi > 0 {
						if fi >= 256 {
							d = pIn.rgb
						} else {
							d = blend(d, pIn.rgb, uint32(fi), keep)
						}
					}
					if fo > 0 {
						if fo >= 256 {
							d = pOut.rgb
						} else {
							d = blend(d, pOut.rgb, uint32(fo), keep)
						}
					}
					row[i] = d
				}
			}
		}
		// corner columns (and everything on the exact path): full SDF
		for px := x0; px < x1; px++ {
			if px == spanA && spanA < spanB {
				px = spanB - 1
				continue
			}
			sx := float32(px) + 0.5
			d := sdWidgetBox(sx, sy, cx, cy, hw, hh, rad, p.Corners)
			co := clampf(0.5-d, 0, 1)
			if hasEmboss && sy > cy {
				de := sdWidgetBox(sx, sy-px1, cx, cy, hw, hh, rad, p.Corners)
				ec := clampf(0.5-de, 0, 1) - co
				if ec > 0 {
					putCov(&row[px], pEmb, ec, keep)
				}
			}
			if co <= 0 {
				continue
			}
			di := sdWidgetBox(sx, sy, cx, cy, hwi, hhi, radi, p.Corners)
			ci := fminf(co, clampf(0.5-di, 0, 1))
			if hasInner && ci > 0 {
				if p.AlphaChecker {
					// checkerColorAndSize: 100/255 and 160/255, 8 px cells
					cell := (int((sx-x)/8) + int((sy-y)/8)) & 1
					g := float32(100) / 255
					if cell != 0 {
						g = float32(160) / 255
					}
					putCov(&row[px], paintFrom(keepAlpha(keep), [4]float32{g, g, g, 1}), ci, keep)
				}
				pi := pIn
				if gradient && p.ShadeHorizontal {
					t := clampf((sx-(x+px1))/fmaxf(1, w-2*px1), 0, 1)
					var c [4]float32
					for k := 0; k < 4; k++ {
						c[k] = p.Inner1[k] + (p.Inner2[k]-p.Inner1[k])*t
					}
					pi = paintFrom(keepAlpha(keep), c)
				}
				putCov(&row[px], pi, ci, keep)
			}
			if hasOutline && co-ci > 0 {
				putCov(&row[px], pOut, co-ci, keep)
			}
		}
	}
}
