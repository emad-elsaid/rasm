// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"sync/atomic"
	"time"
	"unicode/utf16"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/input"
	"golang.org/x/sys/unix"
)

// Window keeps one context alive across Activity and surface recreation.
type Window struct {
	rasm.NoHost
	*Activity
	trace                          func(string)
	ctx                            *rasm.Context
	prev                           rasm.Host
	cb                             rasm.WindowCallbacks
	raster                         *gpu.Raster
	backend                        gpu.AndroidSurface
	rendererName                   string
	auto                           bool
	readback                       bool
	borrowed                       uintptr
	screen, content, view, insets  image.Rectangle
	frames                         int
	timers                         []*timer
	imeTimer                       rasm.Timer
	editor                         *rasm.Base
	previousText                   []rune
	contacts, generation           uint32
	active, running, full, ime     bool
	retrying                       bool
	requested, frame, quit, closed atomic.Bool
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

// Free releases the logical window and its rendering resources.
func (w *Window) Free() {
	w.Close()

	if w.ctx != nil {
		w.releaseGPU()

		w.ctx = nil
		w.raster = nil

		w.claimed.Store(false)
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
func (w *Window) Size() (width, height int) {
	return w.view.Dx(), w.view.Dy()
}

// ContentRect returns the region available to widgets in native surface pixels.
func (w *Window) ContentRect() image.Rectangle {
	return w.view
}

// GetSize returns the current drawable content size.
func (w *Window) GetSize() (width, height int) {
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
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// SetCallbacks replaces application window callbacks.
func (w *Window) SetCallbacks(cb rasm.WindowCallbacks) {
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

// RendererName identifies the active renderer.
func (w *Window) RendererName() string {
	if w.backend != nil {
		return w.rendererName
	}

	return selection.Software
}

// WM ignores desktop window manager commands.
func (*Window) WM(string, float64, float64) {}

// WMGet reports desktop window manager properties as unavailable.
func (*Window) WMGet(string) (a, b float64, ok bool) {
	return 0, 0, false
}

// SetProgress reports that desktop progress indicators are unavailable.
func (*Window) SetProgress(int, float32) bool {
	return false
}

// Request coalesces redraws and wakes the owner even from image workers.
func (w *Window) Request() {
	if w.IsOpen() && !w.requested.Swap(true) {
		w.notify(w.events[1], make([]byte, 32))
	}
}

// RequestFrame asks for a frame callback on the next drawable surface.
func (w *Window) RequestFrame(bool) {
	w.frame.Store(true)
	w.Request()
}

// RenderNow requests a full redraw, deferring while a buffer is in flight.
func (w *Window) RenderNow() error {
	w.full = true
	w.Request()

	return w.draw()
}

// Present publishes a complete RGBA buffer for the Activity looper.
func (w *Window) Present(_ []image.Rectangle, r *gpu.Raster) error {
	if !w.IsOpen() || r == nil || w.view.Empty() || w.ready.Load() != 0 {
		return nil
	}

	width, height := w.screen.Dx(), w.screen.Dy()
	if r.Width() != w.view.Dx() || r.Height() != w.view.Dy() {
		return nil
	}

	if w.backend != nil && w.backend.SurfaceAttached() {
		return w.presentDirect(r)
	}

	if width <= 0 || height <= 0 || width > math.MaxInt32 || height > math.MaxInt32 {
		return errors.New("android: invalid surface dimensions")
	}

	if width > math.MaxInt/4/height {
		return errors.New("android: surface too large")
	}

	n := width * height * 4
	if len(w.pixels) != n {
		if err := resizeBuffer(&w.pixels, n); err != nil {
			return err
		}
	} else if w.screen != w.view {
		clear(w.pixels)
	}

	src := r.Pixels()
	if w.backend != nil && r == w.raster {
		if err := w.backend.ReadFrame(src); err != nil {
			return err
		}
	}

	for y := range r.Height() {
		start := ((y+w.view.Min.Y)*width + w.view.Min.X) * 4

		dst := w.pixels[start : start+r.Width()*4]
		for x, p := range src[y*r.Width() : (y+1)*r.Width()] {
			dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = byte(p>>16&255), byte(p>>8&255), byte(p&255), 255
		}
	}

	w.ready.Store(uint64(height)<<32 | uint64(width))

	if err := signal(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0}); err != nil {
		w.ready.Store(0)

		return err
	}

	return nil
}

// ClipGet reads plain text from Android's first clipboard item.
func (w *Window) ClipGet() (string, bool) {
	if !w.clip(1, nil) {
		return "", false
	}

	return string(decodeText(w.clipText, int(w.clipLength))), true
}

// ClipSet publishes plain text within Android's Binder transaction limit.
func (w *Window) ClipSet(text string) {
	if len(text) > 3*clipLimit {
		return
	}

	w.clip(2, utf16.Encode([]rune(text)))
}

// CanSchedule reports whether the owner accepts timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After runs fn from the UI loop once the delay elapses.
func (w *Window) After(delay time.Duration, fn func()) rasm.Timer {
	t := &timer{time.Now().Add(delay), fn}
	if w.IsOpen() && fn != nil {
		w.timers = append(w.timers, t)
	}

	return t
}

// Quit wakes a blocked loop without destroying the Activity.
func (w *Window) Quit() {
	if !w.quit.Swap(true) {
		w.notify(w.events[1], make([]byte, 32))
	}
}

// Run dispatches Android events until Quit or Close.
func (w *Window) Run() error {
	return w.RunFor(0)
}

// RunFor dispatches events for at most d, or indefinitely for nonpositive d.
func (w *Window) RunFor(d time.Duration) error {
	if w.running || !w.IsOpen() {
		return nil
	}

	w.running = true

	defer func() {
		w.running = false
	}()

	w.quit.Store(false)

	if d > 0 {
		defer w.After(d, w.Quit).Stop()
	}

	for !w.quit.Load() && w.IsOpen() {
		if err := w.tick(); err != nil {
			return err
		}

		if w.quit.Load() || !w.IsOpen() {
			break
		}

		fd := []unix.PollFd{{Fd: w.events[0], Events: unix.POLLIN}}
		if _, err := unix.Poll(fd, w.timeout()); err != nil && err != unix.EINTR {
			return err
		}
	}

	return nil
}

// Pump dispatches a nonblocking event batch and reports whether the window is open.
func (w *Window) Pump() int {
	if !w.running && w.IsOpen() {
		w.ctx.ReportRenderError(w.tick())
	}

	if w.IsOpen() {
		return 1
	}

	return 0
}

func (w *Window) presentDirect(r *gpu.Raster) error {
	if r != w.raster || w.borrowed == 0 {
		return errors.New("android: no frame for the borrowed surface")
	}

	if err := w.backend.Present(); err != nil {
		return err
	}

	w.dispatch(6, 0, 0, 0)

	return nil
}

func (w *Window) draw() error {
	if !w.IsOpen() || !w.active || w.view.Empty() {
		return nil
	}

	if w.retrying || w.ready.Load() != 0 {
		return nil
	}

	if !w.requested.Swap(false) && !w.full {
		return nil
	}

	if w.frame.Swap(false) && w.cb.OnFrame != nil {
		w.cb.OnFrame(w.cb.Data, w)
	}

	if !w.IsOpen() || w.quit.Load() {
		return nil
	}

	if w.backend == nil {
		return w.renderFrame()
	}

	p := w.borrowSurface()
	if p == 0 {
		return nil
	}

	w.borrowed = p
	defer w.finishSurface(p)

	if !w.readback {
		attached := w.backend.SurfaceAttached()
		if err := w.backend.SetAndroidWindow(p, w.screen.Size(), w.view.Min); err != nil {
			w.useReadback(err)
		} else if !attached && w.trace != nil {
			w.trace("presentation zero-copy")
		}
	}

	return w.renderFrame()
}

func (w *Window) finishSurface(p uintptr) {
	w.borrowed = 0
	w.returnSurface(p)
}

func (w *Window) renderFrame() error {
	width, height := w.Size()
	if w.raster == nil || w.raster.Width() != width || w.raster.Height() != height {
		w.raster = gpu.NewRaster(width, height)
		if w.backend != nil {
			w.raster.AttachSink(w.backend.Sink())
		}

		w.full = true
	}

	// Each swapchain image has independent contents. Repaint the full view.
	full := w.full || w.backend != nil && w.backend.SurfaceAttached()

	w.full = false

	regions, err := w.ctx.Render(w.raster, width, height, full)
	if err != nil {
		err = w.renderFailure(err)
	} else if regions != 0 || full {
		err = w.Present(nil, w.raster)
		if err != nil && w.backend != nil && (w.backend.SurfaceAttached() || w.backend.Err() != nil) {
			err = w.renderFailure(err)
		}
	}

	if err != nil {
		w.full = true
	}

	w.syncKeyboard()

	return err
}

func (w *Window) renderFailure(err error) error {
	if w.backend != nil && w.backend.SurfaceAttached() && w.backend.Err() == nil {
		w.useReadback(err)
		w.Request()

		return nil
	}

	if w.backend == nil || !w.auto {
		return err
	}

	w.releaseGPU()

	if w.trace != nil {
		w.trace("renderer " + w.RendererName())
	}

	w.full = true
	w.Request()
	w.ctx.ReportRenderError(err)

	return nil
}

func (w *Window) useReadback(err error) {
	w.detachSurface()

	w.readback = true
	w.full = true

	if w.trace != nil {
		w.trace("presentation readback")
	}

	w.ctx.ReportRenderError(err)
}

func (w *Window) detachSurface() {
	if w.backend != nil {
		_ = w.backend.SetAndroidWindow(0, image.Point{}, image.Point{})
	}

	w.readback = false
}

func (w *Window) releaseGPU() {
	if w.backend == nil {
		return
	}

	if w.raster != nil {
		w.raster.DetachSink()
	}

	back := w.backend

	w.backend = nil

	back.Close()
}

func (w *Window) clip(command uint32, text []uint16) bool {
	n := len(text)
	if !w.active || w.clipCommand.Load() != 0 || n > clipLimit {
		return false
	}

	if w.clipText == nil {
		if err := resizeBuffer(&w.clipText, 2*clipLimit); err != nil {
			return false
		}
	}

	for i, unit := range text {
		binary.LittleEndian.PutUint16(w.clipText[2*i:], unit)
	}

	w.clipLength = int32(n)

	w.clipCommand.Store(command)
	w.notify(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})

	deadline := time.Now().Add(500 * time.Millisecond)
	for w.clipCommand.Load() != 0 {
		if time.Now().After(deadline) {
			return false
		}

		time.Sleep(time.Millisecond)
	}

	return w.clipLength >= 0
}

func (w *Window) syncKeyboard() {
	state, _ := w.ctx.IME.State()
	if state.Enabled == 0 {
		w.stopKeyboard()

		return
	}

	if w.ime && state.Restart == 0 {
		return
	}

	if w.imeTimer != nil {
		w.imeTimer.Stop()
	}

	w.ime = true
	w.editor = w.ctx.Focus
	w.previousText = nil
	w.looper.nextEditor = (w.looper.nextEditor + 1) & 0xffffff
	w.generation = w.looper.nextEditor
	w.keyboard.Store(w.generation<<8 | 1)
	w.notify(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})

	w.imeTimer = w.After(32*time.Millisecond, w.readEditor)
}

func (w *Window) stopKeyboard() {
	if !w.ime {
		return
	}

	w.ime = false
	w.editor = nil
	w.imeTimer.Stop()

	w.previousText = nil

	w.keyboard.Store(2)
	w.notify(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})
}

func (w *Window) readEditor() {
	if w.keyboard.CompareAndSwap(0, 3) {
		w.notify(w.wake, []byte{1, 0, 0, 0, 0, 0, 0, 0})
	}

	w.imeTimer = w.After(32*time.Millisecond, w.readEditor)
}

func (w *Window) edit(n int, generation uint32) {
	if w.editorBusy.Load() == 0 {
		return
	}

	defer w.editorBusy.Store(0)

	if generation != w.generation || w.editor != w.ctx.Focus || !w.ime || !w.ctx.IME.TextFocus() {
		return
	}

	if n > len(w.editorText)/2 {
		if err := resizeBuffer(&w.editorText, max(256, 4*n)); err != nil {
			w.ctx.ReportRenderError(err)
		}

		return
	}

	next := decodeText(w.editorText, n)

	i := 0
	for i < len(next) && i < len(w.previousText) && next[i] == w.previousText[i] {
		i++
	}

	for range w.previousText[i:] {
		w.ctx.Key("", "BackSpace", 0)
	}

	if i < len(next) {
		w.ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: string(next[i:])})
	}

	w.previousText = next
}

