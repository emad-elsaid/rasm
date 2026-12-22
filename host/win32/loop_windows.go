// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"golang.org/x/sys/windows"
)

type message struct {
	hwnd    uintptr
	id      uint32
	wp, lp  uintptr
	stamp   uint32
	x, y    int32
	private uint32
}

type timer struct {
	due     time.Time
	fn      func()
	stopped atomic.Bool
}

func (t *timer) Stop() {
	t.stopped.Store(true)
}

// CanSchedule reports whether the event loop accepts new timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After queues a one-shot callback for the UI thread.
func (w *Window) After(delay time.Duration, fn func()) rasm.Timer {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.IsOpen() || fn == nil {
		return nil
	}

	t := &timer{due: time.Now().Add(delay), fn: fn}

	w.timers = append(w.timers, t)
	w.wake()

	return t
}

// Request coalesces redraw requests from any goroutine.
func (w *Window) Request() {
	if w.IsOpen() && !w.pending.Swap(true) {
		w.wake()
	}
}

// RequestFrame schedules a callback with optional software pacing.
func (w *Window) RequestFrame(vsync bool) {
	w.syncFrame.Store(vsync)
	w.frame.Store(true)
	w.Request()
}

// Run dispatches events until close or Quit.
func (w *Window) Run() error {
	return w.RunFor(0)
}

// RunFor dispatches events for at most d, or indefinitely for nonpositive d.
func (w *Window) RunFor(d time.Duration) error {
	if !w.thread.current() || w.running || w.freed {
		return nil
	}

	w.running = true
	w.quit.Store(false)

	var failure error

	prev := w.thread.failLoop

	w.thread.failLoop = func(err error) {
		if failure == nil {
			failure = err

			w.Quit()
		}
	}

	defer func() {
		w.thread.failLoop = prev
		w.running = false
	}()

	var end time.Time

	if d > 0 {
		end = time.Now().Add(d)
	}

	for w.IsOpen() && !w.quit.Load() && (end.IsZero() || time.Now().Before(end)) {
		next := w.process(end)
		if !w.IsOpen() || w.quit.Load() {
			break
		}

		timeout := uintptr(0xffffffff)

		if !next.IsZero() {
			ms := max(0, time.Until(next).Milliseconds())

			timeout = uintptr(min(ms+1, 0xfffffffe))

			if !time.Now().Before(next) {
				continue
			}
		}

		_, _, _ = w.class.wait.Call(0, 0, timeout, 0x4ff, 4)
	}

	return failure
}

// Running reports whether this window is driving the thread's queue.
func (w *Window) Running() bool {
	return w.running
}

// Quit wakes the loop and leaves the window open.
func (w *Window) Quit() {
	w.quit.Store(true)
	w.wake()
}

// Pump processes ready events without blocking and counts open windows on this thread.
func (w *Window) Pump() int {
	if !w.thread.current() || w.freed {
		return 0
	}

	if w.running {
		return len(w.thread.windows)
	}

	w.process(time.Now())

	return len(w.thread.windows)
}

func (w *Window) wake() {
	if w.IsOpen() {
		_, _, _ = w.class.post.Call(w.hwnd, 0, 0, 0)
	}
}

func (w *Window) process(end time.Time) time.Time {
	var msg message

	for range 128 {
		ok, _, _ := w.class.peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
		if ok == 0 {
			break
		}

		if msg.id == 0x12 {
			w.Quit()

			break
		}

		translated, _, _ := w.class.translate.Call(uintptr(unsafe.Pointer(&msg)))

		_, _, _ = w.class.dispatch.Call(uintptr(unsafe.Pointer(&msg)))

		if translated != 0 && msg.id == 0x100 && w.thread.windows[msg.hwnd] != nil && !w.dispatchCharacters(msg.hwnd) {
			w.Quit()

			break
		}
	}

	for _, win := range w.thread.windows {
		end = win.tick(end)
	}

	return end
}

// TranslateMessage posts WM_CHAR behind any key-up already queued.
func (w *Window) dispatchCharacters(hwnd uintptr) bool {
	var ch message

	for {
		ok, _, _ := w.class.peek.Call(uintptr(unsafe.Pointer(&ch)), hwnd, 0x102, 0x102, 1)
		if ok == 0 {
			return true
		}

		if ch.id == 0x12 {
			return false
		}

		_, _, _ = w.class.dispatch.Call(uintptr(unsafe.Pointer(&ch)))
	}
}

