//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"errors"
	"fmt"
	"sync"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/jezek/xgb/xproto"
)

// Runtime coordinates X11 windows and loop callbacks. Its zero value is ready to use.
type Runtime struct {
	mu        sync.Mutex
	windows   []*Window
	work      chan struct{}
	keepAlive bool
	stop      func() bool
	wakeCB    func()
	wake      chan struct{}
}

// NewWindowWithRenderer creates a window that shares this runtime's pump and loop controls.
func (r *Runtime) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	conn, err := connectDisplay()
	if err != nil {
		return nil, fmt.Errorf("x11: connect: %w", err)
	}

	setup := xproto.Setup(conn)
	if setup == nil {
		conn.Close()

		return nil, errors.New("x11: setup failed")
	}

	screen := setup.DefaultScreen(conn)
	if screen == nil {
		conn.Close()

		return nil, errors.New("x11: no default screen")
	}

	atoms, err := internAtoms(conn)
	if err != nil {
		conn.Close()

		return nil, fmt.Errorf("x11: atoms: %w", err)
	}

	mode, err := requestedRenderer(name)
	if err != nil {
		conn.Close()

		return nil, err
	}

	win := initWindow(conn, setup, screen, atoms, ctx, title, width, height)

	win.runtime = r
	win.wake = r.workChan()
	win.gpuAPI = mode
	win.gpuDefault = name
	win.gpuForced = name != ""
	win.gpuWanted = win.gpuAPI != selection.Software

	if !win.createXID(false) {
		conn.Close()

		return nil, errors.New("x11: cannot create the window")
	}

	win.start()

	return win, nil
}

// Quit asks all window loops in this runtime to stop.
func (r *Runtime) Quit() {
	for _, win := range r.snapshot() {
		win.Quit()
	}

	r.Wake()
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

	r.keepAlive = on
	r.mu.Unlock()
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

// WakeInit registers the loop callback for coalesced wake requests and always returns true.
func (r *Runtime) WakeInit(cb func()) bool {
	r.mu.Lock()

	r.wakeCB = cb
	r.mu.Unlock()

	return true
}

// Wake signals the event loop from any goroutine.
func (r *Runtime) Wake() {
	select {
	case r.wakeChan() <- struct{}{}:
	default:
	}
}

func (r *Runtime) snapshot() []*Window {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.windows
}

func (r *Runtime) workChan() chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.work == nil {
		r.work = make(chan struct{}, 1)
	}

	return r.work
}

func (r *Runtime) wakeChan() chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.wake == nil {
		r.wake = make(chan struct{}, 1)
	}

	return r.wake
}

func (r *Runtime) callWake() {
	r.mu.Lock()

	cb := r.wakeCB
	r.mu.Unlock()

	if cb != nil {
		cb()
	}
}

func (r *Runtime) drainWake() {
	select {
	case <-r.wakeChan():
		r.callWake()
	default:
	}
}
