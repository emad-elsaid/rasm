//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later
// DOM listeners to Rasm input, dispatched on the window's loop.

package wasm

import (
	"strings"
	"syscall/js"
	"time"

	"github.com/emad-elsaid/rasm"
)

// attach installs the listeners and the frame callback.
func (w *Window) attach() {
	w.onFrameFn = js.FuncOf(func(js.Value, []js.Value) any {
		w.onFrame()

		return nil
	})

	w.bindCanvas()
	w.listen(w.win, "mousemove", w.onMouseMove)
	w.listen(w.win, "mouseup", w.onMouseUp)
	w.listen(w.win, "keydown", w.onKey)
	w.listen(w.win, "keyup", w.onKey)
	w.listen(w.win, "blur", w.onBlur)
	w.listen(w.win, "focus", w.onFocus)
	w.listen(w.win, "resize", w.onResize)
	w.listen(w.doc, "paste", w.onPaste)
}

// bindCanvas installs the listeners and resize observer owned by the current canvas.
func (w *Window) bindCanvas() {
	w.listen(w.canvas, "mousedown", w.onMouseDown)
	w.listen(w.canvas, "focus", w.onCanvasFocus)
	w.listen(w.canvas, "blur", w.onCanvasBlur)
	w.listen(w.canvas, "mouseleave", w.onMouseLeave)
	w.listen(w.canvas, "wheel", w.onWheel, map[string]any{"passive": false})

	w.listen(w.canvas, "contextmenu", w.onContextMenu)
	w.listen(w.canvas, "touchstart", w.onTouch, map[string]any{"passive": false})
	w.listen(w.canvas, "touchmove", w.onTouch, map[string]any{"passive": false})
	w.listen(w.canvas, "touchend", w.onTouch)
	w.listen(w.canvas, "touchcancel", w.onTouch)

	if w.gpuBack != nil {
		w.listen(w.canvas, "webglcontextlost", w.onContextLost)
	}

	w.observeResize()
}

// unbindCanvas removes what bindCanvas installed, leaving window and document listeners.
func (w *Window) unbindCanvas() {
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

// shared: only one canvas can own document-level keyboard, paste and pointer input.
var activeWindow *Window

func (w *Window) ownsInput() bool {
	return activeWindow == w
}

// releaseInput drops state that belonged to the previous owner.
func (w *Window) releaseInput() {
	w.setDragging(false)

	if w.ctx != nil {
		w.ctx.KeyHeld = ""
		w.ctx.CancelTouches()
	}
}

func (w *Window) takeInput() {
	if activeWindow != nil && activeWindow != w {
		activeWindow.releaseInput()
	}

	activeWindow = w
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
	case evPaste:
		w.mu.Lock()

		w.clipText, w.clipHave = ev.text, true
		w.mu.Unlock()
		w.ctx.Key("", "v", rasm.Ctrl)
	}
}

// Losing page focus clears held keys.
func (w *Window) focus(active bool) {
	if !active {
		w.setDragging(false)

		w.ctx.KeyHeld = ""
		w.ctx.CancelTouches()

		if n := len(w.ctx.Popups); n > 0 && rasm.IsFullWindowPopup(w.ctx.Popups[n-1]) {
			w.ctx.ClosePopups()
		}
	}

	w.mu.Lock()

	cb := w.cb
	w.mu.Unlock()

	if cb.OnFocus != nil {
		cb.OnFocus(cb.Data, w, active)
	}
}

// -- mouse --

func (w *Window) onCanvasFocus(js.Value, []js.Value) any {
	w.takeInput()

	return nil
}

// onCanvasBlur gives the keyboard back to the page.
func (w *Window) onCanvasBlur(js.Value, []js.Value) any {
	if w.ownsInput() {
		w.releaseInput()

		activeWindow = nil
	}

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
		w.canvas.Call("focus")
		w.setDragging(true)
		w.postEvent(inputEvent{kind: evPress, x: x, y: y, mods: mods | rasm.Button1})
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
		w.postEvent(inputEvent{kind: evRelease, x: x, y: y, mods: mods &^ rasm.Button1})
	case 1:
		w.postEvent(inputEvent{kind: evButton, x: x, y: y, mods: mods, button: 2, release: true})
	case 2:
		w.postEvent(inputEvent{kind: evButton, x: x, y: y, mods: mods, button: 3, release: true})
	}

	return nil
}

func (w *Window) onMouseLeave(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() || !w.ownsInput() {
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

// -- touch --

func (w *Window) onTouch(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	e.Call("preventDefault")

	phase := rasm.TouchMove

	switch e.Get("type").String() {
	case "touchstart":
		w.takeInput()

		phase = rasm.TouchDown
	case "touchend":
		phase = rasm.TouchUp
	case "touchcancel":
		phase = rasm.TouchCancel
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

// -- keyboard --

func (w *Window) onKey(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	if ignoreKeyTarget(e.Get("target")) || !w.ownsInput() {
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

	if down && mods&rasm.Ctrl != 0 {
		switch key {
		case "c", "C", "x", "X", "a", "A":
			e.Call("preventDefault") // the toolkit copies; the page has no selection
		}
	}

	ks := keysymName(code, key, shift)
	if ks == "" {
		return nil // a dead key or one the toolkit has no name for
	}

	if down && mods&rasm.Ctrl == 0 && mods&rasm.Alt == 0 {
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

// -- clipboard events --

// onPaste caches the browser's text and lets the toolkit paste it.
func (w *Window) onPaste(_ js.Value, args []js.Value) any {
	if len(args) == 0 || w.isClosed() {
		return nil
	}

	e := args[0]
	target := e.Get("target")

	if ignoreKeyTarget(target) || !w.ownsInput() || !target.Equal(w.canvas) {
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

// -- modifiers --

func keyMods(e js.Value) int {
	return modsFor(e.Get("shiftKey").Truthy(), e.Get("ctrlKey").Truthy(),
		e.Get("altKey").Truthy(), e.Get("metaKey").Truthy())
}

func mouseMods(e js.Value) int {
	mods := keyMods(e)
	if e.Get("buttons").Int()&1 != 0 {
		mods |= rasm.Button1
	}

	return mods
}

// ignoreKeyTarget reports a focused page control, which keeps the keys.
func ignoreKeyTarget(t js.Value) bool {
	if !t.Truthy() {
		return false
	}

	switch strings.ToLower(t.Get("tagName").String()) {
	case "input", "textarea", "select":
		return true
	}

	return t.Get("isContentEditable").Truthy()
}
