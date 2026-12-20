// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"errors"
	"runtime"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

// Window manages a reusable inspector for one desktop window on its UI goroutine.
type Window struct {
	target, panel *kit.Context
	parent, child kit.HostWindow
	view          *Inspector
	timer         kit.Timer
	closing       bool
	traffic       *traffic
}

// New binds to the target context without opening a window or enabling tracing.
func New(target *kit.Context) *Window {
	w := &Window{target: target, traffic: &traffic{}}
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
		return kit.ErrNoHost
	}
	parent, ok := ctx.Host.(kit.HostWindow)
	if !ok || !parent.IsOpen() {
		return kit.ErrNoHost
	}
	if ctx.Trace != nil {
		return errors.New("inspector: target already has a trace")
	}
	view := Attach(ctx)
	panel := kit.NewContext(view.Panel)
	menu.Bind(panel)
	panel.Bind("ctrl+shift+c", func() { view.pick(view.trace.Pick == nil) })
	panel.Bind("escape", func() { view.pick(false) })
	panel.Bind("ctrl+f", func() {
		view.tabs.Select(elementsTab)
		view.search.Activate()
	})
	child, err := ctx.NewWindow("Developer Tools", panel, 1040, 720)
	if err != nil || child == nil {
		view.Close()
		kit.Unbind(panel)
		panel.Free()
		if err == nil {
			return kit.ErrNoHost
		}

		return err
	}

	w.parent, w.child, w.panel = parent, child, panel
	w.view = view
	w.traffic.current.Store(view.network.inbox)
	child.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, kit.HostWindow) bool {
		w.closing = true

		return false
	}})
	child.Show()
	if !w.schedule() {
		w.Close()

		return kit.ErrNoHost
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
	w.traffic.current.Store(nil)
	w.view.Close()
	w.child.Free()
	kit.Unbind(w.panel)
	w.panel.Free()
	*w = Window{target: w.target, traffic: w.traffic}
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
