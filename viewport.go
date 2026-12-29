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
	pendingY int
	wheelRem float32
	alpha    int
}

func (v *rootViewport) limit(h int) int {
	return max(0, scalar.IRound(v.headerH+v.contentH)-h)
}

func (v *rootViewport) measure(root *Base, h int, rd *Renderer) (content, header LayoutResult, moved bool) {
	if tr := rd.Ctx.Trace; tr != nil {
		defer tr.enter(PhaseMeasure)()
	}

	oldContent, oldScroll, oldHeader := v.contentH, v.scrollY, v.headerH
	width := float32(rd.Ctx.WinW)
	c := Constraints{MinWidth: width, MaxWidth: width, MaxHeight: Unbounded}

	if v.header != nil {
		header = Layout(v.header, rd, c)
	}

	v.headerH = header.H

	if root != nil {
		c.MinHeight = max(0, float32(h)-header.H)
		content = Layout(root, rd, c)
	}

	v.contentH = content.H
	v.scrollY = scalar.Clamp(v.scrollY, 0, v.limit(h))

	return content, header, oldContent != v.contentH || oldScroll != v.scrollY || oldHeader != v.headerH
}

func (v *rootViewport) translate(ctx *Context, rd *Renderer) bool {
	dy := v.pendingY

	v.pendingY = 0

	if dy == 0 || ctx.Root == nil || ctx.reflow || ctx.arrangeEpoch != ctx.measureEpoch {
		return false
	}

	if dy < -1<<21 || dy > 1<<21 {
		return false
	}

	if ctx.touch.layer != nil || ctx.hoverLayer != nil || ctx.overlay.Node != nil || ctx.Popups.Len() != 0 {
		return false
	}

	if n := v.header; n != nil {
		if n.current.arrange || n.current.selected.scale != rd.ViewScale ||
			n.Box().LayoutRect != R(0, 0, float32(ctx.WinW), v.headerH) {
			return false
		}

		if n.current.layoutGen != ctx.measureEpoch || n.current.selected.H != v.headerH {
			return false
		}
	} else if v.headerH != 0 {
		return false
	}

	next := ctx.Root.Box().LayoutRect
	next.Translate(0, float32(dy))

	if next != R(0, v.headerH-float32(v.scrollY), float32(ctx.WinW), v.contentH) {
		return false
	}

	if !canTranslate(ctx.Root, rd) {
		return false
	}

	translateLayout(ctx, ctx.Root, dy)

	ctx.LayoutDirty = false

	top := ctx.HeaderHeight()
	ctx.DirtyRect(Pixels(0, top, ctx.WinW, ctx.WinH-top))

	return true
}

func canTranslate(n *Base, rd *Renderer) bool {
	g := n.current
	if !g.translatable || g.arrange || g.layoutGen != rd.LayoutEpoch() || g.selected.scale != rd.ViewScale {
		return false
	}

	if !n.Visible() || n.Geom != nil && n.Geom.HasClip || g.shown != g.Pixels() {
		return false
	}

	// Keep half-pixel edges exact across repeated float32 translations.
	for _, y := range [...]float32{g.LayoutRect.Ymin, g.LayoutRect.Ymax} {
		if y*2 != float32(int(y*2)) || y < -1<<21 || y > 1<<21 {
			return false
		}
	}

	for _, child := range n.ChildBases() {
		if !child.unplacedLeaf() && !canTranslate(child, rd) {
			return false
		}
	}

	return true
}

func translateLayout(ctx *Context, n *Base, dy int) {
	g := n.geometry()
	g.LayoutRect.Translate(0, float32(dy))

	g.Y += dy

	g.shown = g.shown.Add(image.Pt(0, dy))

	if n.EventsEnabled() {
		n.configured = true
		ctx.configurePending = true
	}

	for _, child := range n.ChildBases() {
		if !child.unplacedLeaf() {
			translateLayout(ctx, child, dy)
		}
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

	v.scrollY = scalar.Clamp(old-step, 0, limit)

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

	alpha := 1 - scalar.Clamp(float32(dx)/(26*ctx.Scale()), 0, 1)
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
