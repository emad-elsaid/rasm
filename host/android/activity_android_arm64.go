// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"bytes"
	"sync/atomic"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
)

// Activity is the main looper's bridge across NativeActivity recreation.
type Activity struct {
	path        [4096]byte
	looper      looperState
	events      [2]int32
	wake        int32
	ready       atomic.Uint64
	keyboard    atomic.Uint32
	overflow    atomic.Bool
	resumed     atomic.Bool
	extent      atomic.Uint64
	surface     atomic.Uintptr
	pixels      []byte
	editorText  []byte
	editorBusy  atomic.Uint32
	claimed     atomic.Bool
	clipCommand atomic.Uint32
	clipLength  int32
	clipText    []byte
}

// FilesDir returns the Activity's internal files directory.
func (a *Activity) FilesDir() string {
	return string(a.path[:bytes.IndexByte(a.path[:], 0)])
}

// Renderers lists the Android renderers in automatic selection order.
func Renderers() []selection.RendererOption {
	return selection.Candidates(selection.Android, "")
}

// NewWindow claims the Activity for ctx until Free. An empty renderer uses RASM_GPU.
func (a *Activity) NewWindow(ctx *rasm.Context, renderer string, trace func(string)) (*Window, error) {
	if ctx == nil || a == nil || a.events[0] == a.events[1] || !a.claimed.CompareAndSwap(false, true) {
		return nil, rasm.ErrNoHost
	}

	mode, err := selection.RendererRequest(renderer)
	if err != nil {
		a.claimed.Store(false)

		return nil, err
	}

	plan, explicit, err := selection.PlanRenderers(mode, selection.Android, Renderers())
	if err != nil {
		a.claimed.Store(false)

		return nil, err
	}

	w := &Window{Activity: a, ctx: ctx, prev: ctx.Host, trace: trace, auto: !explicit}

	recovered, err := selection.Attach(plan, func(driver gpu.AndroidDriver) error {
		back, openErr := driver.OpenAndroid()
		if openErr != nil {
			return openErr
		}

		w.backend, w.rendererName = back, driver.Name()

		return nil
	})
	if err != nil {
		a.claimed.Store(false)

		return nil, err
	}

	ctx.ReportRenderError(recovered)
	ctx.SetHost(w)

	if trace != nil {
		trace("renderer " + w.RendererName())
	}

	return w, nil
}

// A native pointer is aligned. The looper replaces the borrowed marker (1)
// with 2 when destruction must wait for the UI loop to finish presenting.
func (a *Activity) borrowSurface() uintptr {
	p := a.surface.Load()
	if p <= 2 || !a.surface.CompareAndSwap(p, 1) {
		return 0
	}

	return p
}

func (a *Activity) returnSurface(p uintptr) {
	if !a.surface.CompareAndSwap(1, p) {
		a.surface.Store(0)
		wakeSurface(a)
	}
}

func wakeSurface(a *Activity)
