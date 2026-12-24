//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"
	"image"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/metal"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

// Window owns an NSWindow and its layer-hosting content view on the main thread.
type Window struct {
	app                            *Application
	backend                        *metal.Backend
	metalLayer                     objc.ID
	command                        bool
	marked, selected               textRange
	id, view, layer                objc.ID
	ctx                            *rasm.Context
	prev                           rasm.Host
	cb                             rasm.WindowCallbacks
	raster                         *gpu.Raster
	width, height, frames          int
	scale                          float64
	running, controlClick, drawing bool
	open, frame, vsync             atomic.Bool
	unpaced                        bool
	pending, quit                  atomic.Bool
	link                           displayLink
	video                          coreVideo
	mu                             sync.Mutex
	timers                         []*timer
}

// NewWindow creates a hidden window with its initial content size in points.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return NewApplication().NewWindow(title, ctx, width, height)
}

// Show orders the window front and requests a frame.
func (w *Window) Show() {
	if !w.IsOpen() {
		return
	}

	defer pool()()

	send(w.app.id, "activateIgnoringOtherApps:", true)
	send(w.id, "makeKeyAndOrderFront:", 0)
	w.Request()
}

// Close closes the native window without invoking the user close veto.
func (w *Window) Close() {
	if w.IsOpen() {
		defer pool()()

		send(w.id, "close")
		w.closed()
	}
}

// Free releases native resources and restores the context's previous host.
func (w *Window) Free() {
	if w.id == 0 {
		return
	}

	defer pool()()

	w.Close()
	w.video.close()
	w.detachMetal()
	send(w.id, "setDelegate:", 0)
	send(w.id, "makeFirstResponder:", 0)
	send(w.id, "setContentView:", 0)
	send(w.id, "release")

	w.id, w.view, w.layer = 0, 0, 0

	if w.ctx.Host == w {
		w.ctx.SetHost(w.prev)
	}

	w.app.Close()
}

// IsOpen reports whether the window can receive events.
func (w *Window) IsOpen() bool {
	return w.open.Load()
}

// Data returns the host window.
func (w *Window) Data() any {
	return w
}

// Handle returns AppKit's window number, not an object pointer.
func (w *Window) Handle() uint32 {
	if !w.IsOpen() {
		return 0
	}

	return get[uint32](w.id, "windowNumber")
}

// SetTitle replaces the title bar text.
func (w *Window) SetTitle(title string) {
	defer pool()()

	send(w.id, "setTitle:", str(title))
}

// SetSize changes the content dimensions in points.
func (w *Window) SetSize(width, height int) {
	if !w.IsOpen() {
		return
	}

	defer pool()()

	send(w.id, "setContentSize:", point{float64(max(1, width)), float64(max(1, height))})
	w.syncSize()
}

// Resize changes the drawable dimensions in points.
func (w *Window) Resize(width, height int) {
	w.SetSize(width, height)
}

// Size returns the drawable dimensions in pixels.
func (w *Window) Size() (int, int) {
	return w.GetSize()
}

// GetSize returns zero dimensions for a closed window.
func (w *Window) GetSize() (int, int) {
	if !w.IsOpen() {
		return 0, 0
	}

	return w.width, w.height
}

// Raster returns the software backing buffer.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer returns the context's drawing state.
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// RendererName identifies the active presenter after any fallback.
func (w *Window) RendererName() string {
	if w.backend != nil {
		return selection.Metal
	}

	return selection.Software
}

// Frames counts submitted layer images.
func (w *Window) Frames() int {
	return w.frames
}

// SetCallbacks replaces the window event handlers.
func (w *Window) SetCallbacks(cb rasm.WindowCallbacks) {
	w.cb = cb
}

// SetProgress shows the latest window's progress on the application Dock badge.
func (w *Window) SetProgress(state int, value float32) bool {
	if !w.IsOpen() || !get[bool](class("NSThread"), "isMainThread") {
		return false
	}

	defer pool()()

	tile := send(w.app.id, "dockTile")
	if tile == 0 {
		return false
	}

	percent := strconv.Itoa(int(scalar.ClampF(value, 0, 1)*100+0.5)) + "%"

	var badge objc.ID

	switch state {
	case desktop.None:
	case desktop.Normal:
		badge = str(percent)
	case desktop.Indeterminate:
		badge = str("…")
	case desktop.Paused:
		badge = str("Ⅱ " + percent)
	case desktop.Error:
		badge = str("! " + percent)
	default:
		return false
	}

	send(tile, "setBadgeLabel:", badge)

	w.app.badgeOwner = w
	if state == desktop.None {
		w.app.badgeOwner = nil
	}

	return true
}

