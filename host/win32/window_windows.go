// SPDX-License-Identifier: GPL-3.0-or-later

// Package win32 hosts Rasm windows on their creating Windows thread.
package win32

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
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

// ClipGet reads Unicode text and normalizes Windows line endings.
func (w *Window) ClipGet() (string, bool) {
	if !w.active() {
		return "", false
	}

	ok, _, _ := w.class.openClipboard.Call(w.hwnd)
	if ok == 0 {
		return "", false
	}

	defer func() { _, _, _ = w.class.closeClipboard.Call() }()

	h, _, _ := w.class.user.NewProc("GetClipboardData").Call(unicodeText)
	size, _, _ := w.class.kernel.NewProc("GlobalSize").Call(h)

	if size < 2 || size > 64<<20 {
		return "", false
	}

	ptr, _, _ := w.class.globalLock.Call(h)
	if ptr == 0 {
		return "", false
	}

	defer func() { _, _, _ = w.class.globalUnlock.Call(h) }()

	buf := make([]uint16, size/2)

	_, _, _ = w.class.copyMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, size&^1)

	return strings.ReplaceAll(windows.UTF16ToString(buf), "\r\n", "\n"), true
}

// ClipImage reads the registered PNG clipboard format, excluding bitmap-only offers.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	if !w.active() {
		return rasm.ClipboardImage{}, false
	}

	name, _ := windows.UTF16PtrFromString("PNG")
	format, _, _ := w.class.user.NewProc("RegisterClipboardFormatW").Call(uintptr(unsafe.Pointer(name)))

	if format == 0 {
		return rasm.ClipboardImage{}, false
	}

	ok, _, _ := w.class.openClipboard.Call(w.hwnd)
	if ok == 0 {
		return rasm.ClipboardImage{}, false
	}

	defer func() { _, _, _ = w.class.closeClipboard.Call() }()

	h, _, _ := w.class.user.NewProc("GetClipboardData").Call(format)
	size, _, _ := w.class.kernel.NewProc("GlobalSize").Call(h)

	if size == 0 || size > uintptr(w.ClipboardBudget()) {
		return rasm.ClipboardImage{}, false
	}

	ptr, _, _ := w.class.globalLock.Call(h)
	if ptr == 0 {
		return rasm.ClipboardImage{}, false
	}

	defer func() { _, _, _ = w.class.globalUnlock.Call(h) }()

	data := make([]byte, size)

	_, _, _ = w.class.copyMemory.Call(uintptr(unsafe.Pointer(&data[0])), ptr, size)

	return rasm.ClipboardImage{MIME: "image/png", Data: data}, true
}

// ClipSet publishes a NUL-terminated Unicode string to the system clipboard.
func (w *Window) ClipSet(s string) {
	if !w.active() {
		return
	}

	s = strings.ReplaceAll(s, "\r\n", "\n")

	buf, err := windows.UTF16FromString(strings.ReplaceAll(s, "\n", "\r\n"))
	if err != nil {
		return
	}

	ok, _, _ := w.class.openClipboard.Call(w.hwnd)
	if ok == 0 {
		return
	}

	defer func() { _, _, _ = w.class.closeClipboard.Call() }()

	size := uintptr(len(buf)) * 2
	h, _, _ := w.class.kernel.NewProc("GlobalAlloc").Call(2, size)

	if h == 0 {
		return
	}

	ptr, _, _ := w.class.globalLock.Call(h)
	if ptr != 0 {
		_, _, _ = w.class.copyMemory.Call(ptr, uintptr(unsafe.Pointer(&buf[0])), size)
		_, _, _ = w.class.globalUnlock.Call(h)

		if emptied, _, _ := w.class.user.NewProc("EmptyClipboard").Call(); emptied != 0 {
			if result, _, _ := w.class.user.NewProc("SetClipboardData").Call(unicodeText, h); result != 0 {
				return
			}
		}
	}

	_, _, _ = w.class.kernel.NewProc("GlobalFree").Call(h)
}