func (w *Window) key(action, meta uint64) {
	mods := 0
	if meta&1 != 0 {
		mods |= input.Shift
	}

	if meta&2 != 0 {
		mods |= input.Alt
	}

	if meta&4096 != 0 {
		mods |= input.Ctrl
	}

	code := uint32(action & 0xffffffff)
	key := map[uint32]string{
		19: "Up", 20: "Down", 21: "Left", 22: "Right", 61: "Tab", 62: "space", 66: "Return",
		67: "BackSpace", 111: "Escape", 112: "Delete", 122: "Home", 123: "End",
	}[code]
	text := ""

	switch {
	case code >= 29 && code <= 54:
		ch := 'a' + rune(code-29)
		if (mods&input.Shift != 0) != (meta&0x100000 != 0) {
			ch -= 'a' - 'A'
		}

		text, key = string(ch), string(ch)
	case code >= 7 && code <= 16:
		text = string("0123456789"[code-7])
		key = text
	case code == 62:
		text = " "
	case key == "":
		return
	}

	switch action >> 32 {
	case 0:
		w.ctx.Key(text, key, mods)
	case 1:
		w.ctx.KeyRelease(key, mods)
	}

	w.Request()
}

func (w *Window) timeout() int {
	timeout := -1

	for _, t := range w.timers {
		if t.fn == nil {
			continue
		}

		ms := min(math.MaxInt32, max(0, int(time.Until(t.due)/time.Millisecond)+1))
		if timeout < 0 || ms < timeout {
			timeout = ms
		}
	}

	return timeout
}

