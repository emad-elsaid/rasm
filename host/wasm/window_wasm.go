//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

// The browser host: a canvas, DOM events, requestAnimationFrame and Rasm
// HostWindow contract. Pure syscall/js, no WASI and no cgo.

package wasm

import (
	"errors"
	"image"
	"math"
	"strconv"
	"sync"
	"syscall/js"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

func injectedCanvas() js.Value {
	v := js.Global().Get("__rasm_canvas")
	if v.Type() != js.TypeObject {
		return js.Undefined()
	}

	if ctor := js.Global().Get("HTMLCanvasElement"); ctor.Truthy() {
		if !v.InstanceOf(ctor) {
			return js.Undefined()
		}
	} else if v.Get("getContext").Type() != js.TypeFunction {
		return js.Undefined()
	}

	return v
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

	gpuBack      gpu.CanvasSurface
	autoGPU      bool
	rendererName string
	lost         bool

	clipText string
	clipHave bool

	drag  bool // this window owns the pointer drag
	queue *eventQueue
	posts []func()

	wake  chan struct{}
	frame chan struct{}

	timers    map[int]rasm.Timer
	wtimers   map[*wasmTimer]struct{}
	nextTimer int

	funcs     []js.Func
	listeners []listener
	resizeObs js.Value
	onFrameFn js.Func
}

type listener struct {
	target js.Value
	name   string
	fn     js.Func
}

// NewWindow finds or creates a canvas and installs it as the context host.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return NewWindowOnCanvas(title, ctx, width, height, "", "")
}

// NewWindowOnCanvas targets a DOM ID; an empty ID uses the injected canvas or rasm-canvas.
func NewWindowOnCanvas(title string, ctx *rasm.Context, width, height int, canvasID, renderer string) (*Window, error) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return nil, rasm.ErrNoHost
	}

	plan, explicit, err := canvasPlan(renderer)
	if err != nil {
		return nil, err
	}

	var page js.Value

	if canvasID == "" {
		page = injectedCanvas()
	}

	canvas, created, err := windowCanvas(doc, page, canvasID, width, height)
	if err != nil {
		return nil, err
	}

	w := &Window{
		ctx:       ctx,
		doc:       doc,
		win:       js.Global(),
		canvas:    canvas,
		autoGPU:   !explicit,
		title:     title,
		created:   created,
		injected:  canvas.Equal(page),
		wake:      make(chan struct{}, 1),
		frame:     make(chan struct{}, 1),
		nextTimer: 1,
	}

	cause, err := w.chooseRenderer(plan)
	if err == nil && w.gpuBack == nil {
		w.canvas, w.g2d, err = canvasContext(w.canvas, created)
	}

	if err != nil {
		if created {
			w.canvas.Call("remove")
		}

		return nil, errors.Join(cause, err)
	}

	w.start(width, height)
	ctx.ReportRenderError(cause)

	return w, nil
}