// SetCursor selects the system cursor for this client area.
func (w *Window) SetCursor(cursor int) {
	if !w.active() {
		return
	}

	id := uintptr(32512)

	switch cursor {
	case rasm.CursorText:
		id = 32513
	case rasm.CursorCrosshair:
		id = 32515
	case rasm.CursorEW:
		id = 32644
	case rasm.CursorNS:
		id = 32645
	case rasm.CursorMove:
		id = 32646
	case rasm.CursorNotAllowed:
		id = 32648
	case rasm.CursorHand:
		id = 32649
	}

	w.cursor, _, _ = w.class.loadCursor.Call(0, id)
	w.applyCursor()
}

// Warp moves the pointer to client pixel coordinates.
func (w *Window) Warp(x, y int) {
	if !w.active() {
		return
	}

	if x < math.MinInt32 || x > math.MaxInt32 || y < math.MinInt32 || y > math.MaxInt32 {
		return
	}

	p := point{int32(x), int32(y)}
	ok, _, _ := w.class.user.NewProc("ClientToScreen").Call(w.hwnd, uintptr(unsafe.Pointer(&p)))

	if ok != 0 {
		_, _, _ = w.class.user.NewProc("SetCursorPos").Call(intArg(p.x), intArg(p.y))
	}
}

// CanSchedule reports whether the event loop accepts new timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After queues a one-shot callback for the UI thread.
func (w *Window) After(delay time.Duration, fn func()) rasm.Timer {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.IsOpen() || fn == nil {
		return nil
	}

	t := &timer{due: time.Now().Add(delay), fn: fn}

	w.timers = append(w.timers, t)
	w.wake()

	return t
}

// Request coalesces redraw requests from any goroutine.
func (w *Window) Request() {
	if w.IsOpen() && !w.pending.Swap(true) {
		w.wake()
	}
}

// RequestFrame schedules a callback with optional software pacing.
func (w *Window) RequestFrame(vsync bool) {
	w.syncFrame.Store(vsync)
	w.frame.Store(true)
	w.Request()
}

// Run dispatches events until close or Quit.
func (w *Window) Run() error {
	return w.RunFor(0)
}

// RunFor dispatches events for at most d, or indefinitely for nonpositive d.
func (w *Window) RunFor(d time.Duration) error {
	if !w.thread.current() || w.running || w.freed {
		return nil
	}

	w.running = true
	w.quit.Store(false)

	var failure error

	prev := w.thread.failLoop

	w.thread.failLoop = func(err error) {
		if failure == nil {
			failure = err

			w.Quit()
		}
	}

	defer func() {
		w.thread.failLoop = prev
		w.running = false
	}()

	var end time.Time

	if d > 0 {
		end = time.Now().Add(d)
	}

	for w.IsOpen() && !w.quit.Load() && (end.IsZero() || time.Now().Before(end)) {
		next := w.process(end)
		if !w.IsOpen() || w.quit.Load() {
			break
		}

		timeout := uintptr(0xffffffff)

		if !next.IsZero() {
			ms := max(0, time.Until(next).Milliseconds())

			timeout = uintptr(min(ms+1, 0xfffffffe))

			if !time.Now().Before(next) {
				continue
			}
		}

		_, _, _ = w.class.wait.Call(0, 0, timeout, 0x4ff, 4)
	}

	return failure
}

// Running reports whether this window is driving the thread's queue.
func (w *Window) Running() bool {
	return w.running
}

// Quit wakes the loop and leaves the window open.
func (w *Window) Quit() {
	w.quit.Store(true)
	w.wake()
}

// Pump processes ready events without blocking and counts open windows on this thread.
func (w *Window) Pump() int {
	if !w.thread.current() || w.freed {
		return 0
	}

	if w.running {
		return len(w.thread.windows)
	}

	w.process(time.Now())

	return len(w.thread.windows)
}

// Raster returns the window's drawing target.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer returns the renderer attached to the window's context.
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// RendererName identifies the active presenter, including software fallback.
func (w *Window) RendererName() string {
	if w.backend != nil {
		return selection.D3D11
	}

	return selection.Software
}

