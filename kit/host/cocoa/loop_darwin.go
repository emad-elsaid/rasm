//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
)

type timer struct {
	due     time.Time
	fn      func()
	stopped atomic.Bool
}

// Stop cancels a pending callback.
func (t *timer) Stop() {
	t.stopped.Store(true)
}

// CanSchedule reports whether the window can run timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After queues a one-shot callback on the main thread.
func (w *Window) After(delay time.Duration, fn func()) kit.Timer {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.IsOpen() || fn == nil {
		return nil
	}
	t := &timer{due: time.Now().Add(delay), fn: fn}
	w.timers = append(w.timers, t)

	return t
}

// Request coalesces redraws, including those from worker goroutines.
func (w *Window) Request() {
	w.pending.Store(true)
}

// RequestFrame schedules a frame callback with optional 60 Hz pacing.
func (w *Window) RequestFrame(vsync bool) {
	w.vsync.Store(vsync)
	w.frame.Store(true)
	w.Request()
}

// Run processes application events until this window closes or quits.
func (w *Window) Run() {
	w.RunFor(0)
}

// RunFor limits the event loop duration when d is positive.
func (w *Window) RunFor(d time.Duration) {
	if w.running {
		return
	}
	w.running = true
	w.quit.Store(false)
	defer func() { w.running = false }()
	end := time.Now().Add(d)

	for w.IsOpen() && !w.quit.Load() {
		wait := time.Second / 60
		if d > 0 {
			wait = min(wait, time.Until(end))
			if wait <= 0 {
				return
			}
		}
		w.processEvents(wait)
	}
}

// Running reports whether the window owns the application loop.
func (w *Window) Running() bool {
	return w.running
}

// Quit unwinds the loop without destroying the window.
func (w *Window) Quit() {
	w.quit.Store(true)
}

// Pump drains available events and returns the open window count.
func (w *Window) Pump() int {
	if !w.running {
		w.processEvents(0)
	}

	return len(app.windows)
}

func (w *Window) processEvents(wait time.Duration) {
	defer pool()()
	deadline := time.Now().Add(wait)

	for _, win := range app.windows {
		win.tick(time.Now())
		deadline = win.deadline(deadline)
	}
	if !w.IsOpen() || w.quit.Load() {
		return
	}
	send(app.id, "updateWindows")
	send(class("CATransaction"), "flush")
	until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", max(0, time.Until(deadline).Seconds()))

	for range 128 {
		event := send(app.id, "nextEventMatchingMask:untilDate:inMode:dequeue:", ^uint64(0), until, app.mode, true)
		if event == 0 {
			break
		}
		if get[int](event, "type") == 11 && get[uint64](event, "modifierFlags")&(1<<20) != 0 {
			send(send(send(event, "window"), "firstResponder"), "keyUp:", event)
		} else {
			send(app.id, "sendEvent:", event)
		}
		if !w.IsOpen() || w.quit.Load() {
			break
		}
		until = 0
	}
}

func (w *Window) deadline(end time.Time) time.Time {
	if w.pending.Load() && w.due.Before(end) {
		end = w.due
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, t := range w.timers {
		if t.due.Before(end) {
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

	if w.IsOpen() && w.pending.Load() && !now.Before(w.due) {
		w.render(w.frames == 0)
		w.due = time.Time{}
		if w.vsync.Load() || w.ctx.Animating() {
			w.due = now.Add(time.Second / 60)
		}
	}
}