func (w *Window) tick() error {
	var buf [4096]byte

	n, err := unix.Read(int(w.events[0]), buf[:])

	if err != nil && err != unix.EAGAIN && err != unix.EINTR {
		return err
	}

	if err == nil && n == 0 {
		return errors.New("android: event pipe closed")
	}

	for i := 0; i+32 <= n && w.IsOpen() && !w.quit.Load(); i += 32 {
		u := binary.LittleEndian.Uint64
		w.dispatch(u(buf[i:]), u(buf[i+8:]), u(buf[i+16:]), u(buf[i+24:]))
	}

	if !w.IsOpen() {
		return nil
	}

	if w.overflow.Load() && n == len(buf) {
		if err := signal(w.events[1], make([]byte, 32)); err != nil {
			return err
		}
	} else if w.overflow.Swap(false) {
		w.detachSurface()
		w.cancelTouches()
		w.focus(w.resumed.Load())
		w.setExtent(w.extent.Load())
		w.ctx.ReportRenderError(errors.New("android: event pipe overflow"))
	}

	pending := w.timers

	w.timers = nil
	for i, t := range pending {
		if !w.IsOpen() {
			return nil
		}

		if w.quit.Load() {
			w.timers = append(w.timers, pending[i:]...)

			return nil
		}

		if t.fn == nil {
			continue
		}

		if time.Until(t.due) > 0 {
			w.timers = append(w.timers, t)
		} else {
			t.fn()
		}
	}

	return w.draw()
}