// Frames counts successful presentations.
func (w *Window) Frames() int {
	return w.frames
}

// SetVSync enables or disables frame pacing and swap-chain synchronization.
func (w *Window) SetVSync(on bool) bool {
	w.paced.Store(on)
	w.wake()

	return true
}

// VSync reports whether frame pacing is enabled.
func (w *Window) VSync() bool {
	return w.paced.Load()
}

// Present displays the retained GPU frame or copies a software raster via GDI.
func (w *Window) Present(_ []rasm.Rect, r *gpu.Raster) error {
	if !w.active() || r == nil || w.minimized {
		return nil
	}

	if w.backend != nil && r == w.raster {
		return w.presentGPU()
	}

	dc, _, _ := w.class.getDC.Call(w.hwnd)
	if dc == 0 {
		return errors.New("win32: cannot acquire window device context")
	}

	defer func() { _, _, _ = w.class.releaseDC.Call(w.hwnd, dc) }()

	return w.blit(dc, r)
}

// RenderNow redraws the entire client area synchronously.
func (w *Window) RenderNow() error {
	return w.render(true)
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

func (w *Window) applyCursor() {
	if w.cursor == 0 {
		w.cursor, _, _ = w.class.loadCursor.Call(0, 32512)
	}

	_, _, _ = w.class.setCursor.Call(w.cursor)
}

func (w *Window) input(id, wp, lp uintptr) bool {
	switch id {
	case 0x233: // WM_DROPFILES
		w.dropFiles(wp)
	case 0x100, 0x101, 0x104, 0x105:
		return w.key(id, wp, lp)
	case 0x102:
		w.character(rune(wp&0xffff), lp)
	case 0x200, 0x201, 0x202, 0x204, 0x205, 0x207, 0x208, 0x20a, 0x20e:
		w.mouse(id, wp, lp)

	case 0x2a3: // WM_MOUSELEAVE
		w.tracking = false
		if !w.captured {
			w.ctx.Motion(-100000, -100000, w.modifiers())
		}

	case 0x215: // WM_CAPTURECHANGED
		if w.captured {
			w.captured = false
			w.ctx.Cancel(w.modifiers())
		}
	default:
		return false
	}

	return true
}

func (w *Window) dropFiles(handle uintptr) {
	defer func() { _, _, _ = w.class.shell.NewProc("DragFinish").Call(handle) }()

	var p point

	inside, _, _ := w.class.shell.NewProc("DragQueryPoint").Call(handle, uintptr(unsafe.Pointer(&p)))

	if inside == 0 {
		return
	}

	query := w.class.shell.NewProc("DragQueryFileW")
	count, _, _ := query.Call(handle, 0xffffffff, 0, 0)

	var paths []string

	for i := range count {
		n, _, _ := query.Call(handle, i, 0, 0)
		if n == 0 || n > 32767 {
			continue
		}

		buf := make([]uint16, n+1)
		read, _, _ := query.Call(handle, i, uintptr(unsafe.Pointer(&buf[0])), n+1)

		if read == n {
			paths = append(paths, windows.UTF16ToString(buf))
		}
	}

	w.ctx.DropFiles(int(p.x), int(p.y), paths)
}

func (w *Window) mouse(id, wp, lp uintptr) {
	p := point{signedWord(lp), signedWord(lp >> 16)}
	mods := w.modifiers()

	if id == 0x20a || id == 0x20e {
		_, _, _ = w.class.screenToClient.Call(w.hwnd, uintptr(unsafe.Pointer(&p)))

		delta := float32(signedWord(wp>>16)) / 120
		dx, dy := float32(0), delta

		if id == 0x20e {
			dx, dy = delta, 0
		}

		w.ctx.Scroll(int(p.x), int(p.y), dx, dy, mods)

		return
	}

	x, y := int(p.x), int(p.y)
	if id == 0x200 {
		w.motion(x, y, wp, mods)

		return
	}

	if id == 0x201 || id == 0x204 || id == 0x207 {
		_, _, _ = w.class.setCapture.Call(w.hwnd)
		w.captured = true
	} else if wp&0x13 == 0 && w.captured {
		w.captured = false
		_, _, _ = w.class.releaseCapture.Call()
	}

	switch id {
	case 0x201:
		w.ctx.Press(x, y, mods|rasm.Button1)
	case 0x202:
		w.ctx.Release(x, y, mods)
	case 0x204:
		w.ctx.ContextMenu(x, y, mods)
	case 0x205:
		w.ctx.Button(x, y, 3, true, mods)
	case 0x207, 0x208:
		w.ctx.Button(x, y, 2, id == 0x208, mods)
	}
}

func (w *Window) motion(x, y int, flags uintptr, mods int) {
	if !w.tracking {
		t := mouseTrack{flags: 2, hwnd: w.hwnd}

		t.size = uint32(unsafe.Sizeof(t))

		ok, _, _ := w.class.trackMouse.Call(uintptr(unsafe.Pointer(&t)))

		w.tracking = ok != 0
	}

	if flags&1 != 0 {
		mods |= rasm.Button1
	}

	if flags&2 != 0 {
		mods |= rasm.Button3
	}

	if flags&16 != 0 {
		mods |= rasm.Button2
	}

	w.ctx.Motion(x, y, mods)
}

func (w *Window) key(id, vk, lp uintptr) bool {
	mods := w.modifiers()
	name := keyName(vk, lp)

	if id == 0x101 || id == 0x105 {
		scan := lp >> 16 & 0x1ff
		if typed, ok := w.keys[scan]; ok {
			name = typed

			delete(w.keys, scan)
		}

		w.ctx.KeyRelease(name, mods)

		return id == 0x101
	}

	if id == 0x104 && vk == 0x73 {
		return false
	}

	alphanumeric := vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z'
	keypad := vk >= 0x60 && vk <= 0x6f
	punctuation := vk >= 0xba && vk <= 0xe2

	if vk == 0x20 || alphanumeric || keypad || punctuation {
		if mods&(rasm.Ctrl|rasm.Alt) == 0 || w.pressed(0xa5) {
			return true
		}
	}

	if name != "" {
		delete(w.keys, lp>>16&0x1ff)

		return w.ctx.Key("", name, mods) != 0
	}

	return false
}

func (w *Window) character(ch rune, lp uintptr) {
	if ch >= 0xd800 && ch <= 0xdbff {
		w.surrogate = ch

		return
	}

	if w.surrogate != 0 && utf16.IsSurrogate(ch) {
		ch = utf16.DecodeRune(w.surrogate, ch)
	}

	w.surrogate = 0

	mods := w.modifiers()

	if w.pressed(0xa5) {
		mods &^= rasm.Ctrl | rasm.Alt
	}

	if ch < 32 || ch == 127 || mods&rasm.Ctrl != 0 {
		return
	}

	name := strings.ToLower(string(ch))
	if ch == ' ' {
		name = "space"
	}

	w.keys[lp>>16&0x1ff] = name
	w.ctx.Key(string(ch), name, mods)
}

func (w *Window) pressed(vk uintptr) bool {
	state, _, _ := w.class.getKeyState.Call(vk)

	return state&0x8000 != 0
}

func (w *Window) modifiers() int {
	var mods int

	if w.pressed(0x10) {
		mods |= rasm.Shift
	}

	if w.pressed(0x11) {
		mods |= rasm.Ctrl
	}

	if w.pressed(0x12) {
		mods |= rasm.Alt
	}

	return mods
}

func (w *Window) wake() {
	if w.IsOpen() {
		_, _, _ = w.class.post.Call(w.hwnd, 0, 0, 0)
	}
}

func (w *Window) process(end time.Time) time.Time {
	var msg message

	for range 128 {
		ok, _, _ := w.class.peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
		if ok == 0 {
			break
		}

		if msg.id == 0x12 {
			w.Quit()

			break
		}

		translated, _, _ := w.class.translate.Call(uintptr(unsafe.Pointer(&msg)))

		_, _, _ = w.class.dispatch.Call(uintptr(unsafe.Pointer(&msg)))

		if translated != 0 && msg.id == 0x100 && w.thread.windows[msg.hwnd] != nil && !w.dispatchCharacters(msg.hwnd) {
			w.Quit()

			break
		}
	}

	for _, win := range w.thread.windows {
		end = win.tick(end)
	}

	return end
}

// TranslateMessage posts WM_CHAR behind any key-up already queued.
func (w *Window) dispatchCharacters(hwnd uintptr) bool {
	var ch message

	for {
		ok, _, _ := w.class.peek.Call(uintptr(unsafe.Pointer(&ch)), hwnd, 0x102, 0x102, 1)
		if ok == 0 {
			return true
		}

		if ch.id == 0x12 {
			return false
		}

		_, _, _ = w.class.dispatch.Call(uintptr(unsafe.Pointer(&ch)))
	}
}

func (w *Window) tick(end time.Time) time.Time {
	now := time.Now()

	var due []*timer

	w.mu.Lock()

	keep := w.timers[:0]

	for _, t := range w.timers {
		if t.stopped.Load() {
			continue
		}

		if !t.due.After(now) {
			due = append(due, t)

			continue
		}

		keep = append(keep, t)
		if end.IsZero() || t.due.Before(end) {
			end = t.due
		}
	}

	clear(w.timers[len(keep):])

	w.timers = keep
	w.mu.Unlock()

	for _, t := range due {
		if w.IsOpen() && !t.stopped.Swap(true) {
			t.fn()
		}
	}

	if !w.IsOpen() || w.minimized || !w.pending.Load() {
		return end
	}

	if w.paced.Load() && w.syncFrame.Load() && now.Before(w.next) {
		if end.IsZero() || w.next.Before(end) {
			return w.next
		}

		return end
	}

	accelerated := w.backend != nil
	w.frameResult(accelerated, w.render(w.frames == 0))

	return end
}

func (w *Window) attach() error {
	var pin runtime.Pinner

	pin.Pin(w)

	proc := windows.NewCallback(windowProc)
	ok, _, err := w.class.subclass.Call(w.hwnd, proc, 1, uintptr(unsafe.Pointer(w)))

	if ok == 0 {
		pin.Unpin()

		return err
	}

	// The native subclass holds a pointer, not a Go GC root.
	w.detached = make(chan struct{})
	go func() {
		<-w.detached
		pin.Unpin()
	}()

	return nil
}

func (w *Window) message(id, wp, lp uintptr) (uintptr, bool) {
	if id != 0 && id == w.thread.taskbarCreated {
		w.taskbarReady = true
		if w.progressState != 0 {
			w.applyProgress()
		}

		return 0, true
	}

	switch id {
	case 0x02: // WM_DESTROY
		w.destroyed()

	case 0x05: // WM_SIZE
		w.minimized = wp == 1
		if !w.minimized {
			w.syncSize()

			_, _, _ = w.class.invalidate.Call(w.hwnd, 0, 0)
		}
	case 7, 8:
		if id == 8 {
			w.ctx.KeyHeld = ""
			clear(w.keys)

			w.surrogate = 0
			w.ctx.Cancel(0)
		}

		if w.cb.OnFocus != nil {
			w.cb.OnFocus(w.cb.Data, w, id == 7)
		}

	case 0x0f: // WM_PAINT
		accelerated := w.backend != nil
		w.frameResult(accelerated, w.paint())

	case 0x10: // WM_CLOSE
		if w.cb.OnClose == nil || w.cb.OnClose(w.cb.Data, w) {
			w.Close()
		}

	case 0x20: // WM_SETCURSOR
		if lp&0xffff != 1 {
			return 0, false
		}

		w.applyCursor()

		return 1, true
	case 0x2e0: // WM_DPICHANGED
		w.dpiChanged(lp)
	default:
		return 0, w.input(id, wp, lp)
	}

	return 0, true
}

func (w *Window) dpiChanged(lp uintptr) {
	var r rect

	_, _, _ = w.class.copyMemory.Call(uintptr(unsafe.Pointer(&r)), lp, unsafe.Sizeof(r))

	w.syncDPI()

	_, _, _ = w.class.setWindowPos.Call(
		w.hwnd,
		0,
		intArg(r.left),
		intArg(r.top),
		intArg(r.right-r.left),
		intArg(r.bottom-r.top),
		0x14,
	)
}

func (w *Window) destroyed() {
	w.open.Store(false)
	w.detachGPU()
	delete(w.thread.windows, w.hwnd)

	if w.ctx.OnHostClosed != nil {
		w.ctx.OnHostClosed()
	}

	w.mu.Lock()

	w.timers = nil
	w.mu.Unlock()
}

func (w *Window) frameResult(accelerated bool, err error) {
	if err == nil {
		return
	}

	if w.thread.failLoop != nil && (!accelerated || w.backend != nil) {
		w.thread.failLoop(err)

		return
	}

	w.ctx.ReportRenderError(err)
}

func (w *Window) paint() error {
	var ps paintStruct

	dc, _, _ := w.class.beginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))

	defer func() { _, _, _ = w.class.endPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps))) }()

	if dc == 0 {
		return errors.New("win32: cannot begin paint")
	}

	if w.raster == nil || w.drawing || w.minimized {
		return nil
	}

	if w.frames == 0 || w.raster.Width() != w.width || w.raster.Height() != w.height {
		return w.RenderNow()
	}

	if w.backend == nil {
		return w.blit(dc, w.raster)
	}

	return w.presentGPU()
}

