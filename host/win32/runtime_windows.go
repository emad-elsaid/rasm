// SPDX-License-Identifier: GPL-3.0-or-later

package win32

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host/selection"
	"golang.org/x/sys/windows"
)

// Runtime owns one window class and one UI thread while windows are open.
type Runtime struct {
	thread *uiThread
}

// NewRuntime creates a Win32 owner for related windows on one goroutine.
func NewRuntime() *Runtime {
	return new(Runtime)
}

// NewWindow creates a window sharing the runtime's event loop.
func (rt *Runtime) NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return rt.NewWindowWithRenderer(title, ctx, width, height, "")
}

// NewWindowWithRenderer selects a renderer for this window instead of the environment default.
func (rt *Runtime) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	mode string,
) (*Window, error) {
	if ctx == nil {
		return nil, errors.New("win32: missing context")
	}

	mode, err := selection.RendererRequest(mode)
	if err != nil {
		return nil, err
	}

	plan, _, err := selection.PlanRenderers(mode, selection.Win32, RendererCandidates())
	if err != nil {
		return nil, err
	}

	w, err := rt.openWindow(title, ctx)
	if err != nil {
		return nil, err
	}

	w.SetSize(width, height)

	w.raster = gpu.NewRaster(w.width, w.height)

	recovered, err := selection.Attach(plan, func(driver gpu.Win32Driver) error {
		back, openErr := driver.OpenWin32(w.hwnd)
		if openErr != nil {
			return openErr
		}

		w.backend, w.rendererName = back, driver.Name()
		w.raster.AttachSink(back.Sink())

		return nil
	})
	if err != nil {
		w.Free()

		return nil, err
	}

	ctx.ReportRenderError(recovered)

	return w, nil
}

func (rt *Runtime) openWindow(title string, ctx *rasm.Context) (*Window, error) {
	name, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return nil, err
	}

	thread, err := rt.lockThread()
	if err != nil {
		return nil, err
	}

	class := thread.class

	const defaultPos = 0x80000000

	createWindow := class.user.NewProc("CreateWindowExW")
	restore := class.perMonitor()
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class.name)), uintptr(unsafe.Pointer(name)),
		style, defaultPos, defaultPos, 1, 1, 0, 0, class.instance, 0)

	restore()

	if hwnd == 0 {
		thread.release()

		return nil, fmt.Errorf("win32: create window: %w", err)
	}

	w := &Window{class: class, hwnd: hwnd, thread: thread, ctx: ctx, prev: ctx.Host, keys: make(map[uintptr]string)}
	if err := w.attach(); err != nil {
		_, _, _ = class.user.NewProc("DestroyWindow").Call(hwnd)

		thread.release()

		return nil, err
	}

	w.open.Store(true)
	w.paced.Store(true)

	thread.windows[hwnd] = w
	_, _, _ = w.class.shell.NewProc("DragAcceptFiles").Call(hwnd, 1)

	ctx.SetHost(w)
	w.syncDPI()

	return w, nil
}

func (rt *Runtime) lockThread() (*uiThread, error) {
	runtime.LockOSThread()

	id := windows.GetCurrentThreadId()
	if thread := rt.thread; thread != nil {
		if thread.id != id {
			runtime.UnlockOSThread()

			return nil, errors.New("win32: runtime belongs to another thread")
		}

		thread.refs++

		return thread, nil
	}

	c, err := newWindowClass(rt)
	if err != nil {
		runtime.UnlockOSThread()

		return nil, err
	}

	if thread := c.activeLoop(id); thread != nil {
		thread.refs++

		return thread, nil
	}

	if err := c.registerClass(); err != nil {
		runtime.UnlockOSThread()

		return nil, err
	}

	thread := &uiThread{class: c, id: id, refs: 1, windows: make(map[uintptr]*Window)}
	name, _ := windows.UTF16PtrFromString("TaskbarButtonCreated")

	thread.taskbarCreated, _, _ = c.user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(name)))
	rt.thread = thread

	return thread, nil
}