// WM applies supported AppKit window hints in points.
func (w *Window) WM(key string, a, b float64) {
	if !w.IsOpen() {
		return
	}

	defer pool()()

	switch key {
	case "minsize":
		send(w.id, "setContentMinSize:", point{a, b})
	case "maxsize":
		send(w.id, "setContentMaxSize:", point{a, b})
	case "alpha":
		send(w.id, "setAlphaValue:", a)
	case "focus", "lift":
		w.Show()
	case "lower":
		send(w.id, "orderBack:", 0)
	case "state":
		switch a {
		case 1:
			send(w.id, "miniaturize:", 0)
		case 2:
			send(w.id, "orderOut:", 0)
		default:
			w.Show()

			if get[bool](w.id, "isZoomed") != (a == 3) {
				send(w.id, "zoom:", 0)
			}
		}
	}
}

// WMGet reads the display scale and current screen size.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	if !w.IsOpen() {
		return 0, 0, false
	}

	switch key {
	case "scale":
		return w.scale, w.scale, true
	case "screen":
		r := get[rect](send(w.id, "screen"), "frame")

		return r.W * w.scale, r.H * w.scale, true
	case "pointer":
		return float64(w.ctx.PointerX), float64(w.ctx.PointerY), true
	}

	return 0, 0, false
}

// ClipGet reads plain UTF-8 text from the general pasteboard.
func (w *Window) ClipGet() (string, bool) {
	defer pool()()

	return readPasteboard(send(class("NSPasteboard"), "generalPasteboard"))
}

// ClipSet replaces the general pasteboard with plain text.
func (w *Window) ClipSet(s string) {
	defer pool()()

	writePasteboard(send(class("NSPasteboard"), "generalPasteboard"), s)
}

// SetCursor selects the closest standard AppKit cursor.
func (w *Window) SetCursor(cursor int) {
	name := "arrowCursor"

	switch cursor {
	case input.CursorEW:
		name = "resizeLeftRightCursor"
	case input.CursorNS:
		name = "resizeUpDownCursor"
	case input.CursorText:
		name = "IBeamCursor"
	case input.CursorHand:
		name = "pointingHandCursor"
	case input.CursorCrosshair:
		name = "crosshairCursor"
	case input.CursorMove:
		name = "openHandCursor"
	case input.CursorNotAllowed:
		name = "operationNotAllowedCursor"
	}

	send(send(class("NSCursor"), name), "set")
}

// Warp leaves the system pointer in place.
func (w *Window) Warp(int, int) {}

// CanSchedule reports whether the window can run timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After queues a one-shot callback on the main thread.
func (w *Window) After(delay time.Duration, fn func()) rasm.Timer {
	w.mu.Lock()

	if !w.IsOpen() || fn == nil {
		w.mu.Unlock()

		return nil
	}

	t := &timer{app: w.app, due: time.Now().Add(delay), fn: fn}

	w.timers = append(w.timers, t)
	w.mu.Unlock()
	w.app.wake()

	return t
}

// Request coalesces redraws, including those from worker goroutines.
func (w *Window) Request() {
	if w.IsOpen() && !w.pending.Swap(true) {
		w.app.wake()
	}
}

// SetVSync changes animation pacing and Metal display synchronization on the main thread.
func (w *Window) SetVSync(on bool) bool {
	w.unpaced = !on
	if !on {
		w.stopDisplayLink()
		w.app.wake()
	}

	if w.metalLayer != 0 {
		send(w.metalLayer, "setDisplaySyncEnabled:", on)
	}

	return true
}

// VSync reports whether the window paces animations.
func (w *Window) VSync() bool {
	return !w.unpaced
}

// RequestFrame schedules a frame callback with optional display pacing.
func (w *Window) RequestFrame(vsync bool) {
	if !w.IsOpen() {
		return
	}

	w.vsync.Store(vsync)
	w.frame.Store(true)
	w.pending.Store(true)
	w.app.wake()
}

// Run processes application events until this window closes or quits.
func (w *Window) Run() error {
	return w.RunFor(0)
}

