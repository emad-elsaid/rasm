//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later
// The browser host: a canvas, DOM events, requestAnimationFrame and Rasm
// HostWindow contract. Pure syscall/js, no WASI and no cgo.

package wasm

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"sync"
	"syscall/js"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/webgl"
	"github.com/emad-elsaid/rasm/host/selection"
)

// CanvasID is the canvas element the host presents into.
var CanvasID = "rasm-canvas" // shared: embedders select the default canvas before opening a window.

// shared: each WASM instance captures the embedder's canvas once for all window opens.
var (
	injectedOnce sync.Once
	injected     js.Value
)

// injectedCanvas is the page's canvas when the embedder handed one over:
// globalThis.__rasm_canvas, an HTMLCanvasElement, captured only once.
func injectedCanvas() js.Value {
	injectedOnce.Do(func() {
		v := js.Global().Get("__rasm_canvas")
		if !v.Truthy() {
			return
		}

		if ctor := js.Global().Get("HTMLCanvasElement"); ctor.Truthy() {
			if !v.InstanceOf(ctor) {
				return
			}
		} else if !v.Get("getContext").Truthy() {
			return
		}

		injected = v
	})

	return injected
}

// SetCanvasID names the canvas; an empty id restores the default.
func SetCanvasID(id string) {
	if id == "" {
		id = "rasm-canvas"
	}

	CanvasID = id
}

// Supported reports whether there is a document to draw into.
func Supported() bool {
	doc := js.Global().Get("document")

	return doc.Truthy()
}

// Window is one canvas toplevel and its frame loop.
type Window struct {
	ctx      *rasm.Context
	doc      js.Value
	win      js.Value
	canvas   js.Value
	g2d      js.Value
	prev     rasm.Host
	created  bool
	injected bool

	mu             sync.Mutex
	opMu           sync.Mutex // rasm runs one operation at a time
	title          string
	w, h           int
	scale          float32
	raster         *gpu.Raster
	cb             rasm.WindowCallbacks
	closed         bool
	running        bool
	quitting       bool
	freed          bool
	frames         int
	renderPending  bool
	full           bool
	wantFrame      bool
	frameScheduled bool
	rafID          js.Value
	rafTimer       bool
	inFrame        bool

	img     js.Value
	imgW    int
	imgH    int
	u8      js.Value
	scratch []byte

	gpuBack *webgl.Backend
	gpuAPI  string
	lost    bool

	clipText string
	clipHave bool

	drag  bool // this window owns the pointer drag
	queue *eventQueue
	posts []func()

	wake  chan struct{}
	frame chan struct{}

	timers    map[int]*windowTimer
	wtimers   map[*wasmTimer]struct{}
	nextTimer int

	funcs     []js.Func
	listeners []listener
	resizeObs js.Value
	onFrameFn js.Func
}

type windowTimer struct {
	id  int
	due time.Time
}

type listener struct {
	target js.Value
	name   string
	fn     js.Func
}

// NewWindow finds or creates a canvas and installs it as the context host.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	if !Supported() {
		return nil, rasm.ErrNoHost
	}

	doc := js.Global().Get("document")
	page := injectedCanvas()

	canvas, created, err := windowCanvas(doc, page, width, height)
	if err != nil {
		return nil, err
	}

	mode, modeErr := requestedRenderer()

	gpuBack, cause, fatal := chooseRenderer(canvas, mode, modeErr)
	if fatal != nil {
		if created {
			canvas.Call("remove")
		}

		return nil, fatal
	}

	g2d := js.Value{}
	if gpuBack == nil {
		canvas, g2d, err = canvasContext(canvas, created)
		if err != nil {
			if created {
				canvas.Call("remove")
			}

			return nil, errors.Join(cause, err)
		}
	}

	w := &Window{
		ctx:       ctx,
		doc:       doc,
		win:       js.Global(),
		canvas:    canvas,
		g2d:       g2d,
		gpuBack:   gpuBack,
		gpuAPI:    mode,
		title:     title,
		created:   created,
		injected:  page.Truthy(),
		wake:      make(chan struct{}, 1),
		frame:     make(chan struct{}, 1),
		timers:    make(map[int]*windowTimer),
		nextTimer: 1,
	}
	w.start(width, height)
	ctx.ReportRenderError(cause)

	return w, nil
}

