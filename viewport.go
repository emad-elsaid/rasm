// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// rootViewport keeps a fixed header above vertically scrolling content.
type rootViewport struct {
	header   *Base
	headerH  float32
	contentH float32
	scrollY  int
	wheelRem float32
	alpha    int
}

func (v *rootViewport) limit(h int) int {
	return max(0, scalar.IRound(v.headerH+v.contentH)-h)
}

func (v *rootViewport) measure(root *Base, h int, rd *Renderer) bool {
	oldContent, oldScroll, oldHeader := v.contentH, v.scrollY, v.headerH

	var hh, ch float32

	if v.header != nil {
		_, hh = Natural(v.header, rd)
	}

	v.headerH = hh

	if root != nil {
		_, ch = Natural(root, rd)
	}

	v.contentH = ch
	v.scrollY = scalar.ClampI(v.scrollY, 0, v.limit(h))

	return oldContent != v.contentH || oldScroll != v.scrollY || oldHeader != v.headerH
}

func (v *rootViewport) arrange(root *Base, w, h int, rd *Renderer) {
	if root != nil {
		height := max(v.contentH, float32(h)-v.headerH)
		Arrange(root, 0, v.headerH-float32(v.scrollY), float32(w), height, rd)
	}

	if v.header != nil {
		Arrange(v.header, 0, 0, float32(w), v.headerH, rd)
	}
}

func (v *rootViewport) hit(root *Base, x, y int) *Base {
	if v.header != nil && v.header.Contains(x, y) {
		return Hit(v.header, x, y)
	}

	if root == nil || y < scalar.IRound(v.headerH) {
		return nil
	}

	return Hit(root, x, y)
}

func (v *rootViewport) deepest(root *Base, x, y int) *Base {
	if root == nil || y < scalar.IRound(v.headerH) {
		return nil
	}

	return deepest(root, x, y)
}

func (v *rootViewport) wheel(h, delta, unit int, px float32) (moved, consumed bool) {
	limit := v.limit(h)
	if limit == 0 {
		return false, false
	}

	step := delta * 2 * unit
	if px != 0 {
		step = ScrollTake(&v.wheelRem, px)
	}

	old := v.scrollY

	v.scrollY = scalar.ClampI(old-step, 0, limit)

	atEnd := ScrollAtEnd(v.scrollY, limit, px)

	if atEnd {
		v.wheelRem = 0
	}

	moved = old != v.scrollY

	return moved, moved || (px != 0 && !atEnd)
}

func (v *rootViewport) draw(root *Base, w, h int, rd *Renderer) {
	top := scalar.IRound(v.headerH)
	rd.ClipPush(0, top, w, h-top)

	if root != nil {
		DrawTree(root, rd)
	}

	rd.ClipPop()

	if v.header != nil {
		DrawTree(v.header, rd)
	}

	if v.limit(h) > 0 {
		track, thumb := v.scrollRects(rd.Ctx, w, h)
		rd.ScrollerDraw(track, thumb, v.alpha, false)
	}
}

func (v *rootViewport) scrollRects(ctx *Context, w, h int) (track, thumb image.Rectangle) {
	top := scalar.IRound(v.headerH)
	area := Pixels(0, top, w, h-top)

	return ctx.ScrollerRects(area, v.scrollY, scalar.IRound(v.headerH+v.contentH)-top, v.alpha)
}

func (v *rootViewport) track(ctx *Context, w, h int) image.Rectangle {
	if v.limit(h) == 0 {
		return image.Rectangle{}
	}

	track, _ := v.scrollRects(ctx, w, h)

	return track
}

func (v *rootViewport) updateAlpha(ctx *Context, x, y int) bool {
	w, h := ctx.WinW, ctx.WinH
	if v.limit(h) == 0 {
		return false
	}

	track, _ := v.scrollRects(ctx, w, h)
	dx := 0

	if x < track.Min.X {
		dx = track.Min.X - x
	} else if x > track.Max.X {
		dx = x - track.Max.X
	}

	alpha := 1 - scalar.ClampF(float32(dx)/(26*ctx.Scale()), 0, 1)
	if y < scalar.IRound(v.headerH) {
		alpha = 0
	}

	a := int(alpha * 255)
	if a == v.alpha {
		return false
	}

	v.alpha = a

	return true
}