func (w *Window) tick(end time.Time) time.Time {
	now := time.Now()

	var due []*timer

	w.mu.Lock()

	keep := w.timers[:0]

	for _, t := range w.timers {
		if t.stopped.Load() {
			continue
		}

		if !t.due.After(now) {
			due = append(due, t)

			continue
		}

		keep = append(keep, t)
		if end.IsZero() || t.due.Before(end) {
			end = t.due
		}
	}

	clear(w.timers[len(keep):])

	w.timers = keep
	w.mu.Unlock()

	for _, t := range due {
		if w.IsOpen() && !t.stopped.Swap(true) {
			t.fn()
		}
	}

	if !w.IsOpen() || w.minimized || !w.pending.Load() {
		return end
	}

	if w.paced.Load() && w.syncFrame.Load() && now.Before(w.next) {
		if end.IsZero() || w.next.Before(end) {
			return w.next
		}

		return end
	}

	accelerated := w.backend != nil
	w.frameResult(accelerated, w.render(w.frames == 0))

	return end
}

func (w *Window) attach() error {
	var pin runtime.Pinner

	pin.Pin(w)

	proc := windows.NewCallback(windowProc)
	ok, _, err := w.class.subclass.Call(w.hwnd, proc, 1, uintptr(unsafe.Pointer(w)))

	if ok == 0 {
		pin.Unpin()

		return err
	}

	// The native subclass holds a pointer, not a Go GC root.
	w.detached = make(chan struct{})
	go func() {
		<-w.detached
		pin.Unpin()
	}()

	return nil
}

func windowProc(hwnd, id, wp, lp, _ uintptr, w *Window) uintptr {
	if id == 0x82 { // WM_NCDESTROY
		_, _, _ = w.class.removeSubclass.Call(hwnd, windows.NewCallback(windowProc), 1)
		defer close(w.detached)
	} else if w.IsOpen() {
		if result, handled := w.message(id, wp, lp); handled {
			return result
		}
	}

	result, _, _ := w.class.defaultSubclass.Call(hwnd, id, wp, lp)
	runtime.KeepAlive(w)

	return result
}

func (w *Window) message(id, wp, lp uintptr) (uintptr, bool) {
	if id != 0 && id == w.thread.taskbarCreated {
		w.taskbarReady = true
		if w.progressState != 0 {
			w.applyProgress()
		}

		return 0, true
	}

	switch id {
	case 0x02: // WM_DESTROY
		w.destroyed()

	case 0x05: // WM_SIZE
		w.minimized = wp == 1
		if !w.minimized {
			w.syncSize()

			_, _, _ = w.class.invalidate.Call(w.hwnd, 0, 0)
		}
	case 7, 8:
		if id == 8 {
			w.ctx.KeyHeld = ""
			clear(w.keys)

			w.surrogate = 0
			w.ctx.Cancel(0)
		}

		if w.cb.OnFocus != nil {
			w.cb.OnFocus(w.cb.Data, w, id == 7)
		}

	case 0x0f: // WM_PAINT
		accelerated := w.backend != nil
		w.frameResult(accelerated, w.paint())

	case 0x10: // WM_CLOSE
		if w.cb.OnClose == nil || w.cb.OnClose(w.cb.Data, w) {
			w.Close()
		}

	case 0x20: // WM_SETCURSOR
		if lp&0xffff != 1 {
			return 0, false
		}

		w.applyCursor()

		return 1, true
	case 0x2e0: // WM_DPICHANGED
		w.dpiChanged(lp)
	default:
		return 0, w.input(id, wp, lp)
	}

	return 0, true
}

func (w *Window) dpiChanged(lp uintptr) {
	var r rect

	_, _, _ = w.class.copyMemory.Call(uintptr(unsafe.Pointer(&r)), lp, unsafe.Sizeof(r))

	w.syncDPI()

	_, _, _ = w.class.setWindowPos.Call(
		w.hwnd,
		0,
		intArg(r.left),
		intArg(r.top),
		intArg(r.right-r.left),
		intArg(r.bottom-r.top),
		0x14,
	)
}

func (w *Window) destroyed() {
	w.open.Store(false)
	w.detachGPU()
	delete(w.thread.windows, w.hwnd)

	if w.ctx.OnHostClosed != nil {
		w.ctx.OnHostClosed()
	}

	w.mu.Lock()

	w.timers = nil
	w.mu.Unlock()
}
