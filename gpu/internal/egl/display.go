// SPDX-License-Identifier: GPL-3.0-or-later

// Package egl coordinates display lifetimes across independent EGL clients.
package egl

import "sync"

// shared: EGL returns process-wide handles and eglTerminate invalidates every client.
var displays = struct {
	sync.Mutex
	refs map[uintptr]int
}{refs: make(map[uintptr]int)}

// Acquire initializes a display and retains it on success.
func Acquire(d uintptr, initialize func(uintptr, *int32, *int32) uint32) (major, minor int32, ok bool) {
	displays.Lock()
	defer displays.Unlock()

	if d == 0 || initialize(d, &major, &minor) == 0 {
		return 0, 0, false
	}

	displays.refs[d]++

	return major, minor, true
}

// Release serializes the final termination with the next initialization.
func Release(d uintptr, terminate func(uintptr) uint32) {
	displays.Lock()
	defer displays.Unlock()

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
