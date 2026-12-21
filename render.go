// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"fmt"
	"os"

	"github.com/emad-elsaid/rasm/gpu"
)

// Configure updates the layout if the window size changed and reports whether it did.
func (ctx *Context) Configure(w, h int) bool {
	changed := w != ctx.WinW || h != ctx.WinH
	if changed {
		ctx.WinW = w
		ctx.WinH = h
		ctx.LayoutDirty = true
		ctx.Layout()
		ctx.viewsCheck()
	}

	return changed
}

// NeedsRender reports whether layout or drawing is pending.
func (ctx *Context) NeedsRender() bool {
	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	return ctx.LayoutDirty || ctx.FullDirty || len(ctx.Dirty) > 0 || len(ctx.pending) > 0
}

// ReportRenderError notifies the application of a recovered host error.
func (ctx *Context) ReportRenderError(err error) {
	if err != nil && ctx != nil && ctx.OnRenderError != nil {
		ctx.OnRenderError(err)
	}
}

// Render returns the region count and submission error, retrying failed frames in full on the next draw.
func (ctx *Context) Render(r *gpu.Raster, w, h int, full bool) (int, error) {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseFrame)()
	}

	frame := newRenderFrame(ctx, r, w, h)
	ctx.RD.pushFrame(frame.renderer)

	defer func() {
		ctx.RD.popFrame(frame.renderer)

		if frame.renderer.Theme != ctx.ThemeSnapshot() {
			ctx.MeasureReset()
		}
	}()
	defer frame.renderer.EndFrame()

	regions, err := ctx.renderFrame(&frame, full)
	if err != nil {
		ctx.FullDirty = true

		return 0, err
	}

	ctx.RD.lastFrame = r

	return regions, nil
}

func (ctx *Context) renderFrame(frame *renderFrame, full bool) (int, error) {
	r, w, h := frame.raster, frame.width, frame.height

	if !ctx.virtualTime() {
		tickImages(ctx)

		if ctx.Playback != nil && !ctx.Playback.HostClock() {
			ctx.Playback.Tick(ctx.Now())
		}
	}

	ctx.flushImageDamage()
	ctx.animStep()
	ctx.touchFrame() // a fling's step (it scrolls: before the layout)

	ctx.Configure(w, h)

	if r.Width() != w || r.Height() != h {
		ctx.LayoutDirty = true
		full = true // a new frame buffer: nothing in it to keep
	}

	if full {
		ctx.FullDirty = true
	}

	if ctx.LayoutDirty {
		ctx.Layout()
	}

	ctx.viewsCheck()

	if ctx.LayoutDirty { // a scroll command changed the layout
		ctx.Layout()
	}

	ctx.runFrameCallbacks()

	if ctx.LayoutDirty {
		ctx.Layout()
	}

	if !ctx.FullDirty && len(ctx.Dirty) == 0 {
		return 0, nil
	}

	return ctx.paintFrame(frame)
}

func (ctx *Context) paintFrame(frame *renderFrame) (int, error) {
	if ctx.text.visible() {
		ctx.FullDirty = true
	}

	r, w, h := frame.raster, frame.width, frame.height

	ctx.ImageCache().FrameBegin()
	r.BeginFrame(w, h)

	var bounds Rect

	full := ctx.FullDirty

	var regions int

	if full {
		ctx.drawRegion(frame, R(0, 0, w, h))

		regions = 1
	} else {
		ctx.compact()

		regions = len(ctx.Dirty)

		bounds = ctx.Dirty[0]
		for _, d := range ctx.Dirty {
			d.Xmin = max(d.Xmin, 0)
			d.Ymin = max(d.Ymin, 0)
			d.Xmax = min(d.Xmax, w)
			d.Ymax = min(d.Ymax, h)

			if d.Xmax > d.Xmin && d.Ymax > d.Ymin {
				ctx.drawRegion(frame, d)
			}

			bounds = rectUnion(bounds, d)
		}
	}

	if err := ctx.finishFrame(r, bounds, full); err != nil {
		return 0, err
	}

	if !full && !r.SinkAttached() {
		ctx.checkDamage(frame)
	}

	ctx.FullDirty = false
	ctx.Dirty = ctx.Dirty[:0]

	if hooks := ctx.a11yHooks.Load(); ctx.A11y != nil && hooks != nil {
		hooks.Publish(ctx, "")
	}

	if imageNextDue(ctx) > 0 { // an animated image owns a timer
		ctx.armTimer()
	}

	return regions, nil
}

func (ctx *Context) finishFrame(r *gpu.Raster, bounds Rect, full bool) error {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseSubmit)()
	}

	if full {
		return r.EndFrame()
	}

	return r.EndFrameRegion(bounds.Xmin, bounds.Ymin, bounds.W(), bounds.H())
}

func (ctx *Context) runFrameCallbacks() {
	ctx.callbackDepth++
	defer func() {
		ctx.callbackDepth--
	}()

	ctx.updateFrames()
}