func canvasContext(canvas js.Value, created bool) (js.Value, js.Value, error) {
	g2d := canvas.Call("getContext", "2d")
	if !g2d.Truthy() {
		if err := canvasReplaceErr(created); err != nil {
			return canvas, g2d, err
		}

		canvas, g2d = replaceCanvas(canvas)
	}

	if !g2d.Truthy() {
		return canvas, g2d, errors.New("wasm: canvas has no 2d context")
	}

	return canvas, g2d, nil
}

func windowCanvas(doc, page js.Value, width, height int) (js.Value, bool, error) {
	canvas := page
	created := false

	if !canvas.Truthy() {
		canvas = doc.Call("getElementById", CanvasID)
	}

	if !canvas.Truthy() {
		canvas = doc.Call("createElement", "canvas")
		canvas.Set("id", CanvasID)

		parent := doc.Get("body")
		if !parent.Truthy() {
			parent = doc.Get("documentElement")
		}

		if !parent.Truthy() {
			return js.Value{}, false, errors.New("wasm: no document body")
		}

		parent.Call("appendChild", canvas)

		created = true
	}

	canvas.Set("tabIndex", 0)

	style := canvas.Get("style")
	style.Set("touchAction", "none")
	style.Set("outline", "none")

	if created {
		if width > 0 {
			style.Set("width", strconv.Itoa(width)+"px")
		}

		if height > 0 {
			style.Set("height", strconv.Itoa(height)+"px")
		}
	}

	return canvas, created, nil
}

// -- rasm.Host --

// Request schedules a redraw on the next browser animation frame.
func (w *Window) Request() {
	w.scheduleRender()
}

// SetCursor changes the pointer shape.
func (w *Window) SetCursor(cursor int) {
	w.applyCursor(cursor)
}

// Warp does nothing because browsers prohibit pointer warping.
func (w *Window) Warp(x, y int) {}

// ClipGet is the cached clipboard text: the browser has no sync read.
func (w *Window) ClipGet() (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.clipText, w.clipHave
}

// ClipSet writes navigator.clipboard, else the execCommand fallback.
func (w *Window) ClipSet(text string) {
	w.setClip(text)
}

// Data is the window itself.
func (w *Window) Data() any {
	return w
}

// CanSchedule reports that the loop runs timers.
func (w *Window) CanSchedule() bool {
	return true
}

// After schedules f on a browser timeout; Stop cancels it.
func (w *Window) After(delay time.Duration, f func()) rasm.Timer {
	if f == nil || w.isClosed() {
		return nil
	}

	t := &wasmTimer{w: w, f: f}

	const maxDelay = math.MaxInt32 * time.Millisecond

	due := time.Now().Add(delay)

	t.cb = js.FuncOf(func(js.Value, []js.Value) any {
		if delay > maxDelay {
			delay = time.Until(due)
			if delay > 0 {
				t.schedule(min(delay, maxDelay))

				return nil
			}
		}

		t.fire()

		return nil
	})
	t.schedule(min(delay, maxDelay))
	w.mu.Lock()

	if w.wtimers == nil {
		w.wtimers = map[*wasmTimer]struct{}{}
	}

	w.wtimers[t] = struct{}{}
	w.mu.Unlock()

	return t
}

type wasmTimer struct {
	w    *Window
	f    func()
	cb   js.Func
	id   js.Value
	mu   sync.Mutex
	done bool
}

// Stop cancels the timeout unless it has already fired.
func (t *wasmTimer) Stop() {
	if !t.claim() {
		return
	}

	js.Global().Call("clearTimeout", t.id)
	t.cb.Release()
	t.forget()
}

