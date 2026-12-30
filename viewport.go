// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// rootViewport keeps a fixed header above vertically scrolling content.
type rootViewport struct {
	headerH  float32
	contentH float32
	scrollY  int
	pendingY int
	wheelRem float32
	alpha    int
}

func (v *rootViewport) limit(h int) int {
	if v.contentH == 0 {
		return 0
	}

	return max(0, scalar.IRound(v.headerH+v.contentH)-h)
}

func (v *rootViewport) measure(h int, rd *Renderer) bool {
	oldContent, oldScroll, oldHeader := v.contentH, v.scrollY, v.headerH

	var hh, ch float32

	width := float32(rd.Ctx.WinW)
	c := Constraints{MinWidth: width, MaxWidth: width, MaxHeight: Unbounded}

	if header := rd.Ctx.Layers.automatic(&rd.Ctx.headerGroup); header != nil {
		_, hh = Layout(header, rd, c)
	}

	v.headerH = hh

	if root := rd.Ctx.Layers.automatic(&rd.Ctx.rootGroup); root != nil {
		c.MinHeight = max(0, float32(h)-hh)
		_, ch = Layout(root, rd, c)
	}

	v.contentH = ch
	v.scrollY = scalar.Clamp(v.scrollY, 0, v.limit(h))

	return oldContent != v.contentH || oldScroll != v.scrollY || oldHeader != v.headerH
}

func (v *rootViewport) placeHeader(root *Base, rd *Renderer) {
	publish(root, 0, 0, rd)
}

func (v *rootViewport) placeRoot(root *Base, rd *Renderer) {
	publish(root, 0, v.headerH-float32(v.scrollY), rd)
}

func (v *rootViewport) clip(ctx *Context) image.Rectangle {
	top := scalar.IRound(v.headerH)
	if ctx.Layers.automatic(&ctx.rootGroup) == nil {
		top = 0
	}

	if ctx.WinW <= 0 || ctx.WinH <= 0 {
		if root := ctx.Root(); root != nil {
			bounds := NodeRect(root)

			bounds.Min.Y = max(bounds.Min.Y, top)

			return bounds
		}
	}

	return Pixels(0, top, ctx.WinW, ctx.WinH-top)
}

func (v *rootViewport) translate(ctx *Context, rd *Renderer) bool {
	dy := v.pendingY

	v.pendingY = 0

	if dy == 0 {
		return false
	}

	root := ctx.Layers.automatic(&ctx.rootGroup)
	if root == nil || ctx.reflow || ctx.arrangeEpoch != ctx.measureEpoch {
		return false
	}

	if dy < -1<<21 || dy > 1<<21 {
		return false
	}

	if ctx.overlay.Node != nil {
		return false
	}

	for n := range ctx.Layers.All {
		if n.parent != nil || n.arrange || n.measurePending || n.layoutScale != rd.ViewScale {
			return false
		}
	}

	if n := ctx.Layers.automatic(&ctx.headerGroup); n != nil {
		if n.LayoutRect != R(0, 0, float32(ctx.WinW), v.headerH) {
			return false
		}

		if n.layoutGen != ctx.measureEpoch || n.localH != v.headerH {
			return false
		}
	} else if v.headerH != 0 {
		return false
	}

	next := root.LayoutRect
	next.Translate(0, float32(dy))

	if next != R(0, v.headerH-float32(v.scrollY), float32(ctx.WinW), v.contentH) {
		return false
	}

	if !canTranslate(root, rd.ViewScale) {
		return false
	}

	translateLayout(ctx, root, dy)

	ctx.LayoutDirty = false

	top := ctx.HeaderHeight()
	ctx.DirtyRect(Pixels(0, top, ctx.WinW, ctx.WinH-top))

	return true
}

func canTranslate(n *Base, scale float32) bool {
	if !n.translatable || n.arrange || n.measurePending || n.layoutScale != scale {
		return false
	}

	if !n.Visible() || n.Geom != nil && n.Geom.HasClip || n.shown != NodeRect(n) {
		return false
	}

	// Keep half-pixel edges exact across repeated float32 translations.
	for _, y := range [...]float32{n.LayoutRect.Ymin, n.LayoutRect.Ymax} {
		if y*2 != float32(int(y*2)) || y < -1<<21 || y > 1<<21 {
			return false
		}
	}

	for _, child := range n.ChildBases() {
		if !child.unplacedLeaf() && !canTranslate(child, scale) {
			return false
		}
	}

	return true
}

func translateLayout(ctx *Context, n *Base, dy int) {
	n.LayoutRect.Translate(0, float32(dy))

	n.Y += dy

	n.shown = n.shown.Add(image.Pt(0, dy))

	if n.EventsEnabled() {
		n.configured = true
		ctx.viewsPending = true
	}

	for _, child := range n.ChildBases() {
		if !child.unplacedLeaf() {
			translateLayout(ctx, child, dy)
		}
	}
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

func (v *rootViewport) drawScrollbar(w, h int, rd *Renderer) {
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
