//go:build linux

// The opt-in EGL-on-X11 presentation path: BUI_GPU=gl or SetGPU(true).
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

	"github.com/emad-elsaid/bui-go/gpu/backends/gl"
)

// gpuEnv is the opt-in switch: BUI_GPU=gl asks every new window for the GL
// presenter. Software stays the default.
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

// gpuRequested is the environment opt-in.
func gpuRequested() bool {
	return strings.EqualFold(os.Getenv(gpuEnv), "gl")
}

// syncGPU reconciles the requested presenter with the window's state. It
// must run on the goroutine that renders: the GL context is current on that
// goroutine's OS thread.
func (w *Window) syncGPU() {
	w.mu.Lock()
	want := w.gpuWanted && !w.closed && w.xid != 0 && w.depth != 32
	xid := w.xid
	active := w.glBack != nil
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

// gpuSetup creates the X11 EGL presenter and attaches its sink to the
// window raster. The caller is the render goroutine.
func (w *Window) gpuSetup() error {
	w.mu.Lock()
	if w.glBack != nil {
		w.mu.Unlock()
		return nil
	}
	xid, depth, ww, hh := w.xid, w.depth, w.w, w.h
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

// gpuTeardown detaches the sink, destroys the surface and closes the
// context. The software raster takes over on the next frame.
func (w *Window) gpuTeardown() {
	w.mu.Lock()
	back, dpy := w.glBack, w.glDpy
	w.glBack, w.glDpy, w.glXid = nil, 0, 0
	w.mu.Unlock()
	if back == nil && dpy == 0 {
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