func (t *wasmTimer) schedule(delay time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.done {
		return
	}

	ms := max(0, delay).Milliseconds()
	if delay%time.Millisecond > 0 {
		ms++
	}

	t.id = js.Global().Call("setTimeout", t.cb, ms)
}

// claim takes the one right to fire or cancel; false when already used.
func (t *wasmTimer) claim() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.done {
		return false
	}

	t.done = true

	return true
}

func (t *wasmTimer) fire() {
	if !t.claim() {
		return
	}

	t.cb.Release()
	t.forget()
	t.w.post(t.f)
}

func (t *wasmTimer) forget() {
	t.w.mu.Lock()
	delete(t.w.wtimers, t)
	t.w.mu.Unlock()
}

// -- rasm.Surface --

// Size is the canvas backing store in device pixels.
func (w *Window) Size() (int, int) {
	return w.GetSize()
}

// Resize takes logical (CSS) pixels and re-fits the backing store.
func (w *Window) Resize(width, height int) {
	w.SetSize(width, height)
}

// -- rasm.HostWindow --

// SetCallbacks replaces the callbacks for window events.
func (w *Window) SetCallbacks(cb rasm.WindowCallbacks) {
	w.mu.Lock()

	w.cb = cb
	w.mu.Unlock()
}

// Show makes sure the canvas is in the layout and draws.
func (w *Window) Show() {
	if w.isClosed() {
		return
	}

	if w.created {
		w.canvas.Get("style").Set("display", "block")
	}

	w.measure(0, 0)
	w.scheduleRender()
}

// Close detaches the canvas; the Go object stays usable.
func (w *Window) Close() {
	w.mu.Lock()

	if w.closed {
		w.mu.Unlock()

		return
	}

	w.closed = true
	w.queue = nil

	created := w.created
	timers := w.wtimers

	w.wtimers = nil

	id, timer := w.rafID, w.rafTimer

	w.rafID, w.frameScheduled = js.Value{}, false
	w.mu.Unlock()

	for t := range timers {
		t.Stop()
	}

	if activeWindow == w {
		activeWindow = nil
	}

	if id.Truthy() {
		if timer {
			js.Global().Call("clearTimeout", id)
		} else if cancel := js.Global().Get("cancelAnimationFrame"); cancel.Truthy() {
			cancel.Invoke(id)
		}
	}

	w.detach()
	w.dropGPU()

	if created {
		w.canvas.Call("remove")
	}

	w.wakeLoop()
}

// Free closes the window, restores the previous host and releases browser callbacks.
func (w *Window) Free() {
	if w == nil {
		return
	}

	w.Close()
	w.dropGPU()
	w.mu.Lock()

	if w.freed {
		w.mu.Unlock()

		return
	}

	w.freed = true

	inFrame := w.inFrame
	w.mu.Unlock()

	if w.ctx != nil {
		w.ctx.SetHost(w.prev)
	}

	for _, fn := range w.funcs {
		fn.Release()
	}

	w.funcs = nil
	if !inFrame && !w.onFrameFn.IsUndefined() {
		w.onFrameFn.Release() // a frame still running owns its own Func
	}
}

// IsOpen reports whether the window still accepts events.
func (w *Window) IsOpen() bool {
	return !w.isClosed()
}

// SetTitle updates the window title and the browser document title.
func (w *Window) SetTitle(title string) {
	w.mu.Lock()

	w.title = title
	w.mu.Unlock()

	if w.doc.Truthy() {
		w.doc.Set("title", title)
	}
}

// SetSize sets the canvas dimensions in CSS pixels and updates its backing store.
func (w *Window) SetSize(width, height int) {
	if w.isClosed() {
		return
	}

	style := w.canvas.Get("style")
	style.Set("width", strconv.Itoa(max(1, width))+"px")
	style.Set("height", strconv.Itoa(max(1, height))+"px")
	w.measure(0, 0)
}

