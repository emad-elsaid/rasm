//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"sync/atomic"
	"time"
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
