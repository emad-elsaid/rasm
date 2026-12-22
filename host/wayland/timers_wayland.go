//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Host timers, frame timers and the loop wait computation.

package wayland

import (
	"time"
)

// User timers have positive IDs and host timers have negative IDs.
type windowTimer struct {
	id  int
	due time.Time
	fn  func()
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

func sooner(wait, d time.Duration) time.Duration {
	if wait < 0 || d < wait {
		return d
	}

	return wait
}