// GetSize returns the dimensions in physical pixels, or two zeros if closed.
func (w *Window) GetSize() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return 0, 0
	}

	return w.w, w.h
}

// Raster returns the window's raster for drawing frames.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer is the window context's frame state.
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// Frames returns the number of frames rendered by this window.
func (w *Window) Frames() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.frames
}

// Handle returns zero because the DOM provides no numeric window ID.
func (w *Window) Handle() uint32 {
	return 0
}

// WM controls canvas opacity, transparency, visibility and focus.
func (w *Window) WM(key string, a, b float64) {
	if w.isClosed() {
		return
	}

	style := w.canvas.Get("style")

	switch key {
	case "alpha":
		switch {
		case a <= 0:
			style.Set("opacity", "0")
		case a >= 1:
			style.Set("opacity", "1")
		default:
			style.Set("opacity", strconv.Itoa(int(a*100))+"%")
		}
	case "transparent":
		if w.raster != nil {
			w.raster.SetAlpha(a != 0)
		}

		w.requestFull()
	case "state":
		switch {
		case a <= 0.5, a >= 2.5:
			style.Set("display", "block")
		default:
			style.Set("display", "none")
		}
	case "focus":
		w.canvas.Call("focus")
	case "override", "topmost", "minsize", "maxsize", "resizable", "lift", "lower", "move", "pos":
		// the page owns placement and stacking: nothing to ask the browser
	}
}

// WMGet queries viewport size, scale, pointer position or window state.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	switch key {
	case "screen":
		dprv := dpr()
		iw := w.win.Get("innerWidth").Float()
		ih := w.win.Get("innerHeight").Float()

		return iw * float64(dprv), ih * float64(dprv), true
	case "scale":
		scale := float64(dpr())

		return scale, scale, true
	case "pointer", "pos":
		if w.ctx == nil {
			return 0, 0, false
		}

		return float64(w.ctx.PointerX), float64(w.ctx.PointerY), true
	case "state":
		return 0, 0, true
	}

	return 0, 0, false
}

// SetProgress returns false because this host lacks taskbar progress support.
func (w *Window) SetProgress(state int, value float32) bool {
	return false
}

// RenderNow renders this frame inline instead of waiting for rAF.
func (w *Window) RenderNow() error {
	w.mu.Lock()

	if w.closed {
		w.mu.Unlock()

		return nil
	}

	w.renderPending, w.full = false, false
	w.mu.Unlock()
	w.opMu.Lock()
	defer w.opMu.Unlock()

	return w.render(true)
}

// RequestFrame schedules a browser animation frame regardless of the vsync flag.
func (w *Window) RequestFrame(_ bool) {
	w.mu.Lock()

	w.renderPending = true
	w.wantFrame = true
	w.mu.Unlock()
	w.ensureFrame()
	w.wakeLoop()
}

// Run processes browser events until the window closes or Quit is called.
func (w *Window) Run() error {
	if !w.beginRun() {
		return nil
	}

	defer w.endRun()

	w.scheduleRender()

	frame := false

	for {
		if !w.looping() {
			return nil
		}

		if err := w.tick(frame); err != nil {
			return err
		}

		if !w.looping() {
			return nil
		}

		frame = w.wait()
	}
}

// RunFor runs the loop for at most d; d <= 0 runs until the window closes.
func (w *Window) RunFor(d time.Duration) error {
	if d <= 0 {
		return w.Run()
	}

	t := time.AfterFunc(d, w.Quit)

	defer t.Stop()

	return w.Run()
}

// Pump handles what is pending and reports this window's open state.
func (w *Window) Pump() int {
	if !w.Running() {
		w.ctx.ReportRenderError(w.tick(true))
	}

	if w.IsOpen() {
		return 1
	}

	return 0
}

// Running reports whether the window's loop is active.
func (w *Window) Running() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.running
}

// Quit asks this window's event loop to stop.
func (w *Window) Quit() {
	w.mu.Lock()

	w.quitting = true
	w.mu.Unlock()
	w.wakeLoop()
}

