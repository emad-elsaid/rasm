// The frame loop: configure, render, the damage-region walk and the
// region scrollbar. Faithful port of kit/intern/kit_core.c's
// BK_configure/BK_render/render_frame/draw_region and
// bk_scroller_rects/bk_scroller_draw/region_scroll_update_alpha.
// Image polling lives in image.go; custom frames and the touch fling
// step are wired here.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
)

// Configure is BK_configure: the window's size changed.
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

// NeedsRender is BK_needs_render.
func (ctx *Context) NeedsRender() bool {
	return ctx.LayoutDirty || ctx.FullDirty || len(ctx.Dirty) > 0
}

// renderGate serializes frames: the kit's animation timeline and image
// cache are still process-global, so frames interleave through one lock.
// It is reentrant per goroutine so a frame callback can pump a modal
// window (FileDialog) without deadlocking.
var renderGate struct {
	mu    sync.Mutex
	cond  *sync.Cond
	owner uint64
	depth int
}

func init() { renderGate.cond = sync.NewCond(&renderGate.mu) }

// goroutineID reads the number runtime.Stack prints first.
func goroutineID() uint64 {
	var buf [32]byte
	n := runtime.Stack(buf[:], false)
	const prefix = "goroutine "
	var id uint64
	for i := len(prefix); i < n; i++ {
		c := buf[i]
		if c < '0' || c > '9' {
			break
		}
		id = id*10 + uint64(c-'0')
	}
	return id
}

func renderLock() {
	gid := goroutineID()
	renderGate.mu.Lock()
	for renderGate.depth != 0 && renderGate.owner != gid {
		renderGate.cond.Wait()
	}
	renderGate.owner = gid
	renderGate.depth++
	renderGate.mu.Unlock()
}

func renderUnlock() {
	renderGate.mu.Lock()
	renderGate.depth--
	if renderGate.depth == 0 {
		renderGate.owner = 0
		renderGate.cond.Broadcast()
	}
	renderGate.mu.Unlock()
}

// Render is BK_render: draw into r, returning the regions drawn.
func (ctx *Context) Render(r *gpu.Raster, w, h int, full bool) int {
	renderLock()
	defer renderUnlock()
	outer := ctx.RD
	ctx.RD = NewRenderer()
	ctx.RD.Ctx = ctx
	defer func() { ctx.RD = outer }() // a nested frame restores its caller's state
	regions := ctx.renderFrame(r, w, h, full)
	ctx.Raster = r
	return regions
}

func (ctx *Context) renderFrame(r *gpu.Raster, w, h int, full bool) int {
	ctx.RD.BeginFrame(r, w, h)
	ctx.Raster = r
	ImageTick() // the C polls/tick images before the frame; waiters are damaged
	if !AnimHostClock() {
		AnimTick(nowSeconds()) // BK_anim_tick when the kit owns the clock
	}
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
	ctx.customFrames() // immediate-mode nodes build this frame (they dirty themselves)
	if ctx.LayoutDirty {
		ctx.Layout()
	}
	if !ctx.FullDirty && len(ctx.Dirty) == 0 {
		return 0
	}
	ImageFrameBegin() // a drawn frame: the image cache ages one generation
	r.BeginFrame(w, h)
	var regions int
	if ctx.FullDirty {
		ctx.drawRegion(R(0, 0, w, h))
		r.EndFrame()
		regions = 1
	} else {
		bbox := ctx.Dirty[0]
		for _, d := range ctx.Dirty {
			d.Xmin = maxi(d.Xmin, 0)
			d.Ymin = maxi(d.Ymin, 0)
			d.Xmax = mini(d.Xmax, w)
			d.Ymax = mini(d.Ymax, h)
			if d.Xmax > d.Xmin && d.Ymax > d.Ymin {
				ctx.drawRegion(d)
			}
			bbox = rectUnion(bbox, d)
		}
		r.EndFrameRegion(bbox.Xmin, bbox.Ymin, bbox.W(), bbox.H())
		regions = len(ctx.Dirty)
		ctx.checkDamage(r, w, h)
	}
	ctx.FullDirty = false
	ctx.Dirty = ctx.Dirty[:0]
	if imageNextDue(ctx) > 0 { // an animated image owns a timer
		ctx.armTimer()
	}
	return regions
}

// rectOverlap is rect_overlap: a strict overlap, edges touching do not.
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

// drawRegion is draw_region: the background, the root under the header
// clip, the header, the region scrollbar, the popups.
func (ctx *Context) drawRegion(rect Rect) {
	w, h := ctx.WinW, ctx.WinH
	rd := ctx.RD
	rd.ClipReset(w, h)
	rd.ClipPush(rect.Xmin, rect.Ymin, rect.W(), rect.H())
	if rd.R.Alpha() { // a transparent window: no region background
		rd.R.Clear(rect.Xmin, rect.Ymin, rect.W(), rect.H())
	} else if ctx.Root == nil || ctx.Root.Flags&NFOpaque == 0 {
		rd.Fill(float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H()), activeTheme.RegionBg)
	}
	top := ctx.HeaderH
	rd.ClipPush(0, top, w, h-top)
	if ctx.Root != nil {
		DrawTree(ctx.Root, rd)
	}
	rd.ClipPop()
	if ctx.Header != nil {
		DrawTree(ctx.Header, rd)
	}
	if ctx.ContentH > h-top { // region scrollbar
		track, thumb := ctx.regionScrollRects()
		rd.ScrollerDraw(track, thumb, ctx.ScrollAlpha, false)
	}
	for _, p := range ctx.Popups {
		DrawTree(p, rd)
	}
	rd.drawTooltip(ctx)
	rd.ClipReset(w, h)
}

