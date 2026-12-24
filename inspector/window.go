// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"errors"
	"net/http"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm"
)

// Window manages a reusable inspector for one desktop window on its UI goroutine.
type Window struct {
	target, panel *rasm.Context
	parent, child rasm.HostWindow
	view          *Inspector
	timer         rasm.Timer
	closing       bool
	traffic       *atomic.Pointer[inbox]
}

// New binds to the target context without opening a window or enabling tracing.
func New(target *rasm.Context) *Window {
	w := &Window{target: target, traffic: new(atomic.Pointer[inbox])}
	if target != nil {
		target.OnFree(func() {
			w.Close()

			w.target = nil
		})
	}

	return w
}

// Show opens or reuses the inspector and returns immediately to the target's event loop.
func (w *Window) Show() error {
	if w.child != nil && w.child.IsOpen() && w.parent.IsOpen() && w.target.Host == w.parent {
		w.closing = false
		w.child.Show()

		return nil
	}

	w.Close()

	ctx := w.target
	if ctx == nil || ctx.NewWindow == nil || runtime.GOOS == "js" || runtime.GOOS == "android" {
		return rasm.ErrNoHost
	}

	parent, ok := ctx.Host.(rasm.HostWindow)
	if !ok || !parent.IsOpen() {
		return rasm.ErrNoHost
	}

	if ctx.Trace != nil {
		return errors.New("inspector: target already has a trace")
	}

	view := Attach(ctx)
	panel := view.newPanelContext()

	child, err := ctx.NewWindow("Developer Tools", panel, 1040, 720)
	if err != nil || child == nil {
		view.Close()
		rasm.Unbind(panel)
		panel.Free()

		if err == nil {
			return rasm.ErrNoHost
		}

		return err
	}

	w.parent, w.child, w.panel = parent, child, panel
	w.view = view
	w.traffic.Store(view.network.inbox)
	child.SetCallbacks(rasm.WindowCallbacks{OnClose: func(any, rasm.HostWindow) bool {
		w.closing = true

		return false
	}})
	child.Show()

	if !w.schedule() {
		w.Close()

		return rasm.ErrNoHost
	}

	ctx.FullDirty = true
	ctx.Request()

	return nil
}

// Close releases the inspector window and trace; Show can reopen it.
func (w *Window) Close() {
	if w.child == nil {
		return
	}

	if w.timer != nil {
		w.timer.Stop()
	}

	w.traffic.Store(nil)
	w.view.Close()
	w.child.Free()
	rasm.Unbind(w.panel)
	w.panel.Free()

	*w = Window{target: w.target, traffic: w.traffic}
}

// Log appends an application message to the open console on the UI goroutine.
func (w *Window) Log(message string) {
	if w.view != nil {
		w.view.write(message)
	}
}

// Transport wraps a client's transport to record response metadata while open; nil uses http.DefaultTransport.
func (w *Window) Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}

	return &transport{base, w.traffic}
}

func (w *Window) schedule() bool {
	clock := w.child
	if _, ok := w.child.(interface{ PollPending() }); ok {
		clock = w.parent
	}

	view := w.view

	if !clock.CanSchedule() {
		return false
	}

	w.timer = clock.After(time.Second/60, func() {
		if w.view == view {
			w.tick()
		}
	})

	return w.timer != nil
}

func (w *Window) tick() {
	i := w.view
	if poller, ok := w.child.(interface{ PollPending() }); ok {
		poller.PollPending()

		if i != w.view {
			return
		}
	}

	if w.closing || !w.parent.IsOpen() || !w.child.IsOpen() || w.target.Host != w.parent {
		w.Close()

		return
	}

	i.syncHighlight()
	i.drainRequests()

	if i.dirty || i.memoryDue() || (!i.flashUntil.IsZero() && time.Now().After(i.flashUntil)) {
		i.Refresh()
	}

	if i == w.view && !w.schedule() {
		w.Close()
	}
}