func (w *Window) dispatch(kind, a, b, c uint64) {
	if kind == 3 || kind == 4 || kind == 5 {
		w.detachSurface()
	}

	switch kind {
	case 0:
		return
	case 1, 2, 4:
		w.focus(kind == 1)

		if kind == 4 {
			w.content, w.insets = image.Rectangle{}, image.Rectangle{}
		}
	case 3, 7:
		w.setExtent(a)
	case 5:
		w.cancelTouches()

		w.screen = image.Rectangle{}
		w.layout()
	case 6:
		w.frames++
	case 8:
		w.content = image.Rect(signedCoord(b), signedCoord(b>>32), signedCoord(c), signedCoord(c>>32))
		w.layout()
	case 9:
		w.touch(a, b, c)
	case 10:
		w.key(a, b)
	case 11:
		w.retrySurface()
	case 12:
		if a > 0 && a < 0xfffe {
			w.ctx.SetScale(float32(a) / 160)

			w.full = true
		}
	case 13:
		w.insets = image.Rectangle{
			Min: image.Pt(int(b&math.MaxUint32), int(b>>32)),
			Max: image.Pt(int(c&math.MaxUint32), int(c>>32)),
		}
		w.layout()
	case 14:
		if a > math.MaxInt32 {
			w.editorBusy.Store(0)

			return
		}

		w.edit(int(a), uint32(b&math.MaxUint32))
	}

	if w.trace != nil && kind <= 6 {
		w.trace([...]string{"", "resume", "pause", "surface", "destroy", "lost", "posted"}[kind])
	}
}