// checkDamage is check_damage: BUI_CHECK_DAMAGE=1 redraws a partial
// frame in full and counts the pixels the damage missed.
func (ctx *Context) checkDamage(r *gpu.Raster, w, h int) {
	on := os.Getenv("BUI_CHECK_DAMAGE")
	if on != "1" {
		return
	}
	partial := append([]uint32(nil), r.Pixels()...)
	r.BeginFrame(w, h)
	ctx.drawRegion(R(0, 0, w, h))
	r.EndFrame()
	px := r.Pixels()
	var missed int
	for i := range partial {
		if partial[i] != px[i] {
			missed++
		}
	}
	if missed != 0 {
		fmt.Fprintf(os.Stderr, "bui: damage missed %d pixels\n", missed)
	}
}

// -- the region scrollbar ---------------------------------------------

// ScrollerRects is bk_scroller_rects: the track and thumb of a scroller.
func ScrollerRects(area Rect, scroll, contentH, alpha int) (track, thumb Rect) {
	top, viewH := area.Ymin, area.H()
	minW := 5*scaleFac + 2*Px()
	maxW := 0.45*float32(Unit()) + 2*Px()
	sw := int((maxW-minW)*(float32(alpha)/255.0) + minW)
	xmax := area.Xmax - int(0.1*float32(Unit()))
	track = R(xmax-sw, top, sw, viewH)
	if contentH <= 0 {
		return track, Rect{}
	}
	scroll = clampi(scroll, 0, contentH)
	thumbMin := 30 * scaleFac
	t0 := float32(top) + float32(viewH)*float32(scroll)/float32(contentH)
	t1 := float32(top) + float32(viewH)*float32(scroll+viewH)/float32(contentH)
	if t1-t0 < thumbMin {
		t1 = clampf(t0+thumbMin, float32(top)+thumbMin, float32(top+viewH))
		t0 = clampf(t0, float32(top), float32(top+viewH)-thumbMin)
	}
	return track, R(track.Xmin, int(t0), sw, int(t1-t0))
}

// ScrollerDraw is bk_scroller_draw: view2d_scrollers_draw_ex's alpha.
func (rd *Renderer) ScrollerDraw(track, thumb Rect, alpha int, pressed bool) {
	alphaFac := (float32(alpha)/255.0)*(1.0-0.4) + 0.4
	wc := activeTheme.Scroll
	if wc.Inner[3] == 0 {
		wc.Inner[3] = uint8(0.25 * float32(alpha))
	} else {
		wc.Inner[3] = uint8(float32(wc.Inner[3]) * alphaFac)
	}
	wc.Item[3] = uint8(float32(wc.Item[3]) * alphaFac)
	wc.Outline[3] = 0 // also disables the emboss
	rd.WidgetScroll(&wc, track, thumb, pressed)
}

func (ctx *Context) regionScrollRects() (track, thumb Rect) {
	area := R(0, ctx.HeaderH, ctx.WinW, ctx.WinH-ctx.HeaderH)
	return ScrollerRects(area, ctx.ScrollY, ctx.ContentH, ctx.ScrollAlpha)
}

// regionTrack is region_track: the scrollbar's track, empty when the
// content fits.
func (ctx *Context) regionTrack() Rect {
	if ctx.ContentH > ctx.WinH-ctx.HeaderH {
		track, _ := ctx.regionScrollRects()
		return track
	}
	return Rect{}
}

// RegionScrollUpdateAlpha is region_scroll_update_alpha: the scrollbar
// fades with the pointer's distance from it.
func (ctx *Context) RegionScrollUpdateAlpha(x, y int) int {
	top := ctx.HeaderH
	if ctx.ContentH <= ctx.WinH-top {
		return 0
	}
	track, _ := ctx.regionScrollRects()
	dx := 0
	if x < track.Xmin {
		dx = track.Xmin - x
	} else if x > track.Xmax {
		dx = x - track.Xmax
	}
	alpha := 1 - clampf(float32(dx)/(26*scaleFac), 0, 1)
	if y < top {
		alpha = 0
	}
	a := int(alpha * 255)
	if a == ctx.ScrollAlpha {
		return 0
	}
	full := int(0.45*float32(Unit())+2*Px()) + Unit()
	ctx.ScrollAlpha = a
	ctx.dirtyRect(R(ctx.WinW-full, top, full, ctx.WinH-top))
	return 1
}
