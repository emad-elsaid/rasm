//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/metal"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/internal/desktop"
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

// NewWindow opens a window on this application's loop.
func (app *Application) NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return app.NewWindowWithRenderer(title, ctx, width, height, "")
}

// NewWindowWithRenderer selects a renderer for this window instead of the environment default.
func (app *Application) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	if ctx == nil {
		return nil, errors.New("cocoa: missing context")
	}

	if err := app.start(); err != nil {
		return nil, err
	}

	defer app.Close()

	if len(app.windows) == 0 {
		app = app.activeLoop()
	}

	renderer, err := selection.ResolveRenderer(name, selection.Cocoa, RendererCandidates())
	if err != nil {
		return nil, err
	}

	w, err := app.openWindow(title, ctx, width, height)
	if err != nil {
		return nil, err
	}

	if renderer.Name == selection.Metal {
		err = w.attachMetal()
		if err != nil && renderer.Mode == selection.Metal {
			w.Free()

			return nil, err
		}

		ctx.ReportRenderError(err)
	}

	return w, nil
}

func (app *Application) activeLoop() *Application {
	defer pool()()

	windows := send(app.id, "windows")
	viewType := class(viewClass())

	for i := range get[int](windows, "count") {
		view := send(send(windows, "objectAtIndex:", i), "contentView")
		if get[bool](view, "isKindOfClass:", viewType) {
			if w := windowFor(view); w != nil {
				return w.app
			}
		}
	}

	return app
}

func (app *Application) openWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	defer pool()()

	frame := rect{W: float64(max(1, width)), H: float64(max(1, height))}
	id := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 15, 2, false)

	if id == 0 {
		return nil, errors.New("cocoa: cannot allocate window")
	}

	send(id, "setReleasedWhenClosed:", false)

	w := &Window{app: app, id: id, ctx: ctx, prev: ctx.Host}
	if err := w.video.load(); err != nil {
		send(id, "release")

		return nil, err
	}

	send(id, "setAcceptsMouseMovedEvents:", true)
	send(id, "center")

	view := send(send(class(viewClass()), "alloc"), "initWithFrame:", frame)
	layer := send(class("CALayer"), "layer")
	send(view, "setLayer:", layer)
	send(view, "setWantsLayer:", true)
	send(id, "setContentView:", view)
	send(id, "setDelegate:", view)
	send(id, "makeFirstResponder:", view)
	track(view)
	send(view, "release")

	w.view, w.layer = view, layer

	block := objc.NewBlock(func(objc.Block) *Window { return w })
	send(view, "setRasmOwner:", objc.ID(block))
	block.Release()

	app.windows[view] = w
	w.open.Store(true)
	ctx.SetHost(w)
	w.SetTitle(title)
	w.syncSize()

	w.raster = gpu.NewRaster(w.width, w.height)

	return w, nil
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

	percent := strconv.Itoa(int(rasm.ClampF(value, 0, 1)*100+0.5)) + "%"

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
