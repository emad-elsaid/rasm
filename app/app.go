// SPDX-License-Identifier: GPL-3.0-or-later

// Package app manages an application's windows on one UI goroutine.
package app

import (
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
)

// App owns the shared host loop and GPU resources for all its windows.
type App struct {
	caches        rasm.Caches
	gpu           gpu.Runtime
	WindowFactory func(string, *rasm.Context, int, int) (rasm.HostWindow, error) // optional, set before opening windows
	windows       []*Window
	active        windowLoop
	running       bool
	closed        bool
	finalizing    bool
	restart       bool
}

// New creates the application. Use one per process.
func New() *App {
	return new(App)
}

// NewWindow mounts a single detached root widget. During Run it opens after the current callback returns.
func (a *App) NewWindow(title string, root rasm.Widget) *Window {
	return a.NewWindowWith(title, [2]int{}, Opts{}, root)
}

// NewWindowWith mounts root in a configured window. It returns nil after Close
// or if root is missing, uninitialized or already attached.
func (a *App) NewWindowWith(title string, size [2]int, opts Opts, root rasm.Widget) *Window {
	if a.closed {
		return nil
	}

	w := buildWindow(a, title, size, opts, root)
	if w == nil {
		return nil
	}

	a.windows = append(a.windows, w)
	a.refresh()

	return w
}

// Run opens pending windows and dispatches events until the last window closes, the loop quits, or an error occurs.
func (a *App) Run() error {
	return a.RunFor(0)
}

// RunFor limits the shared loop to d when positive, leaving live windows open.
func (a *App) RunFor(d time.Duration) error {
	if a == nil || a.closed || len(a.windows) == 0 {
		return ErrAppClosed
	}

	if a.running {
		return nil
	}

	a.running = true
	defer func() { a.running = false }()

	var end time.Time

	for len(a.windows) > 0 && !a.closed {
		if err := a.openWindows(); err != nil {
			return err
		}

		if a.reap() || len(a.windows) == 0 {
			continue
		}

		if d > 0 {
			if end.IsZero() {
				end = time.Now().Add(d)
			}

			d = time.Until(end)
			if d <= 0 {
				break
			}
		}

		err := a.dispatch(a.windows[0].Host, d)
		changed := a.reap() || a.restart

		if err != nil || !changed {
			return err
		}
	}

	return nil
}

// Close stops dispatch and releases all windows before closing the GPU.
func (a *App) Close() {
	if a == nil {
		return
	}

	if a.active != nil {
		if !a.closed {
			a.closed = true
			a.active.Quit()
		}

		return
	}

	a.closed = true
	if a.finalizing {
		return
	}

	for len(a.windows) > 0 {
		w := a.windows[len(a.windows)-1]
		w.Close()

		if w.Ctx != nil {
			return
		}
	}

	a.caches.Close()
	a.gpu.Close()
}

func (a *App) openWindows() error {
	for i := 0; i < len(a.windows); {
		w := a.windows[i]
		if w.Host == nil {
			if _, err := w.Open(); err != nil {
				return err
			}
		}

		if i < len(a.windows) && a.windows[i] == w {
			i++
		} else {
			i = 0 // A callback removed earlier windows.
		}
	}

	return nil
}

type windowLoop interface {
	Run() error
	RunFor(d time.Duration) error
	Quit()
}

func (a *App) dispatch(h windowLoop, d time.Duration) error {
	a.restart = false
	a.active = h

	defer func() { a.active = nil }()

	if d > 0 {
		return h.RunFor(d)
	}

	return h.Run()
}

func (a *App) refresh() {
	if a.active != nil && !a.restart && !a.closed {
		a.restart = true
		a.active.Quit()
	}
}

func (a *App) reap() bool {
	if a.closed {
		a.Close()

		return false
	}

	changed := false

	for {
		i := slices.IndexFunc(a.windows, func(w *Window) bool {
			return w.closed || (w.Host != nil && !w.Host.IsOpen())
		})
		if i < 0 {
			return changed
		}

		changed = true

		a.windows[i].finalizeClose()
	}
}

func (a *App) remove(w *Window) {
	if i := slices.Index(a.windows, w); i >= 0 {
		a.windows = slices.Delete(a.windows, i, i+1)
	}
}

func (a *App) windowFactory() func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	if a.WindowFactory == nil {
		a.WindowFactory = host.Options{}.WindowFactory()
	}

	return a.WindowFactory
}