// RunFor limits the event loop duration when d is positive.
func (w *Window) RunFor(d time.Duration) error {
	if w.running || w.app == nil {
		return nil
	}

	w.running = true
	w.quit.Store(false)

	var failure error

	prev := w.app.failLoop

	w.app.failLoop = func(err error) {
		if failure == nil {
			failure = err

			w.Quit()
		}
	}

	defer func() {
		w.app.failLoop = prev
		w.app.Close()

		w.running = false

		for _, win := range w.app.windows {
			win.stopDisplayLink()
		}
	}()

	var end time.Time

	if d > 0 {
		end = time.Now().Add(d)
	}

	for w.IsOpen() && !w.quit.Load() {
		if d > 0 && !time.Now().Before(end) {
			break
		}

		w.processEvents(end)
	}

	return failure
}

// Running reports whether the window owns the application loop.
func (w *Window) Running() bool {
	return w.running
}

// Quit unwinds the loop without destroying the window.
func (w *Window) Quit() {
	w.quit.Store(true)
	w.app.wake()
}

// Pump drains available events and returns the open window count.
func (w *Window) Pump() int {
	if w.app == nil || w.app.id == 0 {
		return 0
	}

	if !w.running {
		w.processEvents(time.Now())
	}

	return len(w.app.windows)
}

// Present records a Metal submission or displays a software raster through Core Graphics.
func (w *Window) Present(_ []image.Rectangle, r *gpu.Raster) error {
	if !w.IsOpen() || r == nil || r.Width() == 0 || r.Height() == 0 {
		return nil
	}

	defer pool()()

	if w.backend != nil && r == w.raster {
		if err := w.backend.Err(); err != nil {
			w.fallback()

			return err
		}

		if !w.backend.Presented() {
			w.ctx.FullDirty = true
			w.Request()

			return nil
		}

		send(w.metalLayer, "setHidden:", false)

		w.frames++

		return nil
	}

	return w.presentRaster(r)
}

// RenderNow repaints the entire window synchronously.
func (w *Window) RenderNow() error {
	return w.render(true)
}

func (w *Window) closed() {
	if !w.open.Swap(false) {
		return
	}

	delete(w.app.windows, w.view)

	if w.ctx.OnHostClosed != nil {
		w.ctx.OnHostClosed()
	}

	send(w.view, "setRasmOwner:", objc.ID(0))

	if w.app.badgeOwner == w {
		send(send(w.app.id, "dockTile"), "setBadgeLabel:", objc.ID(0))

		w.app.badgeOwner = nil
	}

	w.stopDisplayLink()
	w.mu.Lock()

	w.timers = nil
	w.mu.Unlock()
	w.app.wake()
}

func (w *Window) syncSize() {
	bounds := get[rect](w.view, "bounds")
	scale := max(1, get[float64](w.id, "backingScaleFactor"))
	w.updateBacking(bounds, scale)
}

func (w *Window) updateBacking(bounds rect, scale float64) {
	w.width = max(1, int(bounds.W*scale))
	w.height = max(1, int(bounds.H*scale))

	if w.metalLayer != 0 {
		w.resizeMetal(bounds, scale)
	}

	if scale != w.scale {
		w.scale = scale
		send(w.layer, "setContentsScale:", scale)
		w.ctx.SetScale(float32(scale))
	}

	w.Request()
}

func (w *Window) pace(start time.Time) {
	if !w.IsOpen() || !w.pending.Load() || !w.paced() {
		w.stopDisplayLink()

		return
	}

	if w.link.id == 0 && w.link.interval == 0 {
		w.startDisplayLink()
	}

	if w.link.interval > 0 {
		w.link.next = start.Add(w.link.interval)
	}
}

func (w *Window) startDisplayLink() {
	screen := send(w.id, "screen")
	if screen == 0 {
		screen = send(class("NSScreen"), "mainScreen")
	}

	number := send(send(screen, "deviceDescription"), "objectForKey:", str("NSScreenNumber"))

	w.link = w.video.startLink(w.app, get[uint32](number, "unsignedIntValue"))

	if w.link.id != 0 {
		return
	}

	var hz int

	if get[bool](screen, "respondsToSelector:", objc.RegisterName("maximumFramesPerSecond")) {
		hz = get[int](screen, "maximumFramesPerSecond")
	}

	if hz <= 0 {
		hz = 30
	}

	w.link.interval = time.Second / time.Duration(hz)
}

