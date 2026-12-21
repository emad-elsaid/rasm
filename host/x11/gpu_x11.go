//go:build linux

// The automatic GPU path: Vulkan, then GL, then software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/jezek/xgb/xproto"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
)

// gpuEnv is the renderer switch: RASM_GPU=auto|vulkan|vk|gl|software.
const gpuEnv = selection.RendererEnv

// shared: callers distinguish X display failures from GPU presenter failures with errors.Is.
var (
	// ErrNoXDisplay means libX11 could not be loaded or XOpenDisplay failed.
	ErrNoXDisplay = errors.New("x11: cannot open the X display for EGL")
	// ErrNoGLPresenter means this window cannot use a GPU presenter.
	ErrNoGLPresenter = errors.New("x11: GPU presenter unavailable")
)

// RendererCandidates lists the X11 renderers in priority order.
func RendererCandidates() []selection.RendererOption {
	display := os.Getenv("DISPLAY") != ""
	vkOK, glOK := display && vulkan.Available(), display && gl.Available()
	vkDetail, glDetail := "", ""

	if !display {
		vkDetail, glDetail = "DISPLAY is not set", "DISPLAY is not set"
	} else {
		if !vkOK {
			vkDetail = "libvulkan does not load"
		}

		if !glOK {
			glDetail = "libEGL/libGLESv2 do not load"
		}
	}

	return []selection.RendererOption{
		{Name: selection.Vulkan, Available: vkOK, Detail: vkDetail},
		{Name: selection.GL, Available: glOK, Detail: glDetail},
		{Name: selection.Software, Available: true},
	}
}

// requestedRenderer reads the override or RASM_GPU; errors stay visible.
func requestedRenderer(name string) (string, error) {
	mode, err := selection.RendererRequest(name)
	if err != nil {
		return selection.Software, err
	}

	return mode, nil
}

// shared: EGL windows resolve Xlib's display entry points once because xgb has no Display*.
var xlib struct {
	once  sync.Once
	open  func(uintptr) uintptr
	close func(uintptr) int32
	err   error
}

func loadXlib() error {
	xlib.once.Do(func() {
		lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW)
		if err != nil {
			xlib.err = fmt.Errorf("%w: %v", ErrNoXDisplay, err)

			return
		}

		p, err := purego.Dlsym(lib, "XOpenDisplay")
		if err != nil || p == 0 {
			xlib.err = fmt.Errorf("%w: missing XOpenDisplay", ErrNoXDisplay)

			return
		}

		purego.RegisterFunc(&xlib.open, p)

		if q, err := purego.Dlsym(lib, "XCloseDisplay"); err == nil && q != 0 {
			purego.RegisterFunc(&xlib.close, q)
		}

		// the library stays loaded: a window may attach after another tore down
	})

	return xlib.err
}

// openXDisplay opens the process's X display (nil: $DISPLAY).
func openXDisplay() (uintptr, error) {
	if err := loadXlib(); err != nil {
		return 0, err
	}

	dpy := xlib.open(0)
	if dpy == 0 {
		return 0, ErrNoXDisplay
	}

	return dpy, nil
}

// closeXDisplay closes a display opened by openXDisplay.
func closeXDisplay(dpy uintptr) {
	if dpy != 0 && xlib.close != nil {
		xlib.close(dpy)
	}
}

// syncGPU reconciles the requested renderer with the window's state. It
// must run on the goroutine that renders: the GL context is current on that
// goroutine's OS thread.
func (w *Window) syncGPU() error {
	w.mu.Lock()

	want := w.gpuWanted && !w.closed && w.xid != 0
	xid := w.xid
	active := w.glBack != nil || w.vkBack != nil
	glXid := w.glXid
	dirty := w.gpuDirty

	w.gpuDirty = false
	w.mu.Unlock()

	if active && (dirty || !want || glXid != xid) {
		w.gpuTeardown()

		active = false
	}

	if !want || active {
		return nil
	}

	err := w.gpuSetup()
	w.mu.Lock()

	attached := w.glBack != nil || w.vkBack != nil
	if !attached {
		w.gpuWanted = false // software was selected
	}

	w.mu.Unlock()

	if err != nil {
		w.requestFull()
	}

	return err
}

// gpuSetup walks the renderer plan and attaches the first one that works.
// An explicit choice is tried alone; auto walks Vulkan, GL, software.
func (w *Window) gpuSetup() error {
	w.mu.Lock()

	if w.glBack != nil || w.vkBack != nil {
		w.mu.Unlock()

		return nil
	}

	xid, depth, ww, hh := w.xid, w.depth, w.w, w.h
	api, forced := w.gpuAPI, w.gpuForced
	visual := uint32(0)

	if w.screen != nil {
		visual = uint32(w.screen.RootVisual)
	}

	r := w.raster
	w.mu.Unlock()

	if err := validateGPUTarget(xid, r); err != nil {
		return err
	}

	plan, explicit, err := rendererPlan(api, forced, depth)
	if err != nil {
		return err
	}

	var failures []error

	for _, opt := range plan {
		if opt.Name == selection.Software {
			break
		}

		switch opt.Name {
		case selection.Vulkan:
			err = w.setupVulkan(xid, ww, hh, r)
		case selection.GL:
			err = w.setupGL(xid, ww, hh, visual, r)
		default:
			err = fmt.Errorf("%w: %s", ErrNoGLPresenter, opt.Name)
		}

		if err == nil {
			break
		}

		failures = append(failures, fmt.Errorf("%s: %w", opt.Name, err))
		if explicit {
			return failures[0]
		}
	}

	if len(failures) > 0 {
		w.ctx.ReportRenderError(errors.Join(failures...))
	}

	return nil
}

