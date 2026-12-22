//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// Host timers, frame timers and the due-timer queue.

package x11

import (
	"time"
)

type windowTimer struct {
	id   int
	key  int64
	due  time.Time
	user bool
	fn   func() // host timer callback (Host.After)
}

type timerHandle struct {
	w   *Window
	key int64
}

func (h timerHandle) Stop() {
	h.w.mu.Lock()
	delete(h.w.timers, h.key)
	h.w.mu.Unlock()
}
