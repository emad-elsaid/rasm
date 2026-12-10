//go:build linux

// The opt-in GPU presentation path: BUI_GPU=gl (EGL-on-X11) or
// BUI_GPU=vulkan (VK_KHR_xlib_surface + VK_KHR_swapchain).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/jezek/xgb/xproto"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/gl"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
)

// gpuEnv is the opt-in switch: BUI_GPU=gl or vulkan asks every new window for
// that presenter. Software stays the default.
const gpuEnv = "BUI_GPU"

var (
	// ErrNoXDisplay means libX11 could not be loaded or XOpenDisplay failed.
	ErrNoXDisplay = errors.New("x11: cannot open the X display for EGL")
	// ErrNoGLPresenter means this window cannot use the GL path.
	ErrNoGLPresenter = errors.New("x11: GL presenter unavailable")
)

// xlib is the two Xlib entry points EGL needs: EGL wants a Display*, and
// xgb talks the protocol without one. Loaded once with purego.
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

// gpuKind is the environment opt-in: "gl", "vulkan" or "".
func gpuKind() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(gpuEnv))) {
	case "gl":
		return "gl"
	case "vulkan", "vk":
		return "vulkan"
	}
	return ""
}

// gpuRequested is the environment opt-in.
func gpuRequested() bool { return gpuKind() != "" }

// syncGPU reconciles the requested presenter with the window's state. It
// must run on the goroutine that renders: the GL context is current on that
// goroutine's OS thread.
func (w *Window) syncGPU() {
	w.mu.Lock()
	want := w.gpuWanted && !w.closed && w.xid != 0 && w.depth != 32
	xid := w.xid
	active := w.glBack != nil || w.vkBack != nil
	glXid := w.glXid
	w.mu.Unlock()
	if active && (!want || glXid != xid) {
		w.gpuTeardown()
		active = false
	}
	if want && !active {
		if err := w.gpuSetup(); err != nil {
			w.mu.Lock()
			w.gpuWanted = false
			w.gpuErr = err
			w.mu.Unlock()
			if os.Getenv("BUI_X11_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "bui x11: GL presenter off: %v\n", err)
			}
		}
	}
}

// gpuSetup creates the requested GPU presenter and attaches its sink to the
// window raster. The caller is the render goroutine.
func (w *Window) gpuSetup() error {
	w.mu.Lock()
	if w.glBack != nil || w.vkBack != nil {
		w.mu.Unlock()
		return nil
	}
	xid, depth, ww, hh := w.xid, w.depth, w.w, w.h
	api := w.gpuAPI
	visual := uint32(0)
	if w.screen != nil {
		visual = uint32(w.screen.RootVisual)
	}
	r := w.raster
	w.mu.Unlock()
	if xid == 0 {
		return fmt.Errorf("%w: no window", ErrNoGLPresenter)
	}
	if r == nil {
		return fmt.Errorf("%w: no raster", ErrNoGLPresenter)
	}
	if depth == 32 {
		return fmt.Errorf("%w: transparent windows stay on software", ErrNoGLPresenter)
	}
	if api == "" {
		api = gpuKind()
	}
	switch api {
	case "gl":
		return w.setupGL(xid, ww, hh, visual, r)
	case "vulkan":
		return w.setupVulkan(xid, ww, hh, r)
	}
	return fmt.Errorf("%w: BUI_GPU is not gl or vulkan", ErrNoGLPresenter)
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
	w.gpuErr = nil
	w.mu.Unlock()
	r.AttachSink(back.Sink())
	r.Invalidate()
	if os.Getenv("BUI_X11_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "bui x11: GL presenter %s\n", back.Info())
	}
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
	w.gpuErr = nil
	w.mu.Unlock()
	r.AttachSink(back.Sink())
	r.Invalidate()
	if os.Getenv("BUI_X11_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "bui x11: Vulkan presenter %s\n", back.Info())
	}
	return nil
}

// gpuTeardown detaches the sink, destroys the surface/swapchain and closes
// the display. The software raster takes over on the next frame.
func (w *Window) gpuTeardown() {
	w.mu.Lock()
	back, vk, dpy := w.glBack, w.vkBack, w.glDpy
	w.glBack, w.vkBack, w.glDpy, w.glXid = nil, nil, 0, 0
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

// gpuFailed records a presentation error and hands the window back to the
// software path.
func (w *Window) gpuFailed(err error) {
	w.mu.Lock()
	w.gpuErr = err
	w.gpuWanted = false
	w.mu.Unlock()
	w.gpuTeardown()
	w.requestFull()
}
