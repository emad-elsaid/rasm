// SPDX-License-Identifier: GPL-3.0-or-later

// Package egl coordinates display lifetimes across independent EGL clients.
package egl

import "sync"

// Displays tracks native handles shared by one GPU runtime.
type Displays struct {
	mu     sync.Mutex
	refs   map[uintptr]int
	closed bool
}

// Acquire initializes a display and retains it on success.
func (displays *Displays) Acquire(
	d uintptr,
	initialize func(uintptr, *int32, *int32) uint32,
) (major, minor int32, ok bool) {
	displays.mu.Lock()
	defer displays.mu.Unlock()

	if displays.closed || d == 0 || initialize(d, &major, &minor) == 0 {
		return 0, 0, false
	}

	if displays.refs == nil {
		displays.refs = make(map[uintptr]int)
	}

	displays.refs[d]++

	return major, minor, true
}

// Release serializes the final termination with the next initialization.
func (displays *Displays) Release(d uintptr, terminate func(uintptr) uint32) {
	displays.mu.Lock()
	defer displays.mu.Unlock()

	switch displays.refs[d] {
	case 0:
		return
	case 1:
		delete(displays.refs, d)

		if terminate != nil {
			terminate(d)
		}
	default:
		displays.refs[d]--
	}
}

// Close prevents new leases; existing clients release on their owning threads.
func (displays *Displays) Close() {
	displays.mu.Lock()

	displays.closed = true
	displays.mu.Unlock()
}