func validateGPUTarget(xid xproto.Window, r *gpu.Raster) error {
	if xid == 0 {
		return fmt.Errorf("%w: no window", ErrNoGLPresenter)
	}

	if r == nil {
		return fmt.Errorf("%w: no raster", ErrNoGLPresenter)
	}

	return nil
}

func rendererPlan(api string, forced bool, depth int) ([]selection.RendererOption, bool, error) {
	if !forced {
		mode, err := requestedRenderer("")
		if err != nil {
			return nil, false, err
		}

		api = mode
	}

	if api == "" {
		api = selection.Auto
	}

	if depth == 32 {
		if api == selection.Auto || api == selection.Software {
			return nil, false, nil // software is the plan for transparent windows
		}

		return nil, false, fmt.Errorf("%w: transparent windows stay on software", ErrNoGLPresenter)
	}

	return selection.PlanRenderers(api, selection.X11, RendererCandidates())
}

// setupGL creates the EGL-on-X11 presenter for the window.
func (w *Window) setupGL(xid xproto.Window, ww, hh int, visual uint32, r *gpu.Raster) error {
	dpy, err := openXDisplay()
	if err != nil {
		return err
	}

	back, err := gl.NewWithConfig(gl.Config{
		Display: dpy, Visual: visual, Width: ww, Height: hh,
	})
	if err != nil {
		closeXDisplay(dpy)

		return err
	}

	if err := back.AttachWindow(dpy, uint32(xid), ww, hh); err != nil {
		back.Close()
		closeXDisplay(dpy)

		return err
	}

	w.mu.Lock()

	w.glBack, w.glDpy, w.glXid = back, dpy, xid
	if !back.SetVSync(!w.unpaced) {
		w.unpaced = false
	}

	w.gpuActive = selection.GL
	w.mu.Unlock()
	r.AttachSink(back.Sink())
	r.Invalidate()
	debugGPU("GL presenter %s", back.Info())

	return nil
}

// setupVulkan creates the Vulkan presenter with an Xlib surface on the
// window's display; Present blits each frame into a swapchain image.
func (w *Window) setupVulkan(xid xproto.Window, ww, hh int, r *gpu.Raster) error {
	dpy, err := openXDisplay()
	if err != nil {
		return err
	}

	back, err := vulkan.NewWithConfig(vulkan.Config{
		Display: dpy, Window: uintptr(uint32(xid)), Width: ww, Height: hh,
	})
	if err != nil {
		closeXDisplay(dpy)

		return err
	}

	if !back.SurfaceAttached() {
		back.Close()
		closeXDisplay(dpy)

		return fmt.Errorf("%w: no Vulkan surface", ErrNoGLPresenter)
	}

	w.mu.Lock()

	w.vkBack, w.glDpy, w.glXid = back, dpy, xid
	if !back.SetVSync(!w.unpaced) {
		w.unpaced = false
	}

	w.gpuActive = selection.Vulkan
	w.mu.Unlock()
	r.AttachSink(back.Sink())
	r.Invalidate()
	debugGPU("Vulkan presenter %s", back.Info())

	return nil
}

// gpuTeardown detaches the sink, destroys the surface/swapchain and closes
// the display. The software raster takes over on the next frame.
func (w *Window) gpuTeardown() {
	w.mu.Lock()

	back, vk, dpy := w.glBack, w.vkBack, w.glDpy

	w.glBack, w.vkBack, w.glDpy, w.glXid = nil, nil, 0, 0
	w.gpuActive = ""
	w.mu.Unlock()

	if back == nil && vk == nil && dpy == 0 {
		return
	}

	if w.raster != nil {
		w.raster.DetachSink()
		w.raster.Invalidate()
	}

	if back != nil {
		back.Detach()
		back.Close()
	}

	if vk != nil {
		vk.Close()
	}

	closeXDisplay(dpy)
}

// gpuFailed schedules a full software redraw after a failed GPU frame.
func (w *Window) gpuFailed() {
	w.mu.Lock()

	w.gpuWanted = false
	w.mu.Unlock()
	w.gpuTeardown()
	w.requestFull()
}

// debugGPU reports renderer setup under the host's debug switches.
func debugGPU(format string, args ...any) {
	if os.Getenv("RASM_X11_DEBUG") == "" && os.Getenv("RASM_HOST_DEBUG") == "" {
		return
	}

	fmt.Fprintf(os.Stderr, "rasm x11: "+format+"\n", args...)
}