// Timer schedules a one-shot event after delay and returns its positive ID.
func (w *Window) Timer(delay time.Duration) int {
	w.mu.Lock()

	id := w.nextTimer
	w.nextTimer++

	w.timers[id] = &windowTimer{id: id, due: time.Now().Add(max(0, delay))}
	w.mu.Unlock()
	w.wakeLoop()

	return id
}

// CancelTimer cancels a pending timer by ID and ignores unknown IDs.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()
	delete(w.timers, id)
	w.mu.Unlock()
}

func (w *Window) start(width, height int) {
	w.measure(width, height)

	w.raster = gpu.NewRaster(w.w, w.h)
	if w.gpuBack != nil {
		w.raster.AttachSink(w.gpuBack.Sink())
	}

	w.installHost()
	w.attach()

	if activeWindow == nil {
		activeWindow = w
	}

	w.SetTitle(w.title)
	w.SetCursor(rasm.CursorDefault)
	w.scheduleRender()
}

func (w *Window) installHost() {
	w.prev = w.ctx.Host
	w.ctx.SetHost(w)
}

// -- loop internals --

func (w *Window) beginRun() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.running || w.closed {
		return false
	}

	w.running = true
	w.quitting = false

	return true
}

func (w *Window) endRun() {
	w.mu.Lock()

	w.running = false
	w.mu.Unlock()
}

func (w *Window) looping() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return !w.closed && !w.quitting
}

func (w *Window) isClosed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.closed
}

// tick runs one loop step; a frame renders only when rAF delivered it.
func (w *Window) tick(frame bool) error {
	w.opMu.Lock()

	if w.isClosed() {
		w.opMu.Unlock()

		return nil
	}

	w.checkScale()
	w.runPosts()
	w.dispatchEvents()
	w.runTimers()
	w.mu.Lock()

	lost := w.lost

	w.lost = false
	w.mu.Unlock()

	var err error

	autoGPU := w.gpuBack != nil && w.gpuAPI != selection.WebGL

	if lost && w.gpuBack != nil {
		err = w.fallbackSoftware(errors.New("webgl: context lost"))
	} else if frame {
		err = w.renderFrame()
	}

	recovered := autoGPU && w.g2d.Truthy()
	w.opMu.Unlock()

	if recovered {
		w.ctx.ReportRenderError(err)

		return nil
	}

	return err
}

// wait blocks until a callback, a frame or a timer needs the loop.
func (w *Window) wait() bool {
	var (
		timer   *time.Timer
		timeout <-chan time.Time
	)

	if d := w.timerWait(); d >= 0 {
		timer = time.NewTimer(d)
		timeout = timer.C
	}

	frame := false
	select {
	case <-w.wake:
	case <-w.frame:
		frame = true
	case <-timeout:
	}

	if timer != nil {
		timer.Stop()
	}

	return frame
}

// checkScale follows a device pixel ratio change on the next loop step.
func (w *Window) checkScale() {
	w.mu.Lock()

	scale := w.scale
	w.mu.Unlock()

	if dpr() != scale {
		w.measure(0, 0)
	}
}

// post runs f on the loop, or inline when no loop runs.
func (w *Window) post(f func()) {
	if f == nil {
		return
	}

	w.mu.Lock()

	running := w.running
	closed := w.closed
	w.mu.Unlock()

	if closed {
		return
	}

	if !running {
		w.opMu.Lock()
		f()
		w.opMu.Unlock()
		w.scheduleRender()

		return
	}

	w.mu.Lock()

	w.posts = append(w.posts, f)
	w.mu.Unlock()
	w.wakeLoop()
}

func (w *Window) runPosts() {
	w.mu.Lock()

	due := w.posts

	w.posts = nil
	w.mu.Unlock()

	for _, f := range due {
		f()

		if w.isClosed() {
			return
		}
	}
}

