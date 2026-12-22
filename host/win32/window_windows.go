// SPDX-License-Identifier: GPL-3.0-or-later

// Package win32 hosts Rasm windows on their creating Windows thread.
package win32

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/d3d11"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"golang.org/x/sys/windows"
)

const style = 0xcf0000 // WS_OVERLAPPEDWINDOW

// intArg packs a signed Win32 INT into the low 32 bits of a syscall argument.
func intArg(v int32) uintptr {
	return uintptr(int64(v) & math.MaxUint32)
}

type rect struct{ left, top, right, bottom int32 }

type classDescriptor struct {
	style                              uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}

type windowClass struct {
	classDescriptor
	runtime                                                             *Runtime
	subclass, removeSubclass, defaultSubclass                           *windows.LazyProc
	getSubclass                                                         *windows.LazyProc
	user, shell, kernel                                                 *windows.LazyDLL
	copyMemory, globalLock, globalUnlock, openClipboard, closeClipboard *windows.LazyProc
	getKeyState, setCapture, releaseCapture, trackMouse, loadCursor     *windows.LazyProc
	setCursor, screenToClient, peek, translate, dispatch                *windows.LazyProc
	wait, post, defaultProc, invalidate, beginPaint                     *windows.LazyProc
	endPaint, getDC, releaseDC, stretch, createCOM                      *windows.LazyProc
	getClientRect, setWindowPos, adjustRect, getDPI, threadDPI          *windows.LazyProc
}

// Runtime owns one window class and one UI thread while windows are open.
type Runtime struct {
	thread *uiThread
}

// NewRuntime creates a Win32 owner for related windows on one goroutine.
func NewRuntime() *Runtime {
	return new(Runtime)
}

// Window owns one HWND, its presentation resources and its pending callbacks.
type Window struct {
	class    *windowClass
	detached chan struct{}
	hostutil.ClipboardPolicy

	taskbarReady  bool
	progressState int
	progressValue float32
	backend       *d3d11.Backend

	hwnd                                                   uintptr
	thread                                                 *uiThread
	keys                                                   map[uintptr]string
	ctx                                                    *rasm.Context
	prev                                                   rasm.Host
	cb                                                     rasm.WindowCallbacks
	raster                                                 *gpu.Raster
	width, height, frames                                  int
	dpi, cursor                                            uintptr
	surrogate                                              rune
	tracking, captured, drawing, running, freed, minimized bool
	open, pending, frame, quit, paced, syncFrame           atomic.Bool
	next                                                   time.Time
	mu                                                     sync.Mutex
	timers                                                 []*timer
}

// Available reports whether Windows provides the required per-monitor DPI functions.
func Available() bool {
	user := windows.NewLazySystemDLL("user32.dll")
	if err := user.Load(); err != nil {
		return false
	}

	defer func() { _ = windows.FreeLibrary(windows.Handle(user.Handle())) }()

	return supportsDPI(user)
}

func supportsDPI(user *windows.LazyDLL) bool {
	return user.NewProc("SetThreadDpiAwarenessContext").Find() == nil &&
		user.NewProc("AdjustWindowRectExForDpi").Find() == nil &&
		user.NewProc("GetDpiForWindow").Find() == nil
}

// NewWindow pins the caller to its UI thread until Free, initially hiding the window.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return NewRuntime().NewWindow(title, ctx, width, height)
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

	renderer, err := selection.ResolveRenderer(mode, selection.Win32, RendererCandidates())
	if err != nil {
		return nil, err
	}

	w, err := rt.openWindow(title, ctx)
	if err != nil {
		return nil, err
	}

	w.SetSize(width, height)

	w.raster = gpu.NewRaster(w.width, w.height)
	if renderer.Name == selection.D3D11 {
		w.backend, err = d3d11.New(w.hwnd)
		switch {
		case err == nil:
			w.raster.AttachSink(w.backend.Sink())
		case renderer.Mode == selection.D3D11:
			w.Free()

			return nil, err
		default:
			ctx.ReportRenderError(err)
		}
	}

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

