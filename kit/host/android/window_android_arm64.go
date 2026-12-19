// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"image"
	"sync/atomic"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// Window keeps one context alive across Activity and surface recreation.
type Window struct {
	kit.NoHost
	ctx                            *kit.Context
	prev                           kit.Host
	cb                             kit.WindowCallbacks
	raster                         *gpu.Raster
	screen, content, view, insets  image.Rectangle
	frames                         int
	lastErr                        error
	timers                         []*timer
	imeTimer                       kit.Timer
	editor                         *kit.Base
	previousText                   []rune
	contacts, generation           uint32
	active, running, full, ime     bool
	requested, frame, quit, closed atomic.Bool
}

// NewWindow claims the Activity for ctx until Free.
func NewWindow(ctx *kit.Context) (*Window, error) {
	if ctx == nil || !Supported() || !claimed.CompareAndSwap(false, true) {
		return nil, kit.ErrNoHost
	}
	w := &Window{ctx: ctx, prev: ctx.Host}
	ctx.SetHost(w)

	return w, nil
}

// Data returns the window bound to the context.
func (w *Window) Data() any {
	return w
}

// Show requests the first frame when the surface is available.
func (w *Window) Show() {
	w.full = true
	w.Request()
}

// Close stops event delivery without freeing the context.
func (w *Window) Close() {
	if !w.closed.Swap(true) {
		w.Quit()
		w.cancelTouches()
		w.stopKeyboard()
		w.ctx.SetHost(w.prev)
		w.timers = nil
	}
}

// Free releases the logical window and its software frame.
func (w *Window) Free() {
	w.Close()
	if w.ctx != nil {
		w.ctx = nil
		w.raster = nil
		claimed.Store(false)
	}
}

// IsOpen remains true during temporary surface loss.
func (w *Window) IsOpen() bool {
	return !w.closed.Load()
}

// Running reports whether the UI loop is dispatching events.
func (w *Window) Running() bool {
	return w.running
}

// Size returns the drawable content size in physical pixels.
func (w *Window) Size() (int, int) {
	return w.view.Dx(), w.view.Dy()
}

// ContentRect returns the region available to widgets in native surface pixels.
func (w *Window) ContentRect() image.Rectangle {
	return w.view
}

// GetSize returns the current drawable content size.
func (w *Window) GetSize() (int, int) {
	return w.Size()
}

// Resize is ignored because Android owns the surface dimensions.
func (*Window) Resize(int, int) {}

// SetSize is ignored because Android owns window placement.
func (*Window) SetSize(int, int) {}

// SetTitle leaves the manifest label in place.
func (*Window) SetTitle(string) {}

// Raster returns the current content raster, or nil before the first frame.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer returns the context's drawing state.
func (w *Window) Renderer() *kit.Renderer {
	return w.ctx.RD
}

// SetCallbacks replaces application window callbacks.
func (w *Window) SetCallbacks(cb kit.WindowCallbacks) {
	w.cb = cb
}

// Handle returns zero because the native window stays on the Activity thread.
func (*Window) Handle() uint32 {
	return 0
}

// Frames counts buffers successfully posted by Android.
func (w *Window) Frames() int {
	return w.frames
}

// RendererName identifies the CPU renderer.
func (*Window) RendererName() string {
	return selection.Software
}

// GPUErr reports the last presentation failure.
func (w *Window) GPUErr() error {
	return w.lastErr
}

// WM ignores desktop window manager commands.
func (*Window) WM(string, float64, float64) {}

// WMGet reports desktop window manager properties as unavailable.
func (*Window) WMGet(string) (float64, float64, bool) {
	return 0, 0, false
}

// SetProgress reports that desktop progress indicators are unavailable.
func (*Window) SetProgress(int, float32) bool {
	return false
}

// Request coalesces redraws and wakes the owner even from image workers.
func (w *Window) Request() {
	if w.IsOpen() && !w.requested.Swap(true) {
		notify(events[1], make([]byte, 32))
	}
}

// RequestFrame asks for a frame callback on the next drawable surface.
func (w *Window) RequestFrame(bool) {
	w.frame.Store(true)
	w.Request()
}

// RenderNow requests a full redraw, deferring while a buffer is in flight.
func (w *Window) RenderNow() {
	w.full = true
	w.Request()
	w.draw()
}

// Present publishes a complete RGBA buffer for the Activity looper.
func (w *Window) Present(_ []kit.Rect, r *gpu.Raster) {
	if !w.IsOpen() || r == nil || w.view.Empty() || ready.Load() != 0 {
		return
	}
	width, height := w.screen.Dx(), w.screen.Dy()
	if r.Width() != w.view.Dx() || r.Height() != w.view.Dy() {
		return
	}
	n := width * height * 4
	if len(pixels) != n {
		pixels = make([]byte, n)
	} else if w.screen != w.view {
		clear(pixels)
	}

	src := r.Pixels()
	for y := range r.Height() {
		start := ((y+w.view.Min.Y)*width + w.view.Min.X) * 4

		dst := pixels[start : start+r.Width()*4]
		for x, p := range src[y*r.Width() : (y+1)*r.Width()] {
			dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = byte(p>>16), byte(p>>8), byte(p), 255
		}
	}
	ready.Store(uint64(height)<<32 | uint64(width))
	notify(wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})
}

func (w *Window) draw() {
	if !w.IsOpen() || !w.active || w.view.Empty() || ready.Load() != 0 {
		return
	}
	if !w.requested.Swap(false) && !w.full {
		return
	}
	if w.frame.Swap(false) && w.cb.OnFrame != nil {
		w.cb.OnFrame(w.cb.Data, w)
	}
	if !w.IsOpen() || w.quit.Load() {
		return
	}

	width, height := w.Size()
	if w.raster == nil || w.raster.Width() != width || w.raster.Height() != height {
		w.raster = gpu.NewRaster(width, height)
		w.full = true
	}
	full := w.full
	w.full = false
	if w.ctx.Render(w.raster, width, height, full) != 0 || full {
		w.Present(nil, w.raster)
	}
	w.syncKeyboard()
}
