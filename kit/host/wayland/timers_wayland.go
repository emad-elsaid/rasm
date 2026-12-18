//go:build linux && !js

// Host timers, frame timers and the loop wait computation.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit"
)

// User timers have positive IDs and host timers have negative IDs.
type windowTimer struct {
	id  int
	due time.Time
	fn  func()
}

// After schedules f on the loop after delay, returning nil if f is nil or no slot is free.
func (w *Window) After(delay time.Duration, f func()) kit.Timer {
	if f == nil {
		return nil
	}
	w.mu.Lock()
	idx := w.freeTimer()
	if idx < 0 {
		w.mu.Unlock()

		return nil
	}
	w.nextHostTimer--
	key := w.nextHostTimer
	w.timers[idx] = windowTimer{id: key, due: time.Now().Add(max(0, delay)), fn: f}
	w.mu.Unlock()
	w.host.signal()

	return timerHandle{w: w, key: key}
}

type timerHandle struct {
	w   *Window
	key int
}

func (t timerHandle) Stop() {
	t.w.mu.Lock()
	for i := range t.w.timers {
		if t.w.timers[i].id == t.key {
			t.w.timers[i] = windowTimer{}
		}
	}
	t.w.mu.Unlock()
}

// freeTimer returns a free slot (-1: none). Caller holds mu.
func (w *Window) freeTimer() int {
	for i := range w.timers {
		if w.timers[i].id == 0 {
			return i
		}
	}

	return -1
}

// Timer schedules a one-shot event after delay and returns a positive ID or -1 if full.
func (w *Window) Timer(delay time.Duration) int {
	w.mu.Lock()
	idx := w.freeTimer()
	if idx < 0 {
		w.mu.Unlock()

		return -1
	}
	id := w.nextTimer
	w.nextTimer++
	w.timers[idx] = windowTimer{id: id, due: time.Now().Add(max(0, delay))}
	w.mu.Unlock()
	w.host.signal()

	return id
}

// CancelTimer cancels a pending timer by ID and ignores unknown IDs.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()
	for i := range w.timers {
		if w.timers[i].id == id {
			w.timers[i] = windowTimer{}
		}
	}
	w.mu.Unlock()
}

func (h *hostState) runDueTimers() {
	now := time.Now()
	h.initMu.Lock()
	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()

	for _, win := range windows {
		win.mu.Lock()
		if !win.open {
			win.mu.Unlock()
			continue
		}
		var due []windowTimer

		for i := range win.timers {
			t := &win.timers[i]
			if t.id != 0 && !t.due.After(now) {
				due = append(due, *t)
				*t = windowTimer{}
			}
		}
		cb := win.cb
		win.mu.Unlock()

		for _, t := range due {
			win.mu.Lock()
			open := win.open
			win.mu.Unlock()
			if !open {
				break
			}
			if t.fn != nil {
				t.fn()
				continue
			}
			if cb.OnTimer != nil {
				cb.OnTimer(cb.Data, win, t.id)
			}
		}
	}
}

// nextWait returns the delay until the next timer, frame or key repeat.
func (h *hostState) nextWait() time.Duration {
	wait := time.Duration(-1)
	now := time.Now()
	h.initMu.Lock()
	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()

	for _, win := range windows {
		win.mu.Lock()
		if !win.open {
			win.mu.Unlock()
			continue
		}
		if win.renderPending && win.configured && win.frameCB == nil {
			hold := win.holdUntil.Sub(now)
			if hold <= 0 {
				win.mu.Unlock()

				return 0
			}
			wait = sooner(wait, hold)
		}

		for i := range win.timers {
			if win.timers[i].id == 0 {
				continue
			}
			wait = sooner(wait, max(0, win.timers[i].due.Sub(now)))
		}
		win.mu.Unlock()
	}
	if h.repeatKey != 0 {
		wait = sooner(wait, max(0, h.repeatDue.Sub(now)))
	}

	return wait
}

func sooner(wait, d time.Duration) time.Duration {
	if wait < 0 || d < wait {
		return d
	}

	return wait
}

// runRepeat repeats the held key at the compositor's rate.
func (h *hostState) runRepeat() {
	if h.repeatKey == 0 || h.keyboardWin == nil || h.repeatRate <= 0 {
		return
	}

	t := time.Now()
	for h.repeatKey != 0 && !t.Before(h.repeatDue) {
		h.sendKey(h.keyboardWin, h.repeatKey, true)
		h.repeatDue = h.repeatDue.Add(time.Second / time.Duration(h.repeatRate))
	}
}