func canvasContext(canvas js.Value, created bool) (canvasElement, context js.Value, initErr error) {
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

func windowCanvas(doc, page js.Value, id string, width, height int) (js.Value, bool, error) {
	canvas := page
	created := false
	explicit := id != ""

	if !explicit {
		id = "rasm-canvas"
	}

	if !canvas.Truthy() {
		canvas = doc.Call("getElementById", id)
		if canvas.Truthy() && canvas.Get("getContext").Type() != js.TypeFunction {
			return js.Value{}, false, errors.New("wasm: element is not a canvas")
		}
	}

	if canvas.Truthy() && canvas.Get("__rasmBound").Truthy() {
		if explicit {
			return js.Value{}, false, errors.New("wasm: canvas already in use")
		}

		canvas = js.Undefined()
		id = ""
	}

	if !canvas.Truthy() {
		canvas = doc.Call("createElement", "canvas")
		canvas.Set("id", id)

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
func (w *Window) Size() (width, height int) {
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
	w.timers = nil

	id, timer := w.rafID, w.rafTimer

	w.rafID, w.frameScheduled = js.Value{}, false
	w.mu.Unlock()

	for t := range timers {
		t.Stop()
	}

	if id.Truthy() {
		if timer {
			js.Global().Call("clearTimeout", id)
		} else if cancel := js.Global().Get("cancelAnimationFrame"); cancel.Truthy() {
			cancel.Invoke(id)
		}
	}

	w.detach()

	if w.canvas.Truthy() {
		w.canvas.Delete("__rasmBound")
	}

	w.setDragging(false)
	w.releaseInput()
	w.dropGPU()

	if created {
		w.canvas.Call("remove")
	}

	w.wakeLoop()

	if w.ctx != nil && w.ctx.OnHostClosed != nil {
		w.ctx.OnHostClosed()
	}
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
func (w *Window) GetSize() (width, height int) {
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
func (w *Window) WMGet(key string) (a, b float64, ok bool) {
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

		select {
		case <-w.wake:
			frame = false
		case <-w.frame:
			frame = true
		}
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
	w.mu.Unlock()

	timer := w.After(delay, func() {
		w.mu.Lock()

		_, pending := w.timers[id]
		delete(w.timers, id)

		cb := w.cb
		w.mu.Unlock()

		if pending && cb.OnTimer != nil {
			cb.OnTimer(cb.Data, w, id)
		}
	})
	if timer == nil {
		return 0
	}

	w.mu.Lock()

	if w.timers == nil {
		w.timers = make(map[int]rasm.Timer)
	}

	w.timers[id] = timer
	w.mu.Unlock()

	return id
}

// CancelTimer cancels a pending timer by ID and ignores unknown IDs.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()

	timer := w.timers[id]
	delete(w.timers, id)
	w.mu.Unlock()

	if timer != nil {
		timer.Stop()
	}
}

// Present uploads the full raster to new canvas image data and only damaged rectangles thereafter.
func (w *Window) Present(_ []image.Rectangle, r *gpu.Raster) error {
	if w.gpuBack != nil {
		if w.gpuBack.ContextLost() {
			return w.fallbackSoftware(errors.New(w.rendererName + ": context lost"))
		}

		return nil
	}

	if r == nil {
		r = w.raster
	}

	if r == nil || w.isClosed() {
		return nil
	}

	if !w.g2d.Truthy() {
		return errors.New("wasm: canvas has no 2d context")
	}

	rw, rh := r.Width(), r.Height()
	if rw < 1 || rh < 1 {
		return nil
	}

	data, fresh := w.ensureImage(rw, rh)
	rects := r.Damage()

	if fresh {
		rects = [][4]int{{0, 0, rw, rh}}
	}

	if len(rects) == 0 {
		return nil
	}

	pix := r.Pixels()
	alpha := r.Alpha()

	for _, rc := range rects {
		x0, y0 := max(0, rc[0]), max(0, rc[1])
		x1, y1 := min(rw, rc[0]+rc[2]), min(rh, rc[1]+rc[3])

		if x1 <= x0 || y1 <= y0 {
			continue
		}

		w.upload(data, x0, y0, x1-x0, y1-y0, pix, rw, alpha)
	}

	return nil
}

// GPU reports whether a canvas renderer is attached.
func (w *Window) GPU() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.gpuBack != nil
}

// RendererName is the attached renderer, or software.
func (w *Window) RendererName() string {
	if w.GPU() {
		return w.rendererName
	}

	return selection.Software
}

func (w *Window) start(width, height int) {
	w.measure(width, height)

	w.raster = gpu.NewRaster(w.w, w.h)
	if w.gpuBack != nil {
		w.raster.AttachSink(w.gpuBack.Sink())
	}

	w.installHost()
	w.attach()

	w.SetTitle(w.title)
	w.SetCursor(input.CursorDefault)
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
	w.mu.Lock()

	lost := w.lost

	w.lost = false
	w.mu.Unlock()

	var err error

	autoGPU := w.gpuBack != nil && w.autoGPU

	if lost && w.gpuBack != nil {
		err = w.fallbackSoftware(errors.New(w.rendererName + ": context lost"))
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

// measure re-fits the canvas backing store to its CSS layout times the DPR.
func (w *Window) measure(width, height int) {
	if w.isClosed() {
		return
	}

	canvas := w.canvas
	cw, ch := w.layoutSize()

	if cw < 1 || ch < 1 {
		if width < 1 || height < 1 {
			return // no layout yet: keep the size it had
		}

		cw, ch = float64(max(1, width)), float64(max(1, height))

		if !w.injected { // the page owns an injected canvas's CSS size
			style := canvas.Get("style")
			style.Set("width", strconv.Itoa(int(cw))+"px")
			style.Set("height", strconv.Itoa(int(ch))+"px")
		}
	}

	scale := dpr()
	bw := max(1, int(cw*float64(scale)+0.5))
	bh := max(1, int(ch*float64(scale)+0.5))

	w.mu.Lock()

	changed := bw != w.w || bh != w.h || scale != w.scale

	w.w, w.h = bw, bh
	w.scale = scale

	if changed {
		w.renderPending, w.full = true, true
	}

	w.mu.Unlock()

	if !changed && w.raster != nil {
		return
	}

	w.ctx.SetScale(scale)
	canvas.Set("width", bw)
	canvas.Set("height", bh)
	w.dropImage()

	if w.raster != nil {
		w.scheduleRender()
	}
}

// layoutSize is the canvas's laid out CSS size; 0 when it has none.
func (w *Window) layoutSize() (width, height float64) {
	rect := w.canvas.Call("getBoundingClientRect")

	return rect.Get("width").Float(), rect.Get("height").Float()
}

// point is a client event position in canvas device pixels.
func (w *Window) point(e js.Value) (x, y int) {
	rect := w.canvas.Call("getBoundingClientRect")

	return canvasXY(e.Get("clientX").Float(), e.Get("clientY").Float(),
		rect.Get("left").Float(), rect.Get("top").Float(),
		rect.Get("width").Float(), rect.Get("height").Float(),
		w.canvas.Get("width").Int(), w.canvas.Get("height").Int())
}

// ensureImage keeps one canvas-sized ImageData; fresh means it was made now.
func (w *Window) ensureImage(rw, rh int) (js.Value, bool) {
	if w.imgW == rw && w.imgH == rh && w.img.Truthy() {
		return w.img.Get("data"), false
	}

	w.img = w.g2d.Call("createImageData", rw, rh)
	w.imgW, w.imgH = rw, rh

	return w.img.Get("data"), true
}

// dropImage forgets the backing ImageData after the canvas lost its pixels.
func (w *Window) dropImage() {
	w.img = js.Value{}
	w.imgW, w.imgH = 0, 0
}

// upload copies one rect into the ImageData and paints just that rect.
func (w *Window) upload(data js.Value, x, y, rw, rh int, pix []uint32, stride int, alpha bool) {
	n := rw * rh * 4
	if cap(w.scratch) < n {
		w.scratch = make([]byte, n)
	}

	buf := w.scratch[:n]
	rgbaRect(pix, stride, x, y, rw, rh, buf, alpha)

	view := w.scratchJS(n)
	js.CopyBytesToJS(view, buf)

	rowBytes := rw * 4
	for row, off := range imageRowOffsets(x, y, rh, w.imgW) {
		rowView := view.Call("subarray", row*rowBytes, (row+1)*rowBytes)
		data.Call("set", rowView, off)
	}

	w.g2d.Call("putImageData", w.img, 0, 0, x, y, rw, rh)
}

// scratchJS is a Uint8Array view to copy a rect through (ImageData's own
// array is clamped and syscall/js only copies into plain Uint8Array).
func (w *Window) scratchJS(n int) js.Value {
	if w.u8.IsUndefined() || w.u8.Length() < n {
		w.u8 = js.Global().Get("Uint8Array").New(n)
	}

	return w.u8.Call("subarray", 0, n)
}

// applyCursor is the pointer shape, as the CSS cursor.
func (w *Window) applyCursor(cursor int) {
	cursor = scalar.Clamp(cursor, 0, input.CursorProgress)
	w.canvas.Get("style").Set("cursor", canvasCursor(cursor))
}

// setClip caches the text and writes the browser clipboard.
func (w *Window) setClip(text string) {
	w.mu.Lock()

	w.clipText, w.clipHave = text, true
	w.mu.Unlock()

	clip := js.Global().Get("navigator").Get("clipboard")
	if clip.Truthy() && clip.Get("writeText").Truthy() {
		p := clip.Call("writeText", text)
		if p.Truthy() {
			var settle js.Func

			settle = js.FuncOf(func(_ js.Value, args []js.Value) any {
				settle.Release()

				if len(args) > 0 && args[0].Type() == js.TypeObject {
					w.execCopy(text) // a refused write still leaves the text here
				}

				return nil
			})
			p.Call("then", settle, settle)
		}

		return
	}

	w.execCopy(text)
}

// execCopy is the fallback when navigator.clipboard is unavailable.
func (w *Window) execCopy(text string) {
	doc := w.doc
	body := doc.Get("body")

	if !body.Truthy() {
		return
	}

	prev := doc.Get("activeElement")
	ta := doc.Call("createElement", "textarea")
	ta.Set("value", text)

	style := ta.Get("style")
	style.Set("position", "fixed")
	style.Set("left", "-10000px")

	body.Call("appendChild", ta)
	ta.Call("select")
	doc.Call("execCommand", "copy")
	ta.Call("remove")

	if prev.Truthy() && prev.Get("focus").Truthy() {
		prev.Call("focus") // the copy must not move keyboard focus off the canvas
	}
}

// attach installs the listeners and the frame callback.
func (w *Window) attach() {
	w.onFrameFn = js.FuncOf(func(js.Value, []js.Value) any {
		w.onFrame()

		return nil
	})

	w.bindCanvas()
	w.listen(w.win, "mousemove", w.onMouseMove)
	w.listen(w.win, "mouseup", w.onMouseUp)
	w.listen(w.win, "blur", w.onBlur)
	w.listen(w.win, "focus", w.onFocus)
	w.listen(w.win, "resize", w.onResize)
}

// bindCanvas installs the listeners and resize observer owned by the current canvas.
func (w *Window) bindCanvas() {
	w.canvas.Set("__rasmBound", true)
	w.listen(w.canvas, "mousedown", w.onMouseDown)
	w.listen(w.canvas, "keydown", w.onKey)
	w.listen(w.canvas, "keyup", w.onKey)
	w.listen(w.canvas, "paste", w.onPaste)
	w.listen(w.canvas, "blur", w.onCanvasBlur)
	w.listen(w.canvas, "mouseleave", w.onMouseLeave)
	w.listen(w.canvas, "wheel", w.onWheel, map[string]any{"passive": false})

	w.listen(w.canvas, "contextmenu", w.onContextMenu)
	w.listen(w.canvas, "touchstart", w.onTouch, map[string]any{"passive": false})
	w.listen(w.canvas, "touchmove", w.onTouch, map[string]any{"passive": false})
	w.listen(w.canvas, "touchend", w.onTouch)
	w.listen(w.canvas, "touchcancel", w.onTouch)

	if w.gpuBack != nil {
		if event := w.gpuBack.ContextLossEvent(); event != "" {
			w.listen(w.canvas, event, w.onContextLost)
		}
	}

	w.observeResize()
}

// unbindCanvas removes what bindCanvas installed, leaving window listeners.
func (w *Window) unbindCanvas() {
	w.canvas.Delete("__rasmBound")

	keep := w.listeners[:0]
	for _, l := range w.listeners {
		if !l.target.Equal(w.canvas) {
			keep = append(keep, l)

			continue
		}

		l.target.Call("removeEventListener", l.name, l.fn)
		l.fn.Release()
	}

	w.listeners = keep
	if w.resizeObs.Truthy() {
		w.resizeObs.Call("disconnect")

		w.resizeObs = js.Value{}
	}
}

// onContextLost leaves the loop to swap in a software canvas; the handler returns first.
func (w *Window) onContextLost(js.Value, []js.Value) any {
	w.mu.Lock()

	w.lost = true
	w.mu.Unlock()
	w.requestFull()

	return nil
}

// listen adds one DOM listener and keeps it for detach.
func (w *Window) listen(target js.Value, name string, handler func(js.Value, []js.Value) any, opts ...any) {
	fn := js.FuncOf(handler)

	w.listeners = append(w.listeners, listener{target: target, name: name, fn: fn})

	if len(opts) > 0 {
		target.Call("addEventListener", name, fn, opts[0])

		return
	}

	target.Call("addEventListener", name, fn)
}

// detach removes every listener and observer; it is idempotent.
func (w *Window) detach() {
	for _, l := range w.listeners {
		l.target.Call("removeEventListener", l.name, l.fn)
		l.fn.Release()
	}

	w.listeners = nil
	if w.resizeObs.Truthy() {
		w.resizeObs.Call("disconnect")

		w.resizeObs = js.Value{}
	}
}

// observeResize follows the canvas's CSS box when the browser has an observer.
func (w *Window) observeResize() {
	ctor := js.Global().Get("ResizeObserver")
	if !ctor.Truthy() {
		return
	}

	fn := js.FuncOf(func(js.Value, []js.Value) any {
		w.measure(0, 0)

		return nil
	})

	w.funcs = append(w.funcs, fn)
	w.resizeObs = ctor.New(fn)
	w.resizeObs.Call("observe", w.canvas)
}

// onFrame is the rAF callback: signal the loop, or render when none runs.
func (w *Window) onFrame() {
	w.mu.Lock()

	w.frameScheduled = false
	w.rafID = js.Value{}

	running := w.running
	closed := w.closed

	w.inFrame = !closed

	w.mu.Unlock()

	if closed {
		return
	}

	defer func() {
		w.mu.Lock()

		w.inFrame = false

		freed := w.freed
		w.mu.Unlock()

		if freed {
			w.onFrameFn.Release() // Free ran inside the frame and left this Func to us
		}
	}()

	if !running {
		w.ctx.ReportRenderError(w.tick(true))

		return
	}

	select {
	case w.frame <- struct{}{}:
	default:
	}

	w.wakeLoop()
}

func (w *Window) ownsInput() bool {
	root := w.doc
	if w.canvas.Truthy() && w.canvas.Get("getRootNode").Type() == js.TypeFunction {
		root = w.canvas.Call("getRootNode")
	}

	return root.Truthy() && root.Get("activeElement").Equal(w.canvas)
}

// releaseInput drops state that belonged to the previous owner.
func (w *Window) releaseInput() {
	if w.ctx != nil {
		w.ctx.CancelKeys()
		w.ctx.CancelTouches()
	}
}

func (w *Window) takeInput() {
	if !w.ownsInput() {
		w.canvas.Call("focus", map[string]any{"preventScroll": true})
	}
}

// postEvent queues one input event in order and makes sure a loop or a
// frame will drain it; without Run the next rAF tick does.
func (w *Window) postEvent(ev inputEvent) {
	w.mu.Lock()

	var posted bool

	w.queue, posted = w.queue.post(w.closed, ev)

	running := w.running
	w.mu.Unlock()

	if !posted {
		return
	}

	if running {
		w.wakeLoop()

		return
	}

	w.scheduleRender()
}

// dispatchEvents drains the queued input in arrival order.
func (w *Window) dispatchEvents() {
	for {
		w.mu.Lock()

		var ev inputEvent

		ok := false

		if w.queue != nil {
			ev, ok = w.queue.Pop()
		}

		w.mu.Unlock()

		if !ok {
			return
		}

		w.dispatch(ev)
	}
}

// dispatch delivers one event to the context.
func (w *Window) dispatch(ev inputEvent) {
	if w.ctx == nil || w.isClosed() {
		return
	}

	switch ev.kind {
	case evMotion:
		w.ctx.Motion(ev.x, ev.y, ev.mods)
	case evPress:
		w.ctx.Press(ev.x, ev.y, ev.mods)
	case evRelease:
		w.ctx.Release(ev.x, ev.y, ev.mods)
	case evButton:
		w.ctx.Button(ev.x, ev.y, ev.button, ev.release, ev.mods)
	case evContext:
		w.ctx.ContextMenu(ev.x, ev.y, ev.mods)
	case evWheel:
		w.ctx.ScrollPx(ev.x, ev.y, ev.dx, ev.dy, ev.mods)
	case evKey:
		w.ctx.Key(ev.text, ev.keysym, ev.mods)
	case evKeyUp:
		w.ctx.KeyRelease(ev.keysym, ev.mods)
	case evTouch:
		w.ctx.Touch(ev.id, ev.phase, float32(ev.x), float32(ev.y), ev.timestamp, ev.mods)
	case evLeave:
		w.ctx.Motion(offscreen, offscreen, 0)
	case evFocus:
		w.focus(ev.active)
	case evCanvasBlur:
		w.releaseInput()
	case evPaste:
		w.mu.Lock()

		w.clipText, w.clipHave = ev.text, true
		w.mu.Unlock()
		w.ctx.Key("", "v", input.Ctrl)
	}
}

// Losing page focus clears held keys.
func (w *Window) focus(active bool) {
	if !active {
		w.releaseInput()

		if n := w.ctx.Popups.Len(); n > 0 && rasm.IsFullWindowPopup(w.ctx.Popups.At(n-1)) {
			w.ctx.Popups.CloseAll()
		}
	}

	w.mu.Lock()

	cb := w.cb
	w.mu.Unlock()

	if cb.OnFocus != nil {
		cb.OnFocus(cb.Data, w, active)
	}
}

// onCanvasBlur gives the keyboard back to the page.
func (w *Window) onCanvasBlur(js.Value, []js.Value) any {
	w.setDragging(false)
	w.postEvent(inputEvent{kind: evCanvasBlur})

	return nil
}

func (w *Window) dragging() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.drag
}

func (w *Window) setDragging(v bool) {
	w.mu.Lock()

	w.drag = v
	w.mu.Unlock()
}

func (w *Window) inside(x, y int) bool {
	return x >= 0 && y >= 0 && x < w.canvas.Get("width").Int() && y < w.canvas.Get("height").Int()
}

func (w *Window) onMouseDown(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]

	w.takeInput()

	x, y := w.point(e)

	mods := mouseMods(e)
	switch e.Get("button").Int() {
	case 0:
		e.Call("preventDefault") // no text selection drag
		w.setDragging(true)
		w.postEvent(inputEvent{kind: evPress, x: x, y: y, mods: mods | input.Button1})
	case 1:
		e.Call("preventDefault") // no autoscroll
		w.setDragging(true)
		w.postEvent(inputEvent{kind: evButton, x: x, y: y, mods: mods, button: 2})
	}

	return nil
}

func (w *Window) onMouseMove(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	x, y := w.point(e)

	if !w.dragging() && !w.inside(x, y) {
		return nil // the pointer is outside this canvas
	}

	w.postEvent(inputEvent{kind: evMotion, x: x, y: y, mods: mouseMods(e)})

	return nil
}

func (w *Window) onMouseUp(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	x, y := w.point(e)

	if !w.dragging() && (!w.ownsInput() || !w.inside(x, y)) {
		return nil
	}

	w.setDragging(false)

	mods := mouseMods(e)
	switch e.Get("button").Int() {
	case 0:
		w.postEvent(inputEvent{kind: evRelease, x: x, y: y, mods: mods &^ input.Button1})
	case 1:
		w.postEvent(inputEvent{kind: evButton, x: x, y: y, mods: mods, button: 2, release: true})
	case 2:
		w.postEvent(inputEvent{kind: evButton, x: x, y: y, mods: mods, button: 3, release: true})
	}

	return nil
}

func (w *Window) onMouseLeave(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	if args[0].Get("buttons").Int() != 0 {
		return nil // a drag keeps the pointer
	}

	w.postEvent(inputEvent{kind: evLeave})

	return nil
}

// onWheel maps DOM deltas to Rasm pixels, positive right and up.
func (w *Window) onWheel(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]

	w.takeInput()
	e.Call("preventDefault")

	x, y := w.point(e)
	page := w.canvas.Get("height").Int()
	mode := e.Get("deltaMode").Int()
	dx := wheelDevicePixels(e.Get("deltaX").Float(), mode, page, dpr())
	dy := wheelDevicePixels(e.Get("deltaY").Float(), mode, page, dpr())

	if dx == 0 && dy == 0 {
		return nil
	}

	w.postEvent(inputEvent{kind: evWheel, x: x, y: y, dx: dx, dy: -dy, mods: keyMods(e)})

	return nil
}

func (w *Window) onContextMenu(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]

	w.takeInput()
	e.Call("preventDefault")

	x, y := w.point(e)
	w.postEvent(inputEvent{kind: evContext, x: x, y: y, mods: keyMods(e)})

	return nil
}

func (w *Window) onTouch(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	e.Call("preventDefault")

	phase := input.TouchMove

	switch e.Get("type").String() {
	case "touchstart":
		w.takeInput()

		phase = input.TouchDown
	case "touchend":
		phase = input.TouchUp
	case "touchcancel":
		phase = input.TouchCancel
	}

	mods := keyMods(e)
	ts := time.Duration(e.Get("timeStamp").Float() * float64(time.Millisecond))

	list := e.Get("changedTouches")
	for i := range list.Length() {
		t := list.Index(i)
		x, y := w.point(t)
		w.postEvent(inputEvent{
			kind: evTouch, id: t.Get("identifier").Int(), phase: phase,
			x: x, y: y, timestamp: ts, mods: mods,
		})
	}

	return nil
}

func (w *Window) onKey(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	if !w.acceptsKey(e) {
		return nil // a page control or another canvas owns the keyboard
	}

	down := e.Get("type").String() == "keydown"
	key := e.Get("key").String()
	code := e.Get("code").String()
	shift := e.Get("shiftKey").Truthy()
	mods := keyMods(e)

	if down && isPasteChord(key, mods, shift) {
		return nil // the paste event is the only paste path
	}

	if down && mods&input.Ctrl != 0 {
		switch key {
		case "c", "C", "x", "X", "a", "A":
			e.Call("preventDefault") // the toolkit copies; the page has no selection
		}
	}

	ks := keysymName(code, key, shift)
	if ks == "" {
		return nil // a dead key or one the toolkit has no name for
	}

	if down && mods&input.Ctrl == 0 && mods&input.Alt == 0 {
		e.Call("preventDefault") // scrolling and page find stay Rasm's
	}

	if down {
		w.postEvent(inputEvent{kind: evKey, text: keyText(key, mods), keysym: ks, mods: mods})
	} else {
		w.postEvent(inputEvent{kind: evKeyUp, keysym: ks, mods: mods})
	}

	return nil
}

func (w *Window) onBlur(_ js.Value, _ []js.Value) any {
	w.setDragging(false)
	w.postEvent(inputEvent{kind: evFocus, active: false})

	return nil
}

func (w *Window) onFocus(_ js.Value, _ []js.Value) any {
	w.postEvent(inputEvent{kind: evFocus, active: true})

	return nil
}

func (w *Window) onResize(_ js.Value, _ []js.Value) any {
	w.measure(0, 0)

	return nil
}

// onPaste caches the browser's text and lets the toolkit paste it.
func (w *Window) onPaste(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	if !w.acceptsKey(e) {
		return nil // leave page controls, other targets and inactive canvases alone
	}

	e.Call("preventDefault")

	text := ""
	if cd := e.Get("clipboardData"); cd.Truthy() {
		text = cd.Call("getData", "text/plain").String()
	}

	if text == "" {
		return nil
	}

	w.postEvent(inputEvent{kind: evPaste, text: clipIn(text)})

	return nil
}

func (w *Window) acceptsKey(e js.Value) bool {
	return e.Get("target").Equal(w.canvas) && w.ownsInput() && !w.canvas.Get("isContentEditable").Truthy()
}

func (w *Window) chooseRenderer(plan []selection.RendererOption) (recovered, fatal error) {
	retry := false

	return selection.Attach(plan, func(driver gpu.CanvasDriver) error {
		// A failed constructor may have locked the original context type.
		if retry && w.created {
			next := w.canvas.Call("cloneNode", false)
			w.canvas.Call("replaceWith", next)

			w.canvas = next
		}

		back, err := driver.OpenCanvas(w.canvas)
		if err != nil {
			retry = true

			return err
		}

		w.gpuBack, w.rendererName = back, driver.Name()

		return nil
	})
}

// dropGPU releases the canvas backend and returns the raster to software.
func (w *Window) dropGPU() {
	back := w.gpuBack
	if back == nil {
		return
	}

	w.gpuBack = nil
	if w.raster != nil {
		w.raster.DetachSink()
		w.raster.Invalidate()
	}

	back.Close()
}

// fallbackSoftware swaps a lost canvas for a fresh 2D one and redraws.
func (w *Window) fallbackSoftware(cause error) error {
	if w.isClosed() || w.gpuBack == nil {
		return cause
	}

	w.dropGPU()

	old := w.canvas
	focused := w.ownsInput()
	canvas, g2d := replaceCanvas(old)

	if !g2d.Truthy() || canvas.Equal(old) {
		return errors.Join(cause, errors.New("wasm: cannot replace GPU canvas with a 2d canvas"))
	}

	w.unbindCanvas()

	w.canvas, w.g2d = canvas, g2d
	w.dropImage()
	w.bindCanvas()

	if focused {
		w.takeInput()
	}

	w.requestFull()

	return cause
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
