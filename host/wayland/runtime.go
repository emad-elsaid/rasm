//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"errors"
	"os"
	"sync"

	"github.com/emad-elsaid/rasm"
)

// Runtime shares a display and event loop between windows created on one UI goroutine.
type Runtime struct {
	mu          sync.Mutex
	host        *hostState
	keepAlive   bool
	stop        func() bool
	wakeCB      func()
	wakePending bool
}

// NewWindowWithRenderer opens the display on first use and shares it until the last window is freed.
func (r *Runtime) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, errors.New("wayland: WAYLAND_DISPLAY is not set")
	}

	h := r.state()

	win, err := h.createWindow(title, ctx, width, height, name)
	if err != nil {
		h.releaseIfIdle()

		return nil, err
	}

	h.waitConfigure(win, configureTimeout)
	win.mu.Lock()

	configured := win.configured
	win.mu.Unlock()

	if !configured {
		err := h.err()
		if err == nil {
			err = errors.New("wayland: the surface was not configured")
		}

		win.Free()

		return nil, err
	}

	h.startReader()

	return win, nil
}

// Quit stops the current event loop.
func (r *Runtime) Quit() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.host != nil {
		r.host.quitLoop()
	}
}

// KeepAlive reports whether the loop continues without an open window.
func (r *Runtime) KeepAlive() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.keepAlive
}

// SetKeepAlive controls whether the loop continues without an open window.
func (r *Runtime) SetKeepAlive(on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.keepAlive = on
	if r.host != nil {
		r.host.signal()
	}
}

// StopCheck returns the current loop stop predicate, or nil if unset.
func (r *Runtime) StopCheck() func() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.stop
}

// SetStopCheck sets the loop stop predicate or clears it with nil.
func (r *Runtime) SetStopCheck(stop func() bool) {
	r.mu.Lock()

	r.stop = stop
	r.mu.Unlock()
}

// WakeInit registers the UI loop callback for coalesced Wake requests.
func (r *Runtime) WakeInit(cb func()) bool {
	r.mu.Lock()

	r.wakeCB = cb
	r.mu.Unlock()

	return true
}

// Wake signals the event loop from any goroutine.
func (r *Runtime) Wake() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.wakePending = true
	if r.host != nil {
		r.host.signal()
	}
}

func (r *Runtime) state() *hostState {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.host == nil {
		r.host = &hostState{runtime: r, wake: make(chan struct{}, 1)}
		if r.wakePending {
			r.host.signal()
		}
	}

	return r.host
}