func (w *Window) frameReady(now time.Time) bool {
	if w.link.id != 0 {
		return w.link.pulse.Load() || !w.paced()
	}

	return !now.Before(w.link.next) || !w.paced()
}

func (w *Window) paced() bool {
	if w.unpaced {
		return false
	}

	if w.frame.Load() {
		return w.vsync.Load()
	}

	return w.ctx.Animating()
}

func (w *Window) stopDisplayLink() {
	if w.link.id != 0 {
		w.video.stop(w.link.id)
		w.video.release(w.link.id)
	}

	w.link = displayLink{}
}

func (w *Window) editor() *text.Editor {
	if !w.ctx.IME.TextFocus() {
		return nil
	}

	if e, ok := w.ctx.Focus.Widget.(interface{ ActiveEdit() *text.Editor }); ok {
		return e.ActiveEdit()
	}

	return nil
}

func (w *Window) dispatchMouse(e objc.ID, x, y int, flags uint64) {
	mods := modifiers(flags)
	ctx := w.ctx

	switch get[int](e, "type") {
	case 1:
		w.controlClick = flags&(1<<18) != 0
		if w.controlClick {
			ctx.ContextMenu(x, y, mods&^input.Ctrl)

			return
		}

		ctx.Press(x, y, mods|input.Button1)
	case 2:
		if w.controlClick {
			w.controlClick = false

			ctx.Button(x, y, 3, true, mods&^input.Ctrl)

			return
		}

		ctx.Release(x, y, mods)
	case 3:
		ctx.ContextMenu(x, y, mods)
	case 4:
		ctx.Button(x, y, 3, true, mods)
	case 5:
		ctx.Motion(x, y, mods)
	case 7:
		ctx.Motion(x, y, mods|input.Button3)
	case 6:
		if w.controlClick {
			ctx.Motion(x, y, mods&^input.Ctrl|input.Button3)

			return
		}

		ctx.Motion(x, y, mods|input.Button1)
	case 9:
		ctx.Motion(-100000, -100000, mods)
	case 22:
		dx, dy := get[float64](e, "scrollingDeltaX"), get[float64](e, "scrollingDeltaY")
		if get[bool](e, "hasPreciseScrollingDeltas") {
			dx, dy = dx/40, dy/40
		}

		ctx.Scroll(x, y, float32(-dx), float32(dy), mods)
	case 25, 26:
		ctx.Button(x, y, 2, get[int](e, "type") == 26, mods)
	case 27:
		ctx.Motion(x, y, mods|input.Button2)
	}
}

func (w *Window) processEvents(deadline time.Time) {
	defer pool()()

	for _, win := range w.app.windows {
		win.tick(time.Now())
	}

	send(w.app.id, "updateWindows")
	send(class("CATransaction"), "flush")

	// Arm before checking work so concurrent requests cannot miss the wait.
	w.app.waiting.Store(true)
	defer w.app.waiting.Store(false)

	if !w.IsOpen() || w.quit.Load() {
		return
	}

	for _, win := range w.app.windows {
		deadline = win.deadline(deadline)
	}

	until := send(class("NSDate"), "distantFuture")
	if !deadline.IsZero() {
		until = send(class("NSDate"), "dateWithTimeIntervalSinceNow:", max(0, time.Until(deadline).Seconds()))
	}

	for range 128 {
		event := send(w.app.id, "nextEventMatchingMask:untilDate:inMode:dequeue:", ^uint64(0), until, w.app.mode, true)
		w.app.waiting.Store(false)

		if event == 0 || event == w.app.wakeEvent {
			break
		}

		if get[int](event, "type") == 11 && get[uint64](event, "modifierFlags")&(1<<20) != 0 {
			send(send(send(event, "window"), "firstResponder"), "keyUp:", event)
		} else {
			send(w.app.id, "sendEvent:", event)
		}

		if !w.IsOpen() || w.quit.Load() {
			break
		}

		until = 0
	}
}

