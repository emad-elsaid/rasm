//go:build linux

// Host timers, frame timers and the due-timer queue.
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"cmp"
	"slices"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
)

const maxTimers = 64

type windowTimer struct {
	id   int
	key  int64
	due  time.Time
	user bool
	fn   func() // host timer callback (Host.After)
}

// Host.After schedules f on the loop; Stop cancels it.
func (w *Window) After(ms int, f func()) kit.Timer {
	if f == nil {
		return nil
	}
	w.mu.Lock()
	if len(w.timers) >= maxTimers {
		w.mu.Unlock()
		return nil
	}
	key := w.nextHostTimer
	w.nextHostTimer--
	w.timers[key] = &windowTimer{key: key, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond), fn: f}
	w.mu.Unlock()
	w.wakeLoop()
	return timerHandle{w: w, key: key}
}

type timerHandle struct {
	w   *Window
	key int64
}

// Timer is BK_window_timer: a one-shot user timer, id > 0.
func (w *Window) Timer(ms int) int {
	w.mu.Lock()
	if len(w.timers) >= maxTimers {
		w.mu.Unlock()
		return -1
	}
	id := w.nextTimer
	w.nextTimer++
	w.timers[int64(id)] = &windowTimer{id: id, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond), user: true}
	w.mu.Unlock()
	w.wakeLoop()
	return id
}

// CancelTimer is BK_window_cancel_timer.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()
	delete(w.timers, int64(id))
	w.mu.Unlock()
}

func (w *Window) waitDuration() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.xid == 0 {
		return -1 // run_timers / next_wait skip a window with no xid
	}
	wait := time.Duration(-1)
	if w.renderPending {
		wait = 0
		if !w.frameDue.IsZero() {
			wait = time.Until(w.frameDue)
			if wait < 0 {
				wait = 0
			}
		}
	}
	now := time.Now()
	for _, t := range w.timers {
		d := t.due.Sub(now)
		if d < 0 {
			d = 0
		}
		if wait < 0 || d < wait {
			wait = d
		}
	}
	return wait
}

func (w *Window) runDueTimers() {
	now := time.Now()
	var due []windowTimer
	w.mu.Lock()
	if w.xid == 0 { // run_timers only visits open windows
		w.mu.Unlock()
		return
	}
	for key, t := range w.timers {
		if !t.due.After(now) {
			due = append(due, *t)
			delete(w.timers, key)
		}
	}
	cb := w.cb
	w.mu.Unlock()
	slices.SortFunc(due, func(a, b windowTimer) int { return cmp.Compare(a.id, b.id) })
	for _, t := range due {
		if t.user {
			if cb.OnTimer != nil {
				cb.OnTimer(cb.Data, w, t.id)
			}
		} else if t.fn != nil {
			t.fn()
		}
		w.mu.Lock()
		closed := w.xid == 0 // C stops run_timers once the window is gone
		w.mu.Unlock()
		if closed {
			return
		}
	}
}

func refreshInterval() time.Duration { return time.Second / 60 }

func (h timerHandle) Stop() {
	h.w.mu.Lock()
	delete(h.w.timers, h.key)
	h.w.mu.Unlock()
}