// Show makes the window visible and schedules its first paint.
func (w *Window) Show() {
	if w.active() {
		_, _, _ = w.class.user.NewProc("ShowWindow").Call(w.hwnd, 5)
		w.Request()
	}
}

// Close destroys the native window without invoking the user-close veto.
func (w *Window) Close() {
	if w.active() {
		_, _, _ = w.class.user.NewProc("DestroyWindow").Call(w.hwnd)
	}
}

// Free closes the window and restores the previous context host on the creating goroutine.
func (w *Window) Free() {
	if !w.thread.current() || w.freed {
		return
	}

	w.freed = true
	w.Close()

	if w.IsOpen() {
		w.freed = false

		return
	}

	if w.ctx.Host == w {
		w.ctx.SetHost(w.prev)
	}

	w.thread.release()
}

// IsOpen reports whether the HWND is still live.
func (w *Window) IsOpen() bool {
	return w.open.Load()
}

// Handle returns the Win32 window identifier or zero after close.
func (w *Window) Handle() uint32 {
	if !w.IsOpen() {
		return 0
	}

	return uint32(w.hwnd & math.MaxUint32)
}

// Data exposes this window to the context.
func (w *Window) Data() any {
	return w
}

// SetCallbacks replaces the UI-thread event handlers.
func (w *Window) SetCallbacks(cb rasm.WindowCallbacks) {
	if w.active() {
		w.cb = cb
	}
}

// SetTitle updates the Unicode window caption.
func (w *Window) SetTitle(title string) {
	if name, err := windows.UTF16PtrFromString(title); err == nil && w.active() {
		_, _, _ = w.class.user.NewProc("SetWindowTextW").Call(w.hwnd, uintptr(unsafe.Pointer(name)))
	}
}

// SetSize requests a client area in physical pixels.
func (w *Window) SetSize(width, height int) {
	if !w.active() {
		return
	}

	r := rect{right: int32(min(max(width, 1), math.MaxInt32)), bottom: int32(min(max(height, 1), math.MaxInt32))}

	defer w.class.perMonitor()()

	_, _, _ = w.class.adjustRect.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0, w.dpi)
	_, _, _ = w.class.setWindowPos.Call(w.hwnd, 0, 0, 0, intArg(r.right-r.left), intArg(r.bottom-r.top), 0x16)
	w.syncSize()
}

// Resize sets the surface size in pixels.
func (w *Window) Resize(width, height int) {
	w.SetSize(width, height)
}

// Size returns the client dimensions in pixels.
func (w *Window) Size() (int, int) {
	return w.GetSize()
}

// GetSize returns the last usable client size, or zero after close.
func (w *Window) GetSize() (int, int) {
	if !w.IsOpen() {
		return 0, 0
	}

	return w.width, w.height
}

// WM applies visibility, stacking and focus requests.
func (w *Window) WM(key string, a, _ float64) {
	if !w.active() {
		return
	}

	switch key {
	case "focus", "lift":
		w.Show()

		_, _, _ = w.class.user.NewProc("SetForegroundWindow").Call(w.hwnd)
	case "lower":
		_, _, _ = w.class.setWindowPos.Call(w.hwnd, 1, 0, 0, 0, 0, 0x13)
	case "state":
		commands := [...]uintptr{9, 6, 0, 3}
		if a >= 0 && a < 4 {
			_, _, _ = w.class.user.NewProc("ShowWindow").Call(w.hwnd, commands[int(a)])
		}
	}
}

// WMGet reports the display scale, primary screen size or client pointer position.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	if !w.active() {
		return 0, 0, false
	}

	switch key {
	case "scale":
		return float64(w.dpi) / 96, float64(w.dpi) / 96, true
	case "screen":
		metric := w.class.user.NewProc("GetSystemMetrics")
		x, _, _ := metric.Call(0)
		y, _, _ := metric.Call(1)

		return float64(x), float64(y), true
	case "pointer":
		return float64(w.ctx.PointerX), float64(w.ctx.PointerY), true
	}

	return 0, 0, false
}

