//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm"
)

type timer struct {
	app     *Application
	due     time.Time
	fn      func()
	stopped atomic.Bool
}

// Stop cancels a pending callback.
func (t *timer) Stop() {
	if !t.stopped.Swap(true) {
		t.app.wake()
	}
}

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