func (w *Window) runTimers() {
	now := time.Now()

	var due []int

	w.mu.Lock()

	for id, t := range w.timers {
		if !t.due.After(now) {
			due = append(due, id)
			delete(w.timers, id)
		}
	}

	cb := w.cb
	w.mu.Unlock()
	slices.Sort(due)

	for _, id := range due {
		if cb.OnTimer != nil {
			cb.OnTimer(cb.Data, w, id)
		}

		if w.isClosed() {
			return
		}
	}
}

func (w *Window) timerWait() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()

	wait := time.Duration(-1)

	now := time.Now()
	for _, t := range w.timers {
		d := max(t.due.Sub(now), 0)
		if wait < 0 || d < wait {
			wait = d
		}
	}

	return wait
}

func (w *Window) renderFrame() error {
	w.mu.Lock()

	pending, full := w.renderPending, w.full
	if pending {
		w.renderPending, w.full = false, false
	}

	w.mu.Unlock()

	if pending {
		return w.render(full)
	}

	return nil
}

// render runs the frame callback, draws the frame and presents damaged regions.
func (w *Window) render(full bool) error {
	w.mu.Lock()

	cb := w.cb
	want := w.wantFrame && cb.OnFrame != nil

	if want {
		w.wantFrame = false
	}

	w.mu.Unlock()

	if want {
		cb.OnFrame(cb.Data, w)
	}

	w.mu.Lock()

	if w.closed {
		w.mu.Unlock()

		return nil
	}

	ww, hh := w.w, w.h
	w.mu.Unlock()

	ww, hh = max(1, ww), max(1, hh)
	if w.raster.Width() != ww || w.raster.Height() != hh {
		full = true
	}

	regions, err := w.ctx.Render(w.raster, ww, hh, full)
	if err != nil {
		return w.fallbackSoftware(err)
	}

	if regions != 0 || full {
		if err := w.Present(nil, w.raster); err != nil {
			return err
		}
	}

	w.mu.Lock()

	if regions != 0 || full {
		w.frames++
	}

	if w.wantFrame || w.ctx.Animating() {
		w.renderPending = true
	}

	pending := w.renderPending
	w.mu.Unlock()

	if pending {
		w.ensureFrame()
	}

	return nil
}

// scheduleRender is Host.Request: mark a frame and ask rAF for it.
func (w *Window) scheduleRender() {
	w.mu.Lock()

	w.renderPending = true
	w.mu.Unlock()
	w.ensureFrame()
	w.wakeLoop()
}

func (w *Window) requestFull() {
	w.mu.Lock()

	w.renderPending = true
	w.full = true
	w.mu.Unlock()
	w.ensureFrame()
	w.wakeLoop()
}

// ensureFrame schedules one requestAnimationFrame while a frame is pending.
func (w *Window) ensureFrame() {
	w.mu.Lock()

	if w.closed || w.frameScheduled || !w.renderPending {
		w.mu.Unlock()

		return
	}

	w.frameScheduled = true
	w.mu.Unlock()

	id, timer := requestAnim(w.onFrameFn)
	w.mu.Lock()

	w.rafID, w.rafTimer = id, timer
	w.mu.Unlock()
}

// requestAnim is requestAnimationFrame, with a timeout when a page has none.
func requestAnim(fn js.Func) (js.Value, bool) {
	raf := js.Global().Get("requestAnimationFrame")
	cancel := js.Global().Get("cancelAnimationFrame")

	if raf.Truthy() && cancel.Truthy() {
		return raf.Invoke(fn), false
	}

	return js.Global().Call("setTimeout", fn, 16), true
}

func (w *Window) wakeLoop() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// dpr returns the device pixel ratio clamped to at least one.
func dpr() float32 {
	v := js.Global().Get("devicePixelRatio")
	f := 1.0

	if v.Type() == js.TypeNumber {
		f = v.Float()
	}

	if f < 1 {
		f = 1
	}

	return float32(f)
}

var (
	_ rasm.HostWindow = (*Window)(nil)
	_ rasm.Surface    = (*Window)(nil)
	_ rasm.Host       = (*Window)(nil)
)
