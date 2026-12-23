// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// NoHost is the headless host: every call is a no-op.
type NoHost struct{}

// Request ignores redraw requests in headless mode.
func (NoHost) Request() {}

// SetCursor ignores pointer shape changes.
func (NoHost) SetCursor(int) {}

// Warp leaves the pointer in place.
func (NoHost) Warp(int, int) {}

// ClipGet reports that no system clipboard is available.
func (NoHost) ClipGet() (string, bool) {
	return "", false
}

// ClipSet discards clipboard writes.
func (NoHost) ClipSet(string) {}

// Data returns nil because no window is attached.
func (NoHost) Data() any {
	return nil
}

// CanSchedule reports false in headless mode.
func (NoHost) CanSchedule() bool {
	return false
}

// After returns an inert timer without invoking the callback.
func (NoHost) After(time.Duration, func()) Timer {
	return noTimer{}
}