// rectOverlap excludes rectangles that only touch at their edges.
func rectOverlap(a, b Rect) bool {
	return a.Xmin < b.Xmax && b.Xmin < a.Xmax && a.Ymin < b.Ymax && b.Ymin < a.Ymax
}

func rectUnion(a, b Rect) Rect {
	if b.Xmin < a.Xmin {
		a.Xmin = b.Xmin
	}

	if b.Ymin < a.Ymin {
		a.Ymin = b.Ymin
	}

	if b.Xmax > a.Xmax {
		a.Xmax = b.Xmax
	}

	if b.Ymax > a.Ymax {
		a.Ymax = b.Ymax
	}

	return a
}

// drawRegion paints the clipped root below the header, scrollbar and popups.
func (ctx *Context) drawRegion(frame *renderFrame, rect Rect) {
	if tr := ctx.Trace; tr != nil {
		defer tr.enter(PhasePaint)()

		if tr.Region != nil {
			tr.Region(rect)
		}
	}

	imagePassBegin(ctx, rect)

	w, h := frame.width, frame.height
	rd := frame.renderer
	rd.ClipReset(w, h)
	rd.ClipPush(rect.Xmin, rect.Ymin, rect.W(), rect.H())

	if rd.R.Alpha() { // a transparent window: no region background
		rd.R.Clear(rect.Xmin, rect.Ymin, rect.W(), rect.H())
	} else if ctx.Root == nil || !ctx.Opaque {
		rd.Fill(float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H()), rd.Theme.RegionBg)
	}

	ctx.viewport.draw(ctx.Root, w, h, rd)
	ctx.text.draw(ctx, rd)

	for _, p := range ctx.Popups {
		DrawTree(p, rd)
	}

	rd.drawTooltip(ctx)

	if tr := ctx.Trace; tr != nil && tr.Overlay != nil {
		tr.Overlay(rd)
	}

	rd.ClipReset(w, h)
}

// With RASM_CHECK_DAMAGE=1, a full redraw reveals pixels missed by the partial frame.
func (ctx *Context) checkDamage(frame *renderFrame) {
	on := os.Getenv("RASM_CHECK_DAMAGE")
	if on != "1" {
		return
	}

	r, w, h := frame.raster, frame.width, frame.height
	partial := append([]uint32(nil), r.Pixels()...)
	r.BeginFrame(w, h)
	ctx.drawRegion(frame, R(0, 0, w, h))

	_ = r.EndFrame() // software-only damage check

	px := r.Pixels()

	var missed int

	for i := range partial {
		if partial[i] != px[i] {
			missed++
		}
	}

	if missed != 0 {
		fmt.Fprintf(os.Stderr, "rasm: damage missed %d pixels\n", missed)
	}
}

// -- the region scrollbar ---------------------------------------------

// ScrollerRects returns the scrollbar track and thumb bounds.
func (ctx *Context) ScrollerRects(area Rect, scroll, contentH, alpha int) (track, thumb Rect) {
	top, viewH := area.Ymin, area.H()
	minW := 5*ctx.Scale() + 2*ctx.Px()
	maxW := 0.45*float32(ctx.Unit()) + 2*ctx.Px()
	sw := int((maxW-minW)*(float32(alpha)/255.0) + minW)
	xmax := area.Xmax - int(0.1*float32(ctx.Unit()))

	track = R(xmax-sw, top, sw, viewH)

	if contentH <= 0 {
		return track, Rect{}
	}

	scroll = ClampI(scroll, 0, contentH)

	thumbMin := 30 * ctx.Scale()
	t0 := float32(top) + float32(viewH)*float32(scroll)/float32(contentH)
	t1 := float32(top) + float32(viewH)*float32(scroll+viewH)/float32(contentH)

	if t1-t0 < thumbMin {
		t1 = ClampF(t0+thumbMin, float32(top)+thumbMin, float32(top+viewH))
		t0 = ClampF(t0, float32(top), float32(top+viewH)-thumbMin)
	}

	return track, R(track.Xmin, int(t0), sw, int(t1-t0))
}

// ScrollerDraw paints the track and thumb using the current theme and fade level.
func (rd *Renderer) ScrollerDraw(track, thumb Rect, alpha int, pressed bool) {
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

// RegionScrollUpdateAlpha fades the scrollbar as the pointer moves away.
func (ctx *Context) RegionScrollUpdateAlpha(x, y int) int {
	if !ctx.viewport.updateAlpha(ctx, x, y) {
		return 0
	}

	full := int(0.45*float32(ctx.Unit())+2*ctx.Px()) + ctx.Unit()
	top := ctx.HeaderHeight()
	ctx.DirtyRect(R(ctx.WinW-full, top, full, ctx.WinH-top))

	return 1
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

	alpha := 1 - ClampF(float32(dx)/(26*ctx.Scale()), 0, 1)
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
