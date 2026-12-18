// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"github.com/emad-elsaid/bui-go/internal/colorfield"
)

func (r *Raster) streamWidget(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32,
) {
	if w <= 0 || h <= 0 {
		return
	}
	hw, hh := w*0.5, h*0.5
	rad := clampf(radius, 0, fminf(hw, hh))
	ow := float32(0)
	if outline != nil {
		ow = fmaxf(outlineWidth, 0)
	}
	hasEmboss := emboss != nil && emboss[3] > 0
	emb := float32(1)
	if hasEmboss {
		emb = 2
	}
	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+emb); !ok {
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
	segs := arcSegs(rad)
	outer := roundedPath(x, y, w, h, rad, corners, segs)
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
			inner := roundedPath(x+ow, y+ow, w-2*ow, h-2*ow, rad-ow, corners, segs)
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
			t := clampf((p[1]-y)/h, 0, 1)
			cols[i] = lerp4(*top, *bot, t)
		} else {
			cols[i] = *top
		}
	}
	cc := cols[0]
	if gradient {
		cc = lerp4(*top, *bot, clampf((center[1]-y)/h, 0, 1))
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

	px1 := p.Pixelsize
	if !(px1 > 0) {
		px1 = 1
	}

	hw, hh := w*0.5, h*0.5
	rad := clampf(p.Rad, 0, fminf(hw, hh))
	hwi, hhi := hw-px1, hh-px1
	radi := clampf(p.Radi, 0, fmaxf(0, fminf(hwi, hhi)))

	hasInner := p.Inner1[3] > 0 || p.Inner2[3] > 0 || p.AlphaChecker
	hasOutline := p.Outline[3] > 0
	hasEmboss := p.Emboss[3] > 0
	if !hasInner && !hasOutline && !hasEmboss {
		return
	}

	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+px1+1); !ok {
		return
	}

	segs := arcSegs(fmaxf(rad, radi))
	outer := roundedPath(x, y, w, h, rad, p.Corners, segs)
	inner := roundedPath(x+px1, y+px1, w-2*px1, h-2*px1, radi, p.Corners, segs)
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

// Keep the original pixel lattice and phase even when the clip starts mid-cell.
func checkerSpan(start, origin, end float32) (int, float32) {
	cell := int((start - origin) / colorfield.CheckerSize)

	next := start + 1
	for next < end && int((next-origin)/colorfield.CheckerSize) == cell {
		next++
	}

	return cell, next
}

func (b *streamBatch) checkerCell(box roundedBox, x, y, right, bottom float32, color [4]float32) {
	// The rounded box is convex, so four interior pixel centers cover the whole cell.
	if box.distance(x+0.5, y+0.5) <= 0 && box.distance(right-0.5, y+0.5) <= 0 &&
		box.distance(x+0.5, bottom-0.5) <= 0 && box.distance(right-0.5, bottom-0.5) <= 0 {
		b.quad(vec2{x, y}, vec2{right, y}, vec2{right, bottom}, vec2{x, bottom}, color)

		return
	}

	for sy := y; sy < bottom; sy++ {
		lo, hi := x, right
		for lo < hi && box.distance(lo+0.5, sy+0.5) > 0 {
			lo++
		}

		for hi > lo && box.distance(hi-0.5, sy+0.5) > 0 {
			hi--
		}
		if lo < hi {
			b.quad(vec2{lo, sy}, vec2{hi, sy}, vec2{hi, sy + 1}, vec2{lo, sy + 1}, color)
		}
	}
}

func (r *Raster) streamBaseFill(p *WidgetBase, inner []vec2, px1 float32) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	cc := p.Inner1
	ctr := vec2{x + w*0.5, y + h*0.5}
	cols := make([][4]float32, len(inner))
	if p.Inner1 != p.Inner2 {
		shade := func(q vec2) [4]float32 {
			var t float32
			if p.ShadeHorizontal {
				t = clampf((q[0]-(x+px1))/fmaxf(1, w-2*px1), 0, 1)
			} else {
				t = clampf((q[1]-(y+px1))/fmaxf(1, h-2*px1), 0, 1)
			}

			return lerp4(p.Inner1, p.Inner2, t)
		}

		cc = shade(ctr)
		for i, q := range inner {
			cols[i] = shade(q)
		}
	} else {
		for i := range cols {
			cols[i] = p.Inner1
		}
	}
	if cc[3] > 0 {
		b := r.takeBatch()
		b.fan(inner, ctr, cc, cols)
		r.emitBatch(&b)
	}
}