// SetProgress queues the latest state until Explorer creates the taskbar button.
func (w *Window) SetProgress(state int, value float32) bool {
	if !w.active() || state < desktop.None || state > desktop.Error || w.thread.taskbarCreated == 0 {
		return false
	}

	w.progressState, w.progressValue = state, rasm.ClampF(value, 0, 1)

	return !w.taskbarReady || w.applyProgress()
}

func (w *Window) applyProgress() bool {
	flags := [...]uintptr{
		desktop.None:          0,
		desktop.Normal:        2,
		desktop.Indeterminate: 1,
		desktop.Paused:        8,
		desktop.Error:         4,
	}
	state := w.progressState

	err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	switch {
	case err == nil, errors.Is(err, syscall.Errno(1)):
		defer windows.CoUninitialize()
	case errors.Is(err, syscall.Errno(windows.RPC_E_CHANGED_MODE)):
	default:
		return false
	}

	clsid, _ := windows.GUIDFromString("{56FDF344-FD6D-11D0-958A-006097C9A090}")
	iid, _ := windows.GUIDFromString("{EA1AFB91-9E28-4B86-90E9-9E9F8A5EEFAF}")

	var taskbar *struct{ table *[11]uintptr }

	hr, _, _ := w.class.createCOM.Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)),
		uintptr(unsafe.Pointer(&taskbar)))

	if hr&0x80000000 != 0 || taskbar == nil {
		return false
	}

	this := uintptr(unsafe.Pointer(taskbar))
	defer func() { _, _, _ = syscall.SyscallN(taskbar.table[2], this) }()

	hr, _, _ = syscall.SyscallN(taskbar.table[3], this)
	if hr&0x80000000 != 0 {
		return false
	}

	hr, _, _ = syscall.SyscallN(taskbar.table[10], this, w.hwnd, flags[state])
	if hr&0x80000000 != 0 || flags[state] < 2 {
		return hr&0x80000000 == 0
	}

	completed := uintptr(w.progressValue * 10000)
	if unsafe.Sizeof(this) == 4 {
		hr, _, _ = syscall.SyscallN(taskbar.table[9], this, w.hwnd, completed, 0, 10000, 0)
	} else {
		hr, _, _ = syscall.SyscallN(taskbar.table[9], this, w.hwnd, completed, 10000)
	}

	return hr&0x80000000 == 0
}

func (w *Window) active() bool {
	return w.IsOpen() && w.thread.current()
}

func (w *Window) syncSize() {
	var r rect

	_, _, _ = w.class.getClientRect.Call(w.hwnd, uintptr(unsafe.Pointer(&r)))
	w.width, w.height = max(1, int(r.right)), max(1, int(r.bottom))
	w.Request()
}

func (w *Window) syncDPI() {
	w.dpi, _, _ = w.class.getDPI.Call(w.hwnd)
	if w.dpi == 0 {
		w.dpi = 96
	}

	w.ctx.SetScale(float32(w.dpi) / 96)
}

type uiThread struct {
	class          *windowClass
	failLoop       func(error)
	id             uint32
	taskbarCreated uintptr
	refs           int
	windows        map[uintptr]*Window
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

func (c *windowClass) perMonitor() func() {
	old, _, _ := c.threadDPI.Call(^uintptr(3)) // Per-monitor v2

	return func() {
		if old != 0 {
			_, _, _ = c.threadDPI.Call(old)
		}
	}
}

func (c *windowClass) activeLoop(id uint32) *uiThread {
	enum := c.user.NewProc("EnumThreadWindows")

	_, _, _ = enum.Call(uintptr(id), windows.NewCallback(findLoop), uintptr(unsafe.Pointer(c)))

	thread := c.runtime.thread

	c.runtime.thread = nil

	return thread
}

func findLoop(hwnd uintptr, c *windowClass) uintptr {
	var w *Window

	ok, _, _ := c.getSubclass.Call(hwnd, windows.NewCallback(windowProc), 1, uintptr(unsafe.Pointer(&w)))
	if ok != 0 && w != nil && w.IsOpen() {
		c.runtime.thread = w.thread

		return 0
	}

	return 1
}

func (t *uiThread) current() bool {
	return t.id == windows.GetCurrentThreadId()
}

func (t *uiThread) release() {
	t.refs--
	if t.refs == 0 {
		t.class.runtime.thread = nil

		_, _, _ = t.class.user.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(t.class.name)), t.class.instance)
	}

	runtime.UnlockOSThread()
}

