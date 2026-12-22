// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"time"
)

type timer struct {
	due time.Time
	fn  func()
}

// Stop cancels a pending callback on the UI goroutine.
func (t *timer) Stop() {
	t.fn = nil
}

func signedCoord(v uint64) int {
	return int(v&0x7fffffff) - int(v&0x80000000)
}
