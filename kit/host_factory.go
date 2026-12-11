// The window factory seam: a host bundle registers the platform window, the
// kernel opens windows without importing any platform package.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "errors"

// ErrNoHost is returned when a window cannot be opened (no host registered,
// no display, or the connection failed).
var ErrNoHost = errors.New("no window host")

var (
	newWindowFunc   func(title string, ctx *Context, w, h int) (HostWindow, error)
	windowProbeFunc func() bool
)

// SetWindowFactory registers the platform window constructor. A host bundle
// calls it from init.
func SetWindowFactory(fn func(title string, ctx *Context, w, h int) (HostWindow, error)) {
	newWindowFunc = fn
}

// SetWindowSupported registers the factory's availability probe (an X11
// display, for instance), so Supported reflects what can really open.
func SetWindowSupported(fn func() bool) {
	windowProbeFunc = fn
}

// Supported reports whether a usable window host is registered.
func Supported() bool {
	if newWindowFunc == nil {
		return false
	}
	return windowProbeFunc == nil || windowProbeFunc()
}

// NewWindow opens a host toplevel. It returns ErrNoHost when no factory is
// registered.
func NewWindow(title string, ctx *Context, w, h int) (HostWindow, error) {
	if newWindowFunc == nil {
		return nil, ErrNoHost
	}
	return newWindowFunc(title, ctx, w, h)
}