func (c *windowClass) registerClass() error {
	var instance windows.Handle

	if err := windows.GetModuleHandleEx(2, nil, &instance); err != nil {
		return err
	}

	c.name, _ = windows.UTF16PtrFromString(fmt.Sprintf("Rasm.win32.%p", c))
	c.instance = uintptr(instance)
	c.proc = c.defaultProc.Addr()

	atom, _, err := c.user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&c.classDescriptor)))

	if atom == 0 {
		return fmt.Errorf("win32: register class: %w", err)
	}

	return nil
}

func newWindowClass(rt *Runtime) (*windowClass, error) {
	user := windows.NewLazySystemDLL("user32.dll")
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	common := windows.NewLazySystemDLL("comctl32.dll")
	gdi := windows.NewLazySystemDLL("gdi32.dll")
	ole := windows.NewLazySystemDLL("ole32.dll")

	c := &windowClass{
		runtime:         rt,
		subclass:        common.NewProc("SetWindowSubclass"),
		getSubclass:     common.NewProc("GetWindowSubclass"),
		removeSubclass:  common.NewProc("RemoveWindowSubclass"),
		defaultSubclass: common.NewProc("DefSubclassProc"),
		user:            user,
		kernel:          kernel,
		shell:           windows.NewLazySystemDLL("shell32.dll"),
		copyMemory:      kernel.NewProc("RtlMoveMemory"),
		globalLock:      kernel.NewProc("GlobalLock"),
		globalUnlock:    kernel.NewProc("GlobalUnlock"),
		openClipboard:   user.NewProc("OpenClipboard"),
		closeClipboard:  user.NewProc("CloseClipboard"),
		getKeyState:     user.NewProc("GetKeyState"),
		setCapture:      user.NewProc("SetCapture"),
		releaseCapture:  user.NewProc("ReleaseCapture"),
		trackMouse:      user.NewProc("TrackMouseEvent"),
		loadCursor:      user.NewProc("LoadCursorW"),
		setCursor:       user.NewProc("SetCursor"),
		screenToClient:  user.NewProc("ScreenToClient"),
		peek:            user.NewProc("PeekMessageW"),
		translate:       user.NewProc("TranslateMessage"),
		dispatch:        user.NewProc("DispatchMessageW"),
		wait:            user.NewProc("MsgWaitForMultipleObjectsEx"),
		post:            user.NewProc("PostMessageW"),
		defaultProc:     user.NewProc("DefWindowProcW"),
		invalidate:      user.NewProc("InvalidateRect"),
		beginPaint:      user.NewProc("BeginPaint"),
		endPaint:        user.NewProc("EndPaint"),
		getDC:           user.NewProc("GetDC"),
		releaseDC:       user.NewProc("ReleaseDC"),
		stretch:         gdi.NewProc("StretchDIBits"),
		createCOM:       ole.NewProc("CoCreateInstance"),
		getClientRect:   user.NewProc("GetClientRect"),
		setWindowPos:    user.NewProc("SetWindowPos"),
		adjustRect:      user.NewProc("AdjustWindowRectExForDpi"),
		getDPI:          user.NewProc("GetDpiForWindow"),
		threadDPI:       user.NewProc("SetThreadDpiAwarenessContext"),
	}
	if err := c.load(user, kernel, common, c.shell, gdi, ole); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *windowClass) load(libraries ...*windows.LazyDLL) error {
	for _, dll := range libraries {
		if err := dll.Load(); err != nil {
			return err
		}

		runtime.AddCleanup(c, releaseLibrary, windows.Handle(dll.Handle()))
	}

	if !supportsDPI(c.user) {
		return errors.New("win32: per-monitor DPI APIs unavailable")
	}

	return nil
}

func releaseLibrary(handle windows.Handle) {
	_ = windows.FreeLibrary(handle)
}