func (w *Window) presentGPU() error {
	if err := w.backend.Present(w.paced.Load() && w.syncFrame.Load()); err != nil {
		w.fallback()

		return err
	}

	w.frames++

	return nil
}

func (w *Window) fallback() {
	w.detachGPU()

	w.ctx.FullDirty = true
	w.Request()
}

func (w *Window) detachGPU() {
	if w.backend == nil {
		return
	}

	w.raster.DetachSink()
	w.backend.Close()

	w.backend = nil
}

func (w *Window) blit(dc uintptr, r *gpu.Raster) error {
	pixels := r.Pixels()
	if len(pixels) == 0 {
		return nil
	}

	width, height := r.Width(), r.Height()
	if width <= 0 || width > math.MaxInt32 || height <= 0 || height > math.MaxInt32 {
		return errors.New("win32: invalid bitmap dimensions")
	}

	header := bitmapHeader{size: 40, width: int32(width), height: -int32(height), planes: 1, bits: 32}
	lines, _, _ := w.class.stretch.Call(
		dc,
		0,
		0,
		uintptr(w.width),
		uintptr(w.height),
		0,
		0,
		uintptr(r.Width()),
		uintptr(r.Height()),
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(unsafe.Pointer(&header)),
		0,
		0xcc0020,
	)

	if lines&0x80000000 != 0 {
		return errors.New("win32: cannot copy frame to window")
	}

	if lines > 0 {
		w.frames++
	}

	return nil
}

func (w *Window) render(full bool) error {
	if !w.active() || w.drawing {
		return nil
	}

	w.drawing = true

	defer func() { w.drawing = false }()

	w.pending.Store(false)

	w.next = time.Now().Add(time.Second / 60)
	if w.frame.Swap(false) && w.cb.OnFrame != nil {
		w.cb.OnFrame(w.cb.Data, w)
	}

	if !w.IsOpen() {
		return nil
	}

	full = full || w.raster.Width() != w.width || w.raster.Height() != w.height

	n, err := w.ctx.Render(w.raster, w.width, w.height, full)
	if err != nil {
		if w.backend != nil {
			w.fallback()
		}
	} else if n != 0 || full {
		err = w.Present(nil, w.raster)
	}

	if w.ctx.Animating() && !w.frame.Load() {
		w.syncFrame.Store(true)
		w.Request()
	}

	return err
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