func (w *Window) deadline(end time.Time) time.Time {
	if w.pending.Load() {
		now := time.Now()
		if w.frameReady(now) {
			return now
		}

		if next := w.link.next; !next.IsZero() && (end.IsZero() || next.Before(end)) {
			end = next
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	for _, t := range w.timers {
		if t.stopped.Load() {
			return time.Now()
		}

		if end.IsZero() || t.due.Before(end) {
			end = t.due
		}
	}

	return end
}

func (w *Window) ready(now time.Time) []*timer {
	w.mu.Lock()
	defer w.mu.Unlock()

	var due []*timer

	keep := w.timers[:0]

	for _, t := range w.timers {
		if t.stopped.Load() {
			continue
		}

		if t.due.After(now) {
			keep = append(keep, t)
		} else {
			due = append(due, t)
		}
	}

	clear(w.timers[len(keep):])

	w.timers = keep

	return due
}

func (w *Window) tick(now time.Time) {
	for _, t := range w.ready(now) {
		if w.IsOpen() && !t.stopped.Swap(true) {
			t.fn()
		}
	}

	if !w.IsOpen() || !w.pending.Load() || !w.frameReady(now) {
		return
	}

	if w.link.pulse != nil {
		w.link.pulse.Store(false)
	}

	accelerated := w.backend != nil
	if err := w.render(w.frames == 0); err != nil {
		if w.app.failLoop != nil && (!accelerated || w.backend != nil) {
			w.app.failLoop(err)

			return
		}

		w.ctx.ReportRenderError(err)
	}
}

func (w *Window) attachMetal() error {
	defer pool()()

	backend, err := metal.New()
	if err != nil {
		return err
	}

	layer := send(class("CAMetalLayer"), "layer")
	if layer == 0 {
		backend.Close()

		return errors.New("cocoa: CAMetalLayer unavailable")
	}

	w.metalLayer = layer
	w.backend = backend
	backend.AttachLayer(layer)
	w.resizeMetal(get[rect](w.view, "bounds"), w.scale)
	send(w.layer, "addSublayer:", layer)
	w.raster.AttachSink(backend.Sink())

	return nil
}

func (w *Window) resizeMetal(bounds rect, scale float64) {
	tx := class("CATransaction")
	send(tx, "begin")
	send(tx, "setDisableActions:", true)
	send(w.metalLayer, "setFrame:", bounds)
	send(w.metalLayer, "setContentsScale:", scale)
	send(w.metalLayer, "setDrawableSize:", point{float64(w.width), float64(w.height)})
	send(tx, "commit")
}

func (w *Window) detachMetal() {
	if w.backend == nil {
		return
	}

	w.raster.DetachSink()
	send(w.metalLayer, "removeFromSuperlayer")

	w.metalLayer = objc.ID(0)
	w.backend.Close()

	w.backend = nil
}

func (w *Window) presentRaster(r *gpu.Raster) error {
	if w.metalLayer != 0 {
		send(w.metalLayer, "setHidden:", true)
	}

	pixels := r.Pixels()
	data := send(class("NSData"), "dataWithBytes:length:", &pixels[0], len(pixels)*4)
	g := &w.app.cg
	provider := g.provider(data)

	defer g.releaseProvider(provider)

	space := g.createRGB()

	defer g.releaseRGB(space)

	const littleEndianSkipFirst = 2<<12 | 6

	img := g.image(r.Width(), r.Height(), 8, 32, r.Width()*4, space, littleEndianSkipFirst, provider, 0, false, 0)

	if img == 0 {
		return errors.New("cocoa: cannot create frame image")
	}

	defer g.releaseImage(img)

	transaction := class("CATransaction")
	send(transaction, "begin")
	send(transaction, "setDisableActions:", true)
	send(w.layer, "setContents:", img)
	send(transaction, "commit")

	w.frames++

	return nil
}

func (w *Window) fallback() {
	w.detachMetal()

	w.ctx.FullDirty = true
	w.Request()
}

func (w *Window) render(full bool) error {
	if !w.IsOpen() || w.drawing {
		return nil
	}

	w.drawing = true

	start := time.Now()

	defer pool()()
	defer func() { w.drawing = false }()

	w.pending.Store(false)

	if w.cb.OnFrame != nil && w.frame.Swap(false) {
		w.cb.OnFrame(w.cb.Data, w)
	}

	if !w.IsOpen() {
		return nil
	}

	if w.raster.Width() != w.width || w.raster.Height() != w.height {
		full = true
	}

	n, err := w.ctx.Render(w.raster, w.width, w.height, full)
	if err != nil {
		if w.backend != nil {
			w.fallback()
		}
	} else if n != 0 || full {
		err = w.Present(nil, w.raster)
	}

	if w.ctx.Animating() || (w.frame.Load() && w.cb.OnFrame != nil) {
		w.Request()
	}

	w.pace(start)

	return err
}
