// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// Host provides window services to a context; NoHost supports headless use.
type Host interface {
	Request()                                  // schedule a render
	SetCursor(cursor int)                      // change the pointer shape
	Warp(x, y int)                             // move the pointer
	ClipGet() (string, bool)                   // the clipboard, if the host has one
	ClipSet(text string)                       // write to the system clipboard
	Data() any                                 // the host's own object
	CanSchedule() bool                         // whether After actually schedules
	After(delay time.Duration, f func()) Timer // call f later; a no-op Timer when unsupported
}

// Timer cancels a pending After.
type Timer interface{ Stop() }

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

// noTimer is the Timer of an After that did not schedule.
type noTimer struct{}

func (noTimer) Stop() {}

// HostFuncs adapts functions to Host, for tests and embedding hosts.
// Nil functions are no-ops.
type HostFuncs struct {
	RequestFunc   func()
	CursorFunc    func(cursor int)
	WarpFunc      func(x, y int)
	ClipGetFunc   func() (string, bool)
	ClipImageFunc func() (ClipboardImage, bool)
	ClipSetFunc   func(text string)
	DataFunc      func() any
	CanSchedule_  bool
	AfterFunc     func(delay time.Duration, f func()) Timer
}

// Request asks the host to schedule a redraw.
func (h HostFuncs) Request() {
	if h.RequestFunc != nil {
		h.RequestFunc()
	}
}

// SetCursor forwards a pointer shape to the host.
func (h HostFuncs) SetCursor(cursor int) {
	if h.CursorFunc != nil {
		h.CursorFunc(cursor)
	}
}

// Warp asks the host to move the pointer to the given coordinates.
func (h HostFuncs) Warp(x, y int) {
	if h.WarpFunc != nil {
		h.WarpFunc(x, y)
	}
}

// ClipGet reads the host clipboard or reports it unavailable.
func (h HostFuncs) ClipGet() (string, bool) {
	if h.ClipGetFunc != nil {
		return h.ClipGetFunc()
	}

	return "", false
}

// ClipImage reads encoded image data when the host provides it.
func (h HostFuncs) ClipImage() (ClipboardImage, bool) {
	if h.ClipImageFunc != nil {
		return h.ClipImageFunc()
	}

	return ClipboardImage{}, false
}

// ClipSet writes text if the host provides a clipboard setter.
func (h HostFuncs) ClipSet(text string) {
	if h.ClipSetFunc != nil {
		h.ClipSetFunc(text)
	}
}

// Data returns the host object or nil when DataFunc is unset.
func (h HostFuncs) Data() any {
	if h.DataFunc != nil {
		return h.DataFunc()
	}

	return nil
}

// CanSchedule requires both the scheduling flag and a timer callback.
func (h HostFuncs) CanSchedule() bool {
	return h.CanSchedule_ && h.AfterFunc != nil
}

// After schedules f after delay or returns an inert timer if AfterFunc is nil.
func (h HostFuncs) After(delay time.Duration, f func()) Timer {
	if h.AfterFunc == nil {
		return noTimer{}
	}

	return h.AfterFunc(delay, f)
}

func (h HostFuncs) hasImageClipboard() bool {
	return h.ClipImageFunc != nil
}
