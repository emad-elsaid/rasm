//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Host timers, frame timers and the loop wait computation.

package wayland

import (
	"time"

	"github.com/emad-elsaid/rasm"
)

// User timers have positive IDs and host timers have negative IDs.
type windowTimer struct {
	id  int
	due time.Time
	fn  func()
}

// After schedules f on the loop after delay, returning nil if f is nil.
func (w *Window) After(delay time.Duration, f func()) rasm.Timer {
	if f == nil {
		return nil
	}

	w.mu.Lock()

	idx := w.freeTimer()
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

// freeTimer reuses an idle slot or grows the timer list while mu is held.
func (w *Window) freeTimer() int {
	for i := range w.timers {
		if w.timers[i].id == 0 {
			return i
		}
	}

	w.timers = append(w.timers, windowTimer{})

	return len(w.timers) - 1
}

// Timer schedules a one-shot event after delay and returns its positive ID.
func (w *Window) Timer(delay time.Duration) int {
	w.mu.Lock()

	idx := w.freeTimer()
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

		if win.frameReady() {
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
