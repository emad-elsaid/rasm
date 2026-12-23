// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "github.com/emad-elsaid/rasm/core"

// rootViewport keeps a fixed header above vertically scrolling content.
type rootViewport struct {
	header   *Base
	headerH  int
	contentH int
	scrollY  int
	wheelRem float32
	alpha    int
}

func (v *rootViewport) limit(h int) int {
	return max(0, v.contentH-(h-v.headerH))
}

func (v *rootViewport) measure(root *Base, h int, rd *Renderer) bool {
	oldContent, oldScroll, oldHeader := v.contentH, v.scrollY, v.headerH
	hh, ch := 0, 0

	if v.header != nil {
		_, hh = Natural(v.header, rd)
	}

	v.headerH = hh

	if root != nil {
		_, ch = Natural(root, rd)
	}

	v.contentH = ch
	v.scrollY = core.ClampI(v.scrollY, 0, v.limit(h))

	return oldContent != ch || oldScroll != v.scrollY || oldHeader != hh
}

func (v *rootViewport) arrange(root *Base, w, h int, rd *Renderer) {
	if root != nil {
		Arrange(root, 0, v.headerH-v.scrollY, w, max(v.contentH, h-v.headerH), rd)
	}

	if v.header != nil {
		Arrange(v.header, 0, 0, w, v.headerH, rd)
	}
}

func (v *rootViewport) hit(root *Base, x, y int) *Base {
	if v.header != nil && v.header.Contains(x, y) {
		return Hit(v.header, x, y)
	}

	if root == nil || y < v.headerH {
		return nil
	}

	return Hit(root, x, y)
}

func (v *rootViewport) deepest(root *Base, x, y int) *Base {
	if root == nil || y < v.headerH {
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

	v.scrollY = core.ClampI(old-step, 0, limit)

	atEnd := ScrollAtEnd(v.scrollY, limit, px)

	if atEnd {
		v.wheelRem = 0
	}

	moved = old != v.scrollY

	return moved, moved || (px != 0 && !atEnd)
}

func (v *rootViewport) draw(root *Base, w, h int, rd *Renderer) {
	rd.ClipPush(0, v.headerH, w, h-v.headerH)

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

func (v *rootViewport) scrollRects(ctx *Context, w, h int) (track, thumb Rect) {
	area := R(0, v.headerH, w, h-v.headerH)

	return ctx.ScrollerRects(area, v.scrollY, v.contentH, v.alpha)
}

func (v *rootViewport) track(ctx *Context, w, h int) Rect {
	if v.limit(h) == 0 {
		return Rect{}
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

	if x < track.Xmin {
		dx = track.Xmin - x
	} else if x > track.Xmax {
		dx = x - track.Xmax
	}

	alpha := 1 - core.ClampF(float32(dx)/(26*ctx.Scale()), 0, 1)
	if y < v.headerH {
		alpha = 0
	}

	a := int(alpha * 255)
	if a == v.alpha {
		return false
	}

	v.alpha = a

	return true
}