func (w *Window) retrySurface() {
	if w.retrying {
		return
	}

	w.full = true
	w.retrying = true
	w.After(50*time.Millisecond, func() { w.retrying = false })
	w.ctx.ReportRenderError(errors.New("android: surface unavailable"))
}

func (w *Window) setExtent(a uint64) {
	w.screen = image.Rect(0, 0, int(a&math.MaxUint32), int(a>>32))
	w.layout()
}

func (w *Window) focus(active bool) {
	if w.active == active {
		return
	}

	w.active = active
	w.full = true

	if !active {
		w.cancelTouches()
		w.stopKeyboard()
	}

	if w.cb.OnFocus != nil {
		w.cb.OnFocus(w.cb.Data, w, active)
	}
}

func (w *Window) layout() {
	safe := image.Rectangle{Min: w.insets.Min, Max: w.screen.Max.Sub(w.insets.Max)}

	w.view = safe.Intersect(w.content)

	if w.view.Empty() {
		w.view = safe.Intersect(w.screen)
	}

	w.full = true
}

func (w *Window) touch(a, b, c uint64) {
	if !w.active || w.view.Empty() {
		return
	}

	var phase int

	if c > math.MaxInt64 {
		return
	}

	id := uint32(a & math.MaxUint32)

	switch a >> 32 {
	case 0, 5:
		phase = input.TouchDown

		w.contacts |= 1 << id
	case 1, 6:
		phase = input.TouchUp

		w.contacts &^= 1 << id
	case 2:
		phase = input.TouchMove
	case 3:
		w.cancelTouches()

		return
	default:
		return
	}

	x := math.Float32frombits(uint32(b&math.MaxUint32)) - float32(w.view.Min.X)
	y := math.Float32frombits(uint32(b>>32)) - float32(w.view.Min.Y)
	w.ctx.Touch(int(id), phase, x, y, time.Duration(c), 0)
	w.Request()
}

func (w *Window) cancelTouches() {
	w.ctx.CancelTouches()

	for id := range 32 {
		if w.contacts&(1<<id) != 0 {
			w.ctx.Touch(id, input.TouchCancel, 0, 0, 0, 0)
		}
	}

	w.contacts = 0
}

func (w *Window) notify(fd int32, data []byte) {
	if err := signal(fd, data); err != nil && w.trace != nil {
		w.trace("notify: " + err.Error())
	}
}
