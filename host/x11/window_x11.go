//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"
)

type windowAtoms struct {
	delete, clipboard, utf8, targets, rasmSel xproto.Atom
	png                                       xproto.Atom
	incr                                      xproto.Atom
	wmProtocols, netWmName                    xproto.Atom
	netWmState, stateAbove                    xproto.Atom
	stateMaxHorz, stateMaxVert                xproto.Atom
	motifHints, netWmOpacity, netWmMoveResize xproto.Atom
	wmChangeState                             xproto.Atom
}

// Window manages an X11 top-level window and its frame loop.
type Window struct {
	hostutil.ClipboardPolicy

	runtime *Runtime
	job     desktop.Job
	conn    *xgb.Conn
	setup   *xproto.SetupInfo
	screen  *xproto.ScreenInfo
	atoms   windowAtoms
	ctx     *rasm.Context

	mu         sync.Mutex
	xid        xproto.Window
	gc         xproto.Gcontext
	depth      byte
	cmap       xproto.Colormap
	title      string
	w, h       int
	scale      float32
	raster     *gpu.Raster
	cb         rasm.WindowCallbacks
	prevHost   rasm.Host
	gpuWanted  bool
	gpuAPI     string
	gpuDefault string
	gpuForced  bool
	gpuActive  string
	gpuDirty   bool
	frames     int
	closed     bool

	glBack *gl.Backend
	vkBack *vulkan.Backend
	glDpy  *xDisplay
	glXid  xproto.Window

	frameless bool // "override": kept for a new X window
	above     bool // "topmost": kept for a new X window
	moving    bool // "move" asked the manager, until Button1 is released

	renderPending   bool
	full            bool
	wantFrame       bool
	frameVsync      bool
	unpaced         bool
	frameDue        time.Time
	refresh         time.Duration
	outputs         []output
	nextOutputCheck time.Time
	nextTimer       int
	nextHostTimer   int64
	timers          map[int64]*windowTimer
	clipText        string
	ownsClip        bool

	clipReq   *clipRequest
	transfers map[selectionProperty]*clipTransfer

	cursorFont     xproto.Font
	cursors        map[int]xproto.Cursor
	keysymsPer     byte
	minKeycode     xproto.Keycode
	keymap         []xproto.Keysym
	presentBuf     []byte
	readerStop     chan struct{}
	readerStopOnce sync.Once

	events           chan xgb.Event
	wake             chan struct{}
	running          bool
	quitting         bool
	detectableRepeat bool
	queued           xgb.Event
	lastPressTime    time.Duration
	lastPressKey     xproto.Keycode
}

// Supported reports whether an X11 display can be opened.
func Supported() bool {
	if os.Getenv("DISPLAY") == "" {
		return false
	}

	conn, err := xgb.NewConn()
	if err != nil {
		return false
	}

	conn.Close()

	return true
}

// Runtime coordinates X11 windows and loop callbacks. Its zero value is ready to use.
type Runtime struct {
	mu        sync.Mutex
	windows   []*Window
	work      chan struct{}
	keepAlive bool
	stop      func() bool
	wakeCB    func()
	wake      chan struct{}
}

// displayScale uses RASM_UI_SCALE or falls back to Xft.dpi divided by 96.
func displayScale(conn *xgb.Conn, screen *xproto.ScreenInfo) float32 {
	if env := os.Getenv("RASM_UI_SCALE"); env != "" {
		if v, err := strconv.ParseFloat(env, 32); err == nil && v > 0 {
			return float32(v)
		}
	}

	dpi := 96.0

	if conn != nil && screen != nil {
		if rms, ok := resourceManagerString(conn, screen.Root); ok {
			if v, ok := parseXftDPI(rms); ok {
				dpi = v
			}
		}
	}

	scale := float32(dpi / 96.0)
	if scale < 1 {
		scale = 1
	}

	return scale
}

// resourceManagerString reads the RESOURCE_MANAGER property.
func resourceManagerString(conn *xgb.Conn, root xproto.Window) (string, bool) {
	reply, err := xproto.GetProperty(conn, false, root, xproto.AtomResourceManager,
		xproto.AtomString, 0, 1<<20).Reply()
	if err != nil || reply == nil || len(reply.Value) == 0 {
		return "", false
	}

	return string(reply.Value), true
}

// parseXftDPI extracts Xft.dpi from the resource database.
func parseXftDPI(rms string) (float64, bool) {
	for line := range strings.SplitSeq(rms, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '!' || line[0] == '#' {
			continue
		}

		i := strings.IndexByte(line, ':')
		if i < 0 {
			continue
		}

		key := strings.TrimSpace(line[:i])

		key = strings.TrimPrefix(key, "*.")
		key = strings.TrimPrefix(key, "*")

		if key != "Xft.dpi" {
			continue
		}

		val := strings.TrimSpace(line[i+1:])

		val = strings.Trim(val, "\"")

		if v, err := strconv.ParseFloat(val, 64); err == nil && v > 0 {
			return v, true
		}
	}

	return 0, false
}

func windowDimension(n int) uint16 {
	return uint16(min(max(n, 1), math.MaxUint16))
}

func internAtom(conn *xgb.Conn, name string) (xproto.Atom, error) {
	n := len(name)
	if n > math.MaxUint16 {
		return 0, errors.New("x11: atom name too long")
	}

	reply, err := xproto.InternAtom(conn, false, uint16(n), name).Reply()
	if err != nil {
		return 0, err
	}

	if reply == nil {
		return 0, errors.New("x11: empty InternAtom reply")
	}

	return reply.Atom, nil
}

func internAtoms(conn *xgb.Conn) (windowAtoms, error) {
	var a windowAtoms

	var err error

	for _, item := range []struct {
		name string
		dst  *xproto.Atom
	}{
		{"WM_DELETE_WINDOW", &a.delete},
		{"CLIPBOARD", &a.clipboard},
		{"UTF8_STRING", &a.utf8},
		{"image/png", &a.png},
		{"TARGETS", &a.targets},
		{"RASM_SELECTION", &a.rasmSel},
		{"INCR", &a.incr},
		{"WM_PROTOCOLS", &a.wmProtocols},
		{"_NET_WM_NAME", &a.netWmName},
		{"_NET_WM_STATE", &a.netWmState},
		{"_NET_WM_STATE_ABOVE", &a.stateAbove},
		{"_NET_WM_STATE_MAXIMIZED_HORZ", &a.stateMaxHorz},
		{"_NET_WM_STATE_MAXIMIZED_VERT", &a.stateMaxVert},
		{"_MOTIF_WM_HINTS", &a.motifHints},
		{"_NET_WM_WINDOW_OPACITY", &a.netWmOpacity},
		{"_NET_WM_MOVERESIZE", &a.netWmMoveResize},
		{"WM_CHANGE_STATE", &a.wmChangeState},
	} {
		*item.dst, err = internAtom(conn, item.name)
		if err != nil {
			return a, err
		}
	}

	return a, nil
}

// NewWindow creates an X11 top-level window and installs it as the context host.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return NewWindowWithRenderer(title, ctx, width, height, "")
}

// NewWindowWithRenderer creates a standalone window with the requested renderer.
func NewWindowWithRenderer(title string, ctx *rasm.Context, width, height int, name string) (*Window, error) {
	return new(Runtime).NewWindowWithRenderer(title, ctx, width, height, name)
}

// NewWindowWithRenderer creates a window that shares this runtime's pump and loop controls.
func (r *Runtime) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	conn, err := connectDisplay()
	if err != nil {
		return nil, fmt.Errorf("x11: connect: %w", err)
	}

	setup := xproto.Setup(conn)
	if setup == nil {
		conn.Close()

		return nil, errors.New("x11: setup failed")
	}

	screen := setup.DefaultScreen(conn)
	if screen == nil {
		conn.Close()

		return nil, errors.New("x11: no default screen")
	}

	atoms, err := internAtoms(conn)
	if err != nil {
		conn.Close()

		return nil, fmt.Errorf("x11: atoms: %w", err)
	}

	mode, err := requestedRenderer(name)
	if err != nil {
		conn.Close()

		return nil, err
	}

	win := initWindow(conn, setup, screen, atoms, ctx, title, width, height)

	win.runtime = r
	win.wake = r.workChan()
	win.gpuAPI = mode
	win.gpuDefault = name
	win.gpuForced = name != ""
	win.gpuWanted = win.gpuAPI != selection.Software

	if !win.createXID(false) {
		conn.Close()

		return nil, errors.New("x11: cannot create the window")
	}

	win.start()

	return win, nil
}

func initWindow(
	conn *xgb.Conn,
	setup *xproto.SetupInfo,
	screen *xproto.ScreenInfo,
	atoms windowAtoms,
	ctx *rasm.Context,
	title string,
	width, height int,
) *Window {
	scale := displayScale(conn, screen)
	ctx.SetScale(scale)

	w := int(windowDimension(int(float32(width) * scale)))
	h := int(windowDimension(int(float32(height) * scale)))

	return &Window{
		conn: conn, setup: setup, screen: screen, atoms: atoms,
		ctx:           ctx,
		scale:         scale,
		w:             w,
		h:             h,
		title:         title,
		raster:        gpu.NewRaster(w, h),
		nextTimer:     1,
		nextHostTimer: -1,
		timers:        make(map[int64]*windowTimer),
		cursors:       make(map[int]xproto.Cursor),
		events:        make(chan xgb.Event, 256),
		readerStop:    make(chan struct{}),
	}
}

// findARGBVisual looks for a 32-bit TrueColor visual.
func findARGBVisual(screen *xproto.ScreenInfo) (xproto.VisualInfo, bool) {
	for i := range screen.AllowedDepths {
		d := &screen.AllowedDepths[i]
		if d.Depth != 32 {
			continue
		}

		for _, v := range d.Visuals {
			if v.Class == xproto.VisualClassTrueColor {
				return v, true
			}
		}
	}

	return xproto.VisualInfo{}, false
}

func xkbUseExtensionRequest(major byte) []byte {
	buf := make([]byte, 8)

	buf[0] = major
	buf[1] = 0 // X_kbUseExtension
	binary.LittleEndian.PutUint16(buf[2:], 2)
	binary.LittleEndian.PutUint16(buf[4:], 1) // wantedMajor
	binary.LittleEndian.PutUint16(buf[6:], 0) // wantedMinor

	return buf
}

func xkbDetectableAutoRepeatRequest(major byte) []byte {
	buf := make([]byte, 28)

	buf[0] = major
	buf[1] = 21 // X_kbPerClientFlags
	binary.LittleEndian.PutUint16(buf[2:], 7)
	binary.LittleEndian.PutUint16(buf[4:], 0x0100) // XkbUseCoreKbd
	binary.LittleEndian.PutUint32(buf[8:], 1)      // DetectableAutoRepeatMask
	binary.LittleEndian.PutUint32(buf[12:], 1)

	return buf
}

// enableDetectableAutoRepeat sets XKB's per-client detectable auto-repeat.
func enableDetectableAutoRepeat(conn *xgb.Conn) bool {
	reply, err := xproto.QueryExtension(conn, uint16(len("XKEYBOARD")), "XKEYBOARD").Reply()
	if err != nil || reply == nil || !reply.Present {
		return false
	}

	use := conn.NewCookie(true, true)
	conn.NewRequest(xkbUseExtensionRequest(reply.MajorOpcode), use)

	data, err := use.Reply()
	if err != nil || len(data) < 2 || data[1] == 0 {
		return false
	}

	cookie := conn.NewCookie(true, true)
	conn.NewRequest(xkbDetectableAutoRepeatRequest(reply.MajorOpcode), cookie)

	data, err = cookie.Reply()
	if err != nil || len(data) < 12 {
		return false
	}

	return binary.LittleEndian.Uint32(data[8:])&1 != 0
}

// Request is Rasm's render request.
func (w *Window) Request() {
	w.scheduleRender()
}

// SetCursor changes the pointer shape.
func (w *Window) SetCursor(cursor int) {
	w.applyCursor(cursor)
}

// Warp moves the pointer.
func (w *Window) Warp(x, y int) {
	w.warpPointer(x, y)
}

// ClipGet is the X11 clipboard (with the built-in fallback).
func (w *Window) ClipGet() (string, bool) {
	return w.readClipboard()
}

// ClipSet sets the X11 clipboard.
func (w *Window) ClipSet(text string) {
	w.writeClipboard(text)
}

// Data is the window itself.
func (w *Window) Data() any {
	return w
}

// CanSchedule reports that the loop runs timers.
func (w *Window) CanSchedule() bool {
	return true
}

// SetCallbacks replaces the callbacks for window events.
func (w *Window) SetCallbacks(cb rasm.WindowCallbacks) {
	w.mu.Lock()

	w.cb = cb

	resume := w.wantFrame && cb.OnFrame != nil
	w.mu.Unlock()

	if resume {
		w.Request()
	}
}

// Show maps the window and schedules a redraw.
func (w *Window) Show() {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	xproto.MapWindow(w.conn, xid)
	w.sync()
	w.scheduleRender()
}

// Close destroys the X window but leaves the Window object usable.
func (w *Window) Close() {
	w.mu.Lock()

	if w.closed {
		w.mu.Unlock()

		return
	}

	w.closed = true
	for key, tr := range w.transfers {
		tr.expiry.Stop()
		w.endTransfer(key)
	}

	if w.clipReq != nil {
		close(w.clipReq.done)

		w.clipReq = nil
	}

	xid := w.xid

	w.xid = 0
	w.mu.Unlock()
	w.job.Close()
	// a GPU surface points at the window: drop it first
	w.gpuTeardown()

	if xid != 0 {
		w.mu.Lock()

		gc, cmap := w.gc, w.cmap

		w.gc, w.cmap = 0, 0
		w.mu.Unlock()

		if gc != 0 {
			xproto.FreeGC(w.conn, gc)
		}

		xproto.DestroyWindow(w.conn, xid)

		if cmap != 0 {
			xproto.FreeColormap(w.conn, cmap)
		}

		w.sync()
	}

	// Closing a window ends its loop unless keep-alive is enabled.
	w.wakeLoop()

	if w.ctx != nil && w.ctx.OnHostClosed != nil {
		w.ctx.OnHostClosed()
	}
}

// Free closes the window and its X11 connection and restores the previous host.
func (w *Window) Free() {
	if w == nil {
		return
	}

	w.Close()

	if w.ctx != nil {
		w.ctx.SetHost(w.prevHost)
	}

	w.runtime.mu.Lock()

	if i := slices.Index(w.runtime.windows, w); i >= 0 {
		w.runtime.windows = slices.Delete(slices.Clone(w.runtime.windows), i, i+1)
	}

	w.runtime.mu.Unlock()
	w.readerStopOnce.Do(func() { close(w.readerStop) })

	if w.conn != nil {
		w.mu.Lock()

		cursors, font := w.cursors, w.cursorFont

		w.cursors, w.cursorFont = nil, 0
		w.mu.Unlock()

		for _, c := range cursors {
			if c != 0 {
				xproto.FreeCursor(w.conn, c)
			}
		}

		if font != 0 {
			xproto.CloseFont(w.conn, font)
		}

		w.conn.Close()
	}
}

// IsOpen reports whether the window still has a live X11 ID.
func (w *Window) IsOpen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return !w.closed && w.xid != 0
}

// SetTitle stores the title and updates the X window if open.
func (w *Window) SetTitle(title string) {
	w.mu.Lock()

	xid := w.xid

	w.title = title
	w.mu.Unlock()

	if xid != 0 {
		w.setTitleAt(xid, title)
	}
}

// SetSize resizes the window in logical pixels.
func (w *Window) SetSize(width, height int) {
	w.mu.Lock()

	xid := w.xid
	if xid == 0 {
		w.mu.Unlock()

		return
	}

	nw := windowDimension(int(float32(width) * w.scale))
	nh := windowDimension(int(float32(height) * w.scale))

	w.w, w.h = int(nw), int(nh)

	w.renderPending = true
	w.mu.Unlock()
	xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(nw), uint32(nh)})
	w.wakeLoop()
}

// GetSize returns the dimensions in physical pixels, or two zeros if closed.
func (w *Window) GetSize() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.xid == 0 {
		return 0, 0
	}

	return w.w, w.h
}

// Raster returns the window's raster for drawing frames.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer returns the window context's frame state.
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// SetGPU selects the configured renderer or software for the next frame.
func (w *Window) SetGPU(on bool) error {
	var err error

	w.mu.Lock()

	if on {
		if !w.gpuForced {
			w.gpuAPI, err = requestedRenderer(w.gpuDefault)
			w.gpuForced = w.gpuDefault != ""
		}

		w.gpuWanted = err == nil && w.gpuAPI != selection.Software
	} else {
		w.gpuAPI, w.gpuForced = selection.Software, false
		w.gpuWanted = false
	}

	w.gpuDirty = true
	w.mu.Unlock()
	w.requestFull()

	return err
}

// SetRenderer forces one renderer for this window; an unavailable explicit
// renderer returns an error instead of silently using another.
func (w *Window) SetRenderer(name string) error {
	mode, err := selection.NormalizeRenderer(name)
	if err != nil {
		return err
	}

	if _, _, err := selection.PlanRenderers(mode, selection.X11, RendererCandidates()); err != nil {
		return err
	}

	w.mu.Lock()

	w.gpuAPI = mode
	w.gpuForced = mode != selection.Auto
	w.gpuWanted = mode != selection.Software
	w.gpuDirty = true
	w.mu.Unlock()
	w.requestFull()

	return nil
}

// RendererName is the attached renderer, or software.
func (w *Window) RendererName() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.vkBack != nil {
		return selection.Vulkan
	}

	if w.glBack != nil {
		return selection.GL
	}

	return selection.Software
}

// GPU reports whether a GPU presenter is attached. Software remains the
// default and the pixel reference.
func (w *Window) GPU() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.glBack != nil || w.vkBack != nil
}

// Frames returns the number of frames rendered by this window.
func (w *Window) Frames() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.frames
}

// Handle returns the X11 window ID or zero if closed.
func (w *Window) Handle() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()

	return uint32(w.xid)
}

// SetProgress updates the open window's desktop job on the UI loop.
func (w *Window) SetProgress(state int, value float32) bool {
	return w.IsOpen() && w.job.Set(state, value)
}

// RenderNow draws an open window immediately, even outside the event loop.
func (w *Window) RenderNow() error {
	w.mu.Lock()

	xid := w.xid
	if xid != 0 {
		w.renderPending = false
		w.full = false
	}

	w.mu.Unlock()

	if xid == 0 {
		return nil
	}

	err := w.render(true, false)
	w.sync()

	return err
}

// SetVSync changes host pacing and requests the matching swap mode on the UI thread.
func (w *Window) SetVSync(on bool) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.vkBack != nil && !w.vkBack.SetVSync(on) {
		return false
	}

	if w.glBack != nil && !w.glBack.SetVSync(on) && !on {
		return false
	}

	w.unpaced = !on
	w.frameDue = time.Time{}
	w.wakeLoop()

	return true
}

// VSync reports whether the host paces animation frames.
func (w *Window) VSync() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return !w.unpaced
}

// RequestFrame schedules a frame optionally paced by the active output.
func (w *Window) RequestFrame(vsync bool) {
	w.mu.Lock()

	w.renderPending = true
	w.wantFrame = true
	w.frameVsync = vsync

	if !vsync {
		w.frameDue = time.Time{}
	}

	w.mu.Unlock()
	w.wakeLoop()
}

// Run services this runtime's windows until Quit or closure without keep-alive.
func (w *Window) Run() error {
	w.mu.Lock()

	if w.running {
		w.mu.Unlock()

		return nil
	}

	w.running = true
	w.quitting = false
	w.mu.Unlock()

	defer func() {
		w.mu.Lock()

		w.running = false
		w.mu.Unlock()
	}()

	for {
		if !w.IsOpen() && !w.runtime.KeepAlive() {
			return nil
		}

		if w.isQuitting() {
			return nil
		}

		wait, err := w.dispatchWindows()
		if err != nil {
			return err
		}

		if w.isQuitting() || !w.waitEvent(wait) {
			return nil
		}

		if stop := w.runtime.StopCheck(); stop != nil && stop() {
			return nil
		}
	}
}

// RunFor runs the loop for at most d (d <= 0: until the window closes).
func (w *Window) RunFor(d time.Duration) error {
	if d <= 0 {
		return w.Run()
	}

	timer := time.AfterFunc(d, w.Quit)

	defer timer.Stop()

	return w.Run()
}

// PollPending services just this X11 connection from another window's UI loop without waiting.
func (w *Window) PollPending() {
	if w.isRunning() {
		return
	}

	w.ctx.ReportRenderError(w.dispatchPending())
}

// Pump services idle windows in this runtime and returns its open window count.
func (w *Window) Pump() int {
	if w == nil {
		return 0
	}

	if !w.isRunning() {
		w.pumpOne()
	}

	for _, win := range w.runtime.snapshot() {
		if win != w && !win.isRunning() {
			win.pumpOne()
		}
	}

	n := 0

	for _, win := range w.runtime.snapshot() {
		if win.IsOpen() {
			n++
		}
	}

	return n
}

// Running reports whether the window's loop is active.
func (w *Window) Running() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.running
}

// Quit asks this window's event loop to stop.
func (w *Window) Quit() {
	w.mu.Lock()

	w.quitting = true
	w.mu.Unlock()
	w.wakeLoop()
}

// Quit asks all window loops in this runtime to stop.
func (r *Runtime) Quit() {
	for _, win := range r.snapshot() {
		win.Quit()
	}

	r.Wake()
}

// KeepAlive reports whether the loop continues without an open window.
func (r *Runtime) KeepAlive() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.keepAlive
}

// SetKeepAlive controls whether the loop continues without an open window.
func (r *Runtime) SetKeepAlive(on bool) {
	r.mu.Lock()

	r.keepAlive = on
	r.mu.Unlock()
}

// StopCheck returns the current loop stop predicate, or nil if unset.
func (r *Runtime) StopCheck() func() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.stop
}

// SetStopCheck sets the loop stop predicate or clears it with nil.
func (r *Runtime) SetStopCheck(stop func() bool) {
	r.mu.Lock()

	r.stop = stop
	r.mu.Unlock()
}

// WakeInit registers the loop callback for coalesced wake requests and always returns true.
func (r *Runtime) WakeInit(cb func()) bool {
	r.mu.Lock()

	r.wakeCB = cb
	r.mu.Unlock()

	return true
}

// Wake signals the event loop from any goroutine.
func (r *Runtime) Wake() {
	select {
	case r.wakeChan() <- struct{}{}:
	default:
	}
}

func (r *Runtime) snapshot() []*Window {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.windows
}

func (r *Runtime) workChan() chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.work == nil {
		r.work = make(chan struct{}, 1)
	}

	return r.work
}

func (r *Runtime) wakeChan() chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.wake == nil {
		r.wake = make(chan struct{}, 1)
	}

	return r.wake
}

// Touch forwards an external touch contact in window pixels because xgb drops XInput 2 event bodies.
func (w *Window) Touch(id, phase int, x, y float32, timestamp time.Duration, mods int) int {
	if w == nil || w.ctx == nil {
		return 0
	}

	return w.ctx.Touch(id, phase, x, y, timestamp, mods)
}

// ClipImage requests PNG data via the X11 selection, including incremental transfers.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	data, ok := w.readTarget(w.atoms.png)
	if !ok || len(data) == 0 {
		return rasm.ClipboardImage{}, false
	}

	return rasm.ClipboardImage{MIME: "image/png", Data: []byte(data)}, true
}

// Size is the window size in device pixels.
func (w *Window) Size() (int, int) {
	return w.GetSize()
}

// Resize changes the window size.
func (w *Window) Resize(width, height int) {
	w.SetSize(width, height)
}

// Present presents the window's current damage.
func (w *Window) Present(_ []rasm.Rect, r *gpu.Raster) error {
	if r != nil && r != w.raster {
		return nil
	}

	err := w.presentFrame(false)
	if err != nil {
		w.gpuFailed()
	}

	return err
}

// After schedules f on the loop; Stop cancels it.
func (w *Window) After(delay time.Duration, f func()) rasm.Timer {
	if f == nil {
		return nil
	}

	w.mu.Lock()

	key := w.nextHostTimer
	w.nextHostTimer--

	w.timers[key] = &windowTimer{key: key, due: time.Now().Add(max(0, delay)), fn: f}
	w.mu.Unlock()
	w.wakeLoop()

	return timerHandle{w: w, key: key}
}

// Timer schedules a one-shot event after delay and returns its positive ID.
func (w *Window) Timer(delay time.Duration) int {
	w.mu.Lock()

	id := w.nextTimer
	w.nextTimer++

	w.timers[int64(id)] = &windowTimer{
		id:   id,
		due:  time.Now().Add(max(0, delay)),
		user: true,
	}
	w.mu.Unlock()
	w.wakeLoop()

	return id
}

// CancelTimer cancels a pending timer by ID and ignores unknown IDs.
func (w *Window) CancelTimer(id int) {
	if id <= 0 {
		return
	}

	w.mu.Lock()
	delete(w.timers, int64(id))
	w.mu.Unlock()
}

// WM applies window manager requests, using _NET_WM_WINDOW_OPACITY for alpha and a new ARGB window for transparency.
func (w *Window) WM(key string, a, b float64) {
	if w == nil {
		return
	}

	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	switch key {
	case "pos":
		xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{positionWord(int32(a)), positionWord(int32(b))})
	case "override":
		frameless := a != 0 // no frame (not override_redirect: that gets no keys)

		w.mu.Lock()

		w.frameless = frameless
		w.mu.Unlock()
		w.motifFrame(!frameless)
	case "move":
		if !w.beginMove(xid) {
			return
		}
	case "topmost":
		above := a != 0

		w.mu.Lock()

		w.above = above
		w.mu.Unlock()
		w.netWmState(above, "_NET_WM_STATE_ABOVE", "")
	case "alpha":
		w.setOpacity(xid, a)
	case "transparent":
		if !w.setTransparent(xid, a != 0) {
			return
		}

	case "minsize", "maxsize", "resizable":
		w.setSizeHints(xid, key, a, b)
	case "lift", "lower":
		w.stackWindow(xid, key == "lift")
	case "focus":
		xproto.SetInputFocus(w.conn, revertToParent, xid, xproto.TimeCurrentTime)
	case "state":
		w.setState(xid, a)
	}

	w.sync()
}

// WMGet queries position, state, screen size, pointer coordinates or scale.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	if w == nil {
		return displayInfo(key)
	}

	switch key {
	case "screen":
		return float64(w.screen.WidthInPixels), float64(w.screen.HeightInPixels), true
	case "scale":
		w.mu.Lock()

		scale := w.scale
		w.mu.Unlock()

		return float64(scale), float64(scale), true
	}

	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return 0, 0, false
	}

	switch key {
	case "pointer", "pos":
		reply, err := xproto.QueryPointer(w.conn, xid).Reply()
		if err != nil || reply == nil {
			return 0, 0, false
		}

		if key == "pointer" {
			return float64(reply.RootX), float64(reply.RootY), true
		}

		return float64(reply.RootX - reply.WinX), float64(reply.RootY - reply.WinY), true
	case "state":
		return w.windowState(xid), 0, true
	}

	return 0, 0, false
}

func (win *Window) start() {
	win.watchOutputs()
	win.loadKeymap()

	win.detectableRepeat = enableDetectableAutoRepeat(win.conn)
	if os.Getenv("RASM_X11_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "rasm x11: detectable autorepeat=%v\n", win.detectableRepeat)
	}

	win.installHost()
	win.sync()

	r := win.runtime
	r.mu.Lock()

	r.windows = append(slices.Clip(r.windows), win)
	r.mu.Unlock()

	go win.readEvents()
}

// Changing between the root visual and 32-bit ARGB requires a new X window.
func (w *Window) createXID(transparent bool) bool {
	xid, err := xproto.NewWindowId(w.conn)
	if err != nil {
		return false
	}

	eventMask := uint32(xproto.EventMaskExposure | xproto.EventMaskStructureNotify |
		xproto.EventMaskPointerMotion | xproto.EventMaskButtonPress |
		xproto.EventMaskButtonRelease | xproto.EventMaskKeyPress |
		xproto.EventMaskKeyRelease | xproto.EventMaskLeaveWindow |
		xproto.EventMaskFocusChange | xproto.EventMaskPropertyChange)
	// depth/class/visual 0 and CopyFromParent: the root's visual and depth.
	mask := uint32(xproto.CwBackPixel | xproto.CwEventMask)
	values := []uint32{w.screen.BlackPixel, eventMask}
	depth := byte(0)
	visual := xproto.Visualid(0)
	cmap := xproto.Colormap(0)

	w.depth = 24

	if transparent {
		if vi, ok := findARGBVisual(w.screen); ok {
			if id, err := xproto.NewColormapId(w.conn); err == nil {
				xproto.CreateColormap(w.conn, xproto.ColormapAllocNone, id, w.screen.Root, vi.VisualId)

				cmap, depth, visual = id, 32, vi.VisualId
				mask = xproto.CwBackPixel | xproto.CwBorderPixel | xproto.CwEventMask | xproto.CwColormap
				values = []uint32{0, 0, eventMask, uint32(id)}
				w.depth = 32
			}
		}
	}

	xproto.CreateWindow(w.conn, depth, xid, w.screen.Root, 0, 0, windowDimension(w.w), windowDimension(w.h), 0,
		xproto.WindowClassInputOutput, visual, mask, values)

	w.xid = xid
	w.gc = 0
	w.cmap = cmap
	w.setWMProtocolsAt(xid)

	title := w.title
	w.setTitleAt(xid, title)

	return w.createGC(xid, cmap)
}

func (w *Window) createGC(xid xproto.Window, cmap xproto.Colormap) bool {
	gc, err := xproto.NewGcontextId(w.conn)
	if err != nil {
		xproto.DestroyWindow(w.conn, xid)

		w.xid = 0
		if cmap != 0 {
			xproto.FreeColormap(w.conn, cmap)

			w.cmap = 0
		}

		return false
	}

	w.gc = gc
	xproto.CreateGC(w.conn, gc, xproto.Drawable(xid), 0, nil)
	w.raster.SetAlpha(w.depth == 32)

	if w.frameless {
		w.motifFrame(false)
	}

	if w.above {
		w.netWmState(true, "_NET_WM_STATE_ABOVE", "")
	}

	return true
}

// destroyXID releases the X window without closing its logical window.
func (w *Window) destroyXID() {
	if w.gc != 0 {
		xproto.FreeGC(w.conn, w.gc)

		w.gc = 0
	}

	if w.xid != 0 {
		xproto.DestroyWindow(w.conn, w.xid)

		w.xid = 0
	}

	if w.cmap != 0 {
		xproto.FreeColormap(w.conn, w.cmap)

		w.cmap = 0
	}
}

func (w *Window) setWMProtocolsAt(xid xproto.Window) {
	if xid == 0 {
		return
	}

	data := make([]byte, 4)
	binary.LittleEndian.PutUint32(data, uint32(w.atoms.delete))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.wmProtocols,
		xproto.AtomAtom, 32, 1, data)
}

func (w *Window) loadKeymap() {
	count := byte(w.setup.MaxKeycode - w.setup.MinKeycode + 1)
	reply, err := xproto.GetKeyboardMapping(w.conn, w.setup.MinKeycode, count).Reply()

	if err != nil || reply == nil {
		return
	}

	w.minKeycode = w.setup.MinKeycode
	w.keysymsPer = reply.KeysymsPerKeycode
	w.keymap = reply.Keysyms
}

func (w *Window) installHost() {
	w.prevHost = w.ctx.Host
	w.ctx.SetHost(w)
}

func (w *Window) setTitleAt(xid xproto.Window, title string) {
	n := len(title)
	if n > w.requestBytes() || n > math.MaxUint16*4 {
		return
	}

	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.netWmName,
		w.atoms.utf8, 8, uint32(n), []byte(title))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, xproto.AtomWmName,
		xproto.AtomString, 8, uint32(n), []byte(title))
}

func (w *Window) waitEvent(wait time.Duration) bool {
	var (
		timeout <-chan time.Time
		timer   *time.Timer
	)

	if wait >= 0 {
		timer = time.NewTimer(wait)
		timeout = timer.C
	}

	select {
	case <-w.wake:
	case <-w.runtime.wakeChan():
		w.runtime.callWake()
	case ev, ok := <-w.events:
		if !ok {
			if timer != nil {
				timer.Stop()
			}

			return false
		}

		w.queued = ev
	case <-timeout:
	}

	if timer != nil {
		timer.Stop()
	}

	return true
}

// isRunning reports whether the window's own loop owns its state.
func (w *Window) isRunning() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.running
}

func (w *Window) dispatchWindows() (time.Duration, error) {
	if err := w.dispatchPending(); err != nil {
		return 0, err
	}

	windows := w.runtime.snapshot()
	for _, other := range windows {
		if other == w || other.isRunning() || !other.IsOpen() {
			continue
		}

		if err := other.dispatchPending(); err != nil {
			return 0, err
		}
	}

	wait := w.waitDuration()
	for _, other := range windows {
		if other == w || other.isRunning() {
			continue
		}

		if d := other.waitDuration(); d >= 0 && (wait < 0 || d < wait) {
			wait = d
		}
	}

	return wait, nil
}

func (w *Window) dispatchPending() error {
	w.drainEvents()
	w.runDueTimers()

	return w.renderIfPending()
}

// pumpOne processes pending work for one window.
func (w *Window) pumpOne() {
	w.runtime.drainWake()

	// Handle incoming events while waiting for a pending frame.
	if d := w.frameWait(); d > 0 {
		timer := time.NewTimer(d)
		select {
		case <-w.wake:
		case <-w.runtime.wakeChan():
			w.runtime.callWake()
		case ev, ok := <-w.events:
			if !ok {
				timer.Stop()

				return
			}

			w.queued = ev
		case <-timer.C:
		}

		timer.Stop()
	}

	w.ctx.ReportRenderError(w.dispatchPending())
}

// frameWait returns the delay until the next frame, or -1 if none is pending.
func (w *Window) frameWait() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.xid == 0 || !w.renderPending {
		return -1
	}

	if w.frameDue.IsZero() {
		return 0
	}

	d := max(time.Until(w.frameDue), 0)

	return d
}

func (r *Runtime) callWake() {
	r.mu.Lock()

	cb := r.wakeCB
	r.mu.Unlock()

	if cb != nil {
		cb()
	}
}

func (r *Runtime) drainWake() {
	select {
	case <-r.wakeChan():
		r.callWake()
	default:
	}
}

func (w *Window) isQuitting() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.quitting
}

func (w *Window) wakeLoop() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Window) scheduleRender() {
	w.mu.Lock()

	w.renderPending = true
	w.mu.Unlock()
	w.wakeLoop()
}

func (w *Window) requestFull() {
	w.mu.Lock()

	w.renderPending = true
	w.full = true
	w.mu.Unlock()
	w.wakeLoop()
}

func (w *Window) sync() {
	if w.conn != nil {
		_, _ = xproto.GetInputFocus(w.conn).Reply()
	}
}

func (w *Window) readEvents() {
	defer close(w.events)

	for {
		ev, err := w.conn.WaitForEvent()
		if ev == nil {
			if err == nil {
				return
			}

			if os.Getenv("RASM_X11_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "rasm x11: %v\n", err)
			}

			continue
		}

		// Take clipboard answers here so a clipboard read on the loop's thread can wait.
		switch e := ev.(type) {
		case xproto.SelectionNotifyEvent:
			w.clipNotify(&e)

			continue
		case xproto.SelectionRequestEvent:
			w.serveSelection(&e)

			continue
		case xproto.PropertyNotifyEvent:
			w.clipProperty(e)

			continue
		}

		select {
		case w.events <- ev:
			w.wakeLoop()
		case <-w.readerStop:
			return
		}
	}
}

func (w *Window) takeEvent() (xgb.Event, bool) {
	if w.queued != nil {
		ev := w.queued

		w.queued = nil

		return ev, true
	}

	select {
	case ev, ok := <-w.events:
		return ev, ok
	default:
		return nil, false
	}
}

func (w *Window) drainEvents() {
	for {
		if !w.IsOpen() {
			return
		}

		ev, ok := w.takeEvent()
		if !ok {
			return
		}

		w.dispatch(ev)
	}
}

func (w *Window) renderIfPending() error {
	w.mu.Lock()

	pending, full := w.renderPending, w.full
	if pending && !w.frameDue.IsZero() && time.Now().Before(w.frameDue) {
		w.mu.Unlock()

		return nil
	}

	w.renderPending = false
	w.full = false
	w.mu.Unlock()

	if pending {
		return w.render(full, true)
	}

	return nil
}

func (w *Window) render(full, loop bool) error {
	start := time.Now()

	w.mu.Lock()

	xid := w.xid
	wantFrame := w.wantFrame
	hasFrameCB := w.cb.OnFrame != nil

	if wantFrame && hasFrameCB { // Only a frame callback consumes the request.
		w.wantFrame = false
	}

	vsync := w.frameVsync
	cb := w.cb
	w.mu.Unlock()

	if xid == 0 {
		return nil
	}

	if !w.nextOutputCheck.IsZero() && !start.Before(w.nextOutputCheck) {
		w.loadOutputs()
	}

	if err := w.syncGPU(); err != nil {
		return err
	}

	if wantFrame && hasFrameCB && cb.OnFrame != nil {
		cb.OnFrame(cb.Data, w)
	}

	w.mu.Lock()

	xid = w.xid

	ww, hh := w.w, w.h
	accelerated := w.glBack != nil || w.vkBack != nil
	w.mu.Unlock()

	if xid == 0 {
		return nil
	}

	presented, err := w.drawFrame(max(1, ww), max(1, hh), full, accelerated)
	w.finishFrame(start, presented, wantFrame, vsync)

	if err != nil && loop && accelerated {
		w.ctx.ReportRenderError(err)

		return nil
	}

	return err
}

func (w *Window) drawFrame(ww, hh int, full, accelerated bool) (bool, error) {
	if w.raster.Width() != ww || w.raster.Height() != hh {
		full = true
	}

	regions, err := w.ctx.Render(w.raster, ww, hh, full)
	if err != nil {
		if accelerated {
			w.gpuFailed()
		}

		return false, err
	}

	if regions == 0 && !full {
		return false, nil
	}

	err = w.Present(nil, w.raster)

	return err == nil, err
}

func (w *Window) finishFrame(start time.Time, presented, wantFrame, vsync bool) {
	// Keep requested and animated frames running even when nothing was presented.
	w.mu.Lock()

	if presented {
		w.frames++
	}

	if w.wantFrame && w.cb.OnFrame != nil {
		w.renderPending = true
		wantFrame, vsync = true, w.frameVsync
	}

	animating := w.ctx.Animating()
	if animating {
		w.renderPending = true
	}

	if wantFrame || animating {
		if w.unpaced || (wantFrame && !vsync) {
			w.frameDue = time.Time{}
		} else {
			w.frameDue = start.Add(w.refreshInterval())
		}
	}

	w.mu.Unlock()
}

func (w *Window) presentFrame(all bool) error {
	w.mu.Lock()

	xid, gc := w.xid, w.gc
	depth := w.depth
	back := w.glBack
	vk := w.vkBack
	w.mu.Unlock()

	if xid == 0 {
		return nil
	}

	if vk != nil {
		return vk.Present()
	}

	if back != nil {
		return back.Present()
	}

	pixels := w.raster.Pixels()
	rw, rh := w.raster.Width(), w.raster.Height()
	rects := [][4]int{{0, 0, rw, rh}}

	if !all {
		d := w.raster.Damage()
		if len(d) == 0 {
			return nil
		}

		rects = d
	}

	for _, rc := range rects {
		w.putImage(pixels, rw, rh, xid, gc, depth, rc)
	}

	return nil
}

// PutImage and ChangeProperty both use six words before the payload.
func (w *Window) requestBytes() int {
	return (int(w.setup.MaximumRequestLength) - 6) * 4
}

func (w *Window) putImage(pixels []uint32, rw, rh int, xid xproto.Window, gc xproto.Gcontext, depth byte, rc [4]int) {
	rx, ry := max(0, rc[0]), max(0, rc[1])
	rx1, ry1 := min(rw, rc[0]+rc[2]), min(rh, rc[1]+rc[3])

	if rx1 <= rx || ry1 <= ry {
		return
	}

	limit := w.requestBytes() / 4
	if limit < 1 {
		return
	}

	for x := rx; x < rx1; x += limit {
		width := min(limit, rx1-x)

		rows := limit / width
		for y := ry; y < ry1; y += rows {
			height := min(rows, ry1-y)
			if x < 0 || x > math.MaxInt16 || y < 0 || y > math.MaxInt16 {
				return
			}

			buf := w.imageBytes(pixels[y*rw+x:], rw, width, height, depth)
			xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(xid), gc,
				windowDimension(width), windowDimension(height), int16(x), int16(y), 0, depth, buf)
		}
	}
}

func (w *Window) imageBytes(pixels []uint32, rw, ww, n int, depth byte) []byte {
	alpha := depth == 32

	buf := w.presentScratch(n * ww * 4)
	for r := range n {
		src := pixels[r*rw:]

		dst := buf[r*ww*4:]
		for x := range ww {
			v := src[x]

			if !alpha {
				v &= 0x00ffffff
			}

			binary.LittleEndian.PutUint32(dst[4*x:], v)
		}
	}

	return buf
}

func (w *Window) presentScratch(n int) []byte {
	w.mu.Lock()
	defer w.mu.Unlock()

	if cap(w.presentBuf) < n {
		w.presentBuf = make([]byte, n)
	}

	return w.presentBuf[:n]
}

func modsOf(state uint16) int {
	m := 0
	if state&xproto.KeyButMaskShift != 0 {
		m |= rasm.Shift
	}

	if state&xproto.KeyButMaskControl != 0 {
		m |= rasm.Ctrl
	}

	if state&xproto.KeyButMaskMod1 != 0 {
		m |= rasm.Alt
	}

	if state&xproto.KeyButMaskButton1 != 0 {
		m |= rasm.Button1
	}

	return m
}

const xkbGroupShift = 13 // group bits 13-14 in the core state

func (w *Window) keysymFor(keycode xproto.Keycode, state uint16) xproto.Keysym {
	per := int(w.keysymsPer)
	if per == 0 {
		return 0
	}

	base := (int(keycode) - int(w.minKeycode)) * per
	if base < 0 || base+per > len(w.keymap) {
		return 0
	}

	gbase, stride := keyGroup(state, per)
	mask := uint16(xproto.KeyButMaskShift)
	keypad := isKPKeysym(w.keymap[base+gbase])

	if keypad {
		mask = xproto.KeyButMaskMod2
	}

	level := 0
	if state&mask != 0 {
		level = 1
	}

	if !keypad && state&xproto.KeyButMaskMod5 != 0 && stride >= 4 {
		level += 2
	}

	idx := gbase + level
	if idx >= per {
		idx = level % per
	}

	ks := w.keymap[base+idx]
	if ks == 0 && level != 0 {
		// a one-level key type ignores Shift/NumLock (XLookupString)
		ks = w.keymap[base+gbase]
		if ks == 0 {
			ks = w.keymap[base]
		}
	}

	if state&xproto.KeyButMaskLock != 0 && level < 2 && isLetterKeysym(ks) {
		level = 1 - level
		idx = gbase + level

		if idx >= per {
			idx = level % per
		}

		ks = w.keymap[base+idx]
	}

	return ks
}

func keyGroup(state uint16, per int) (int, int) {
	group := int(state>>xkbGroupShift) & 3
	stride := per

	if per > 4 {
		if per%4 == 0 { // groups of four levels (AltGr)
			stride = 4
		} else if per%2 == 0 { // groups of two levels (the live :1 keymap is 5x2)
			stride = 2
		}
	} else if per == 4 && group > 0 { // 2 groups x 2 levels
		stride = 2
	}

	gbase := group * stride
	if gbase >= per || gbase < 0 { // a group the inferred stride cannot hold
		gbase = 0
	}

	return gbase, stride
}

// isKPKeysym is XKB's keypad key type range.
func isKPKeysym(ks xproto.Keysym) bool {
	return ks >= 0xff80 && ks <= 0xffbd
}

func isLetterKeysym(ks xproto.Keysym) bool {
	if (ks >= 'a' && ks <= 'z') || (ks >= 'A' && ks <= 'Z') {
		return true
	}

	return unicode.IsLetter(keysymUnicode(ks))
}

func (w *Window) handleKey(e xproto.KeyPressEvent, press bool) {
	ks := w.keysymFor(e.Detail, e.State)
	name := keysymName(ks)
	mods := modsOf(e.State)

	if !press {
		w.ctx.KeyRelease(name, mods)

		return
	}

	w.ctx.Key(keysymText(ks, mods), name, mods)
}

func (w *Window) dispatch(ev xgb.Event) {
	switch e := ev.(type) {
	case xproto.ExposeEvent:
		if e.Count == 0 {
			w.requestFull()
		}
	case xproto.ConfigureNotifyEvent:
		w.mu.Lock()

		if int(e.Width) != w.w || int(e.Height) != w.h {
			w.w = max(1, int(e.Width))
			w.h = max(1, int(e.Height))
			w.renderPending = true
		}

		w.mu.Unlock()
		w.updateRefresh()
	case xproto.MapNotifyEvent:
		w.updateRefresh()

	case xproto.FocusInEvent:
		if e.Mode != notifyGrab && e.Mode != notifyUngrab {
			w.focus(true)
		}
	case xproto.FocusOutEvent:
		if e.Mode != notifyGrab && e.Mode != notifyUngrab {
			w.focus(false)
		}
	case xproto.ClientMessageEvent:
		if len(e.Data.Data32) > 0 && xproto.Atom(e.Data.Data32[0]) == w.atoms.delete {
			w.mu.Lock()

			cb := w.cb
			w.mu.Unlock()

			if cb.OnClose == nil || cb.OnClose(cb.Data, w) {
				w.Close()
			}
		}
	case xproto.SelectionClearEvent:
		if e.Selection == w.atoms.clipboard {
			w.mu.Lock()

			w.ownsClip = false
			w.mu.Unlock()
		}
	case xproto.MappingNotifyEvent:
		w.loadKeymap() // MappingNotify is delivered to every client
	default:
		w.dispatchInput(ev)
	}
}

func (w *Window) dispatchInput(ev xgb.Event) {
	switch e := ev.(type) {
	case xproto.MotionNotifyEvent:
		w.ctx.Motion(int(e.EventX), int(e.EventY), modsOf(e.State))
	case xproto.LeaveNotifyEvent:
		if e.State&(xproto.KeyButMaskButton1|xproto.KeyButMaskButton2|xproto.KeyButMaskButton3) == 0 {
			w.ctx.Motion(-100000, -100000, 0)
		}
	case xproto.ButtonPressEvent:
		w.handleButtonPress(&e)
	case xproto.ButtonReleaseEvent:
		w.handleButtonRelease(&e)
	case xproto.KeyPressEvent:
		w.lastPressTime, w.lastPressKey = time.Duration(e.Time)*time.Millisecond, e.Detail
		w.handleKey(e, true)
	case xproto.KeyReleaseEvent:
		if !w.detectableRepeat {
			// A queued press with the same timestamp marks an autorepeat release.
			if next, ok := w.peekEvent(); ok {
				if kp, ok := next.(xproto.KeyPressEvent); ok && kp.Time == e.Time && kp.Detail == e.Detail {
					return // the press stays queued and repeats
				}
			}
		}

		w.handleKey(xproto.KeyPressEvent(e), false)
	}
}

// peekEvent returns the next queued event without consuming it.
func (w *Window) peekEvent() (xgb.Event, bool) {
	if w.queued != nil {
		return w.queued, true
	}

	select {
	case ev, ok := <-w.events:
		if !ok {
			return nil, false
		}

		w.queued = ev

		return ev, true
	default:
		return nil, false
	}
}

const (
	revertToParent = 2 // RevertToParent for XSetInputFocus
	notifyGrab     = 1 // FocusIn/Out mode NotifyGrab
	notifyUngrab   = 2 // FocusIn/Out mode NotifyUngrab
)

func (w *Window) handleButtonPress(e *xproto.ButtonPressEvent) {
	mods := modsOf(e.State)
	switch e.Detail {
	case 1:
		w.mu.Lock()

		xid := w.xid

		w.moving = false // a move's release went to the window manager
		w.mu.Unlock()

		if xid != 0 {
			xproto.SetInputFocus(w.conn, revertToParent, xid, xproto.TimeCurrentTime)
		}

		w.ctx.Press(int(e.EventX), int(e.EventY), mods|rasm.Button1)
	case 2:
		w.ctx.Button(int(e.EventX), int(e.EventY), 2, false, mods)
	case 3:
		w.ctx.ContextMenu(int(e.EventX), int(e.EventY), mods)
	case 4, 5:
		dy := float32(1)
		if e.Detail == 5 {
			dy = -1
		}

		w.ctx.Scroll(int(e.EventX), int(e.EventY), 0, dy, mods&^rasm.Button1)
	case 6, 7:
		dx := float32(-1)
		if e.Detail == 7 {
			dx = 1
		}

		w.ctx.Scroll(int(e.EventX), int(e.EventY), dx, 0, mods&^rasm.Button1)
	}
}

func (w *Window) handleButtonRelease(e *xproto.ButtonReleaseEvent) {
	mods := modsOf(e.State) &^ rasm.Button1
	switch e.Detail {
	case 1:
		w.mu.Lock()

		moving := w.moving

		w.moving = false
		w.mu.Unlock()

		if moving { // released before the manager took the pointer
			w.wmMessage("_NET_WM_MOVERESIZE", positionWord(int32(e.RootX)), positionWord(int32(e.RootY)),
				11, 1, 1) // _NET_WM_MOVERESIZE_CANCEL, X11 button 1
		}

		w.ctx.Release(int(e.EventX), int(e.EventY), mods)
	case 2, 3:
		w.ctx.Button(int(e.EventX), int(e.EventY), int(e.Detail), true, mods)
	}
}

func (w *Window) focus(active bool) {
	if !active {
		w.ctx.KeyHeld = ""
		w.ctx.CancelTouches() // the fingers' lifts may go to another window now

		if len(w.ctx.Popups) > 0 && rasm.IsFullWindowPopup(w.ctx.Popups[len(w.ctx.Popups)-1]) {
			w.ctx.ClosePopups() // Close pie menus on focus loss.
		}
	}

	w.mu.Lock()

	cb := w.cb
	w.mu.Unlock()

	if cb.OnFocus != nil {
		cb.OnFocus(cb.Data, w, active)
	}
}

func (w *Window) servable() bool {
	return w.ownsClip && len(w.clipText) <= clipBudget(w.ClipboardBudget())
}

func (w *Window) readClipboard() (string, bool) {
	return w.readTarget(w.atoms.utf8)
}

func (w *Window) readTarget(target xproto.Atom) (string, bool) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return "", false
	}

	reply, err := xproto.GetSelectionOwner(w.conn, w.atoms.clipboard).Reply()
	if err != nil || reply == nil || reply.Owner == 0 {
		return "", false
	}

	if reply.Owner == xid {
		if target != w.atoms.utf8 {
			return "", false
		}

		w.mu.Lock()

		text := w.clipText
		w.mu.Unlock()

		return text, true
	}

	// The reader completes the request when SelectionNotify arrives.
	req, fresh := w.clipRequest(target)
	if req == nil {
		return "", false
	}

	if fresh {
		// Timed-out transfers must never share a property with a new request.
		xproto.CreateWindow(w.conn, 0, req.requestor, w.screen.Root, 0, 0, 1, 1, 0,
			xproto.WindowClassInputOnly, 0, xproto.CwEventMask, []uint32{xproto.EventMaskPropertyChange})
		defer xproto.DestroyWindow(w.conn, req.requestor)

		xproto.ConvertSelection(w.conn, req.requestor, w.atoms.clipboard, target,
			w.atoms.rasmSel, xproto.TimeCurrentTime)
	}

	w.clipAwait(req)
	w.mu.Lock()
	defer w.mu.Unlock()

	return req.text, req.ok
}

func (w *Window) clipRequest(target xproto.Atom) (*clipRequest, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if req := w.clipReq; req != nil {
		if req.target != target {
			return nil, false
		}

		return req, false
	}

	id, err := xproto.NewWindowId(w.conn)
	if err != nil {
		return nil, false
	}

	w.clipReq = &clipRequest{
		target:    target,
		image:     target == w.atoms.png,
		requestor: id,
		done:      make(chan struct{}),
		deadline:  time.Now().Add(w.ClipboardTimeout()),
		budget:    clipBudget(w.ClipboardBudget()),
	}

	return w.clipReq, true
}

// clipAwait waits for the reader's answer; on timeout the request is dropped.
func (w *Window) clipAwait(req *clipRequest) {
	timer := time.NewTimer(time.Until(req.deadline))
	defer timer.Stop()

	select {
	case <-req.done:
	case <-timer.C:
		w.mu.Lock()

		if w.clipReq == req {
			w.clipReq = nil

			close(req.done)
		}

		w.mu.Unlock()
	}
}

func (w *Window) clipNotify(e *xproto.SelectionNotifyEvent) {
	if e.Selection != w.atoms.clipboard || (e.Target != w.atoms.utf8 && e.Target != w.atoms.png) {
		return
	}

	if e.Property == w.atoms.rasmSel || e.Property == xproto.AtomNone {
		w.receiveSelection(e.Requestor, e.Property, false)
	}
}

func (w *Window) clipProperty(e xproto.PropertyNotifyEvent) {
	if e.State == xproto.PropertyDelete {
		w.sendChunk(selectionProperty{e.Window, e.Atom})
	} else if e.Atom == w.atoms.rasmSel {
		w.receiveSelection(e.Window, e.Atom, true)
	}
}

func (w *Window) receiveSelection(xid xproto.Window, property xproto.Atom, chunk bool) {
	w.mu.Lock()

	req := w.clipReq
	if req == nil || xid == 0 || req.requestor != xid || req.incremental != chunk {
		w.mu.Unlock()

		return
	}

	remaining := req.budget - len(req.data)
	w.mu.Unlock()

	var reply *xproto.GetPropertyReply

	if property != xproto.AtomNone {
		words := uint32(min(max((int64(remaining)-1)/4+1, 1), math.MaxUint32))

		reply, _ = xproto.GetProperty(w.conn, true, xid, property, xproto.AtomAny, 0, words).Reply()
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.clipReq != req {
		return
	}

	if time.Now().Before(req.deadline) && req.accept(reply, w.atoms.incr) {
		return
	}

	w.clipReq = nil

	close(req.done)
}

func (w *Window) writeClipboard(text string) {
	w.mu.Lock()

	w.clipText = text

	xid := w.xid

	w.ownsClip = xid != 0
	w.mu.Unlock()

	if xid != 0 {
		xproto.SetSelectionOwner(w.conn, xid, w.atoms.clipboard, xproto.TimeCurrentTime)
	}
}

func (w *Window) serveSelection(rq *xproto.SelectionRequestEvent) {
	notify := xproto.SelectionNotifyEvent{
		Time: rq.Time, Requestor: rq.Requestor, Selection: rq.Selection,
		Target: rq.Target, Property: rq.Property,
	}
	if rq.Property == xproto.AtomNone || rq.Selection != w.atoms.clipboard || !w.sendSelection(rq) {
		notify.Property = xproto.AtomNone
	}

	xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
}

func (w *Window) sendSelection(rq *xproto.SelectionRequestEvent) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	key := selectionProperty{rq.Requestor, rq.Property}
	if w.closed || rq.Requestor == w.xid || w.transfers[key] != nil {
		return false
	}

	if rq.Target == w.atoms.targets {
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data[0:], uint32(w.atoms.targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(w.atoms.utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
			xproto.AtomAtom, 32, 3, data)

		return true
	}

	if rq.Target != w.atoms.utf8 && rq.Target != xproto.AtomString {
		return false
	}

	if !w.servable() || w.requestBytes() < 4 {
		return false
	}

	text := w.clipText

	n := len(text)
	if int64(n) > math.MaxUint32 {
		return false
	}

	if n <= w.requestBytes() {
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
			rq.Target, 8, uint32(n), []byte(text))

		return true
	}

	if w.transfers == nil {
		w.transfers = make(map[selectionProperty]*clipTransfer)
	}

	xproto.ChangeWindowAttributes(w.conn, key.window, xproto.CwEventMask, []uint32{xproto.EventMaskPropertyChange})

	tr := &clipTransfer{target: rq.Target, text: text}

	w.transfers[key] = tr
	w.armExpiry(key, tr)

	size := binary.LittleEndian.AppendUint32(nil, uint32(n))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom, w.atoms.incr, 32, 1, size)

	return true
}

func (w *Window) sendChunk(key selectionProperty) {
	w.mu.Lock()
	defer w.mu.Unlock()

	tr := w.transfers[key]
	if tr == nil {
		return
	}

	tr.expiry.Stop()

	n := min(len(tr.text), w.requestBytes())
	if n < 0 || int64(n) > math.MaxUint32 {
		w.endTransfer(key)

		return
	}

	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
		tr.target, 8, uint32(n), []byte(tr.text[:n]))

	if n == 0 {
		w.endTransfer(key)

		return
	}

	tr.text = tr.text[n:]
	w.armExpiry(key, tr)
}

func (w *Window) armExpiry(key selectionProperty, tr *clipTransfer) {
	var timer *time.Timer

	timer = time.AfterFunc(5*time.Second, func() {
		w.mu.Lock()
		defer w.mu.Unlock()

		if w.transfers[key] == tr && tr.expiry == timer {
			w.endTransfer(key)
		}
	})
	tr.expiry = timer
}

func (w *Window) endTransfer(key selectionProperty) {
	delete(w.transfers, key)

	for other := range w.transfers {
		if other.window == key.window {
			return
		}
	}

	xproto.ChangeWindowAttributes(w.conn, key.window, xproto.CwEventMask, []uint32{0})
}

func (w *Window) applyCursor(cursor int) {
	cursor = rasm.ClampI(cursor, 0, rasm.CursorProgress)

	w.mu.Lock()

	xid := w.xid
	cur := w.cursors[cursor]
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	if cur == 0 {
		var err error

		cur, err = w.createCursor(cursor)
		if err != nil {
			return
		}

		w.mu.Lock()

		if w.cursors == nil {
			w.mu.Unlock()
			xproto.FreeCursor(w.conn, cur)

			return
		}

		w.cursors[cursor] = cur
		w.mu.Unlock()
	}

	xproto.ChangeWindowAttributes(w.conn, xid, xproto.CwCursor, []uint32{uint32(cur)})
}

func (w *Window) createCursor(shape int) (xproto.Cursor, error) {
	if shape == rasm.CursorNone {
		return w.emptyCursor()
	}

	font, err := w.cursorFontID()
	if err != nil {
		return 0, err
	}

	cid, err := xproto.NewCursorId(w.conn)
	if err != nil {
		return 0, err
	}

	glyph := hostutil.CursorFor(shape).X11Glyph
	xproto.CreateGlyphCursor(w.conn, cid, font, font, glyph, glyph, 0, 0, 0, 0xffff, 0xffff, 0xffff)

	return cid, nil
}

func (w *Window) emptyCursor() (xproto.Cursor, error) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return 0, errors.New("x11: cursor on a closed window")
	}

	pix, err := xproto.NewPixmapId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreatePixmap(w.conn, 1, pix, xproto.Drawable(xid), 1, 1)

	pgc, err := xproto.NewGcontextId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreateGC(w.conn, pgc, xproto.Drawable(pix), 0, nil)
	xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(pix), pgc,
		1, 1, 0, 0, 0, 1, []byte{0, 0, 0, 0})
	xproto.FreeGC(w.conn, pgc)

	cid, err := xproto.NewCursorId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreateCursor(w.conn, cid, pix, pix, 0, 0, 0, 0, 0, 0, 0, 0)
	xproto.FreePixmap(w.conn, pix)

	return cid, nil
}

func (w *Window) cursorFontID() (xproto.Font, error) {
	w.mu.Lock()

	if w.cursorFont != 0 {
		font := w.cursorFont
		w.mu.Unlock()

		return font, nil
	}

	w.mu.Unlock()

	fid, err := xproto.NewFontId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.OpenFont(w.conn, fid, uint16(len("cursor")), "cursor")
	w.mu.Lock()

	if w.cursors == nil {
		w.mu.Unlock()
		xproto.CloseFont(w.conn, fid)

		return 0, errors.New("x11: cursor font on a freed window")
	}

	w.cursorFont = fid
	w.mu.Unlock()

	return fid, nil
}

func (w *Window) warpPointer(x, y int) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	if x < math.MinInt16 || x > math.MaxInt16 || y < math.MinInt16 || y > math.MaxInt16 {
		return
	}

	xproto.WarpPointer(w.conn, xproto.WindowNone, xid, 0, 0, 0, 0, int16(x), int16(y))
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

	plan, explicit, err := rendererPlan(api, forced, int(depth))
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

// setupGL creates the EGL-on-X11 presenter for the window.
func (w *Window) setupGL(xid xproto.Window, ww, hh int, visual uint32, r *gpu.Raster) error {
	dpy, err := openXDisplay()
	if err != nil {
		return err
	}

	rt := w.ctx.GPU()
	if rt == nil {
		rt = gpu.NewRuntime() // This presenter owns a private XOpenDisplay connection.
	}

	back, err := gl.NewWithConfig(gl.Config{
		Runtime: rt,
		Display: dpy.handle, Visual: visual, Width: ww, Height: hh,
	})
	if err != nil {
		dpy.close()

		return err
	}

	if err := back.AttachWindow(dpy.handle, uint32(xid), ww, hh); err != nil {
		back.Close()
		dpy.close()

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
		Display: dpy.handle, Window: uintptr(uint32(xid)), Width: ww, Height: hh,
	})
	if err != nil {
		dpy.close()

		return err
	}

	if !back.SurfaceAttached() {
		back.Close()
		dpy.close()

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

	w.glBack, w.vkBack, w.glDpy, w.glXid = nil, nil, nil, 0
	w.gpuActive = ""
	w.mu.Unlock()

	if back == nil && vk == nil && dpy == nil {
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

	dpy.close()
}

// gpuFailed schedules a full software redraw after a failed GPU frame.
func (w *Window) gpuFailed() {
	w.mu.Lock()

	w.gpuWanted = false
	w.mu.Unlock()
	w.gpuTeardown()
	w.requestFull()
}

func (w *Window) watchOutputs() {
	c := w.conn
	ext, err := xproto.QueryExtension(c, 5, "RANDR").Reply()

	if err != nil || ext == nil || !ext.Present {
		return
	}

	// Reply-only queries need the opcode, not randr.Init's global decoder writes.
	c.ExtLock.Lock()

	c.Extensions["RANDR"] = ext.MajorOpcode
	c.ExtLock.Unlock()

	v, err := randr.QueryVersion(c, 1, 3).Reply()
	if err != nil || v == nil {
		return
	}

	if v.MajorVersion < 1 || (v.MajorVersion == 1 && v.MinorVersion < 3) {
		return
	}

	w.loadOutputs()
}

func (w *Window) loadOutputs() {
	w.nextOutputCheck = time.Now().Add(time.Second)

	res, err := randr.GetScreenResourcesCurrent(w.conn, w.screen.Root).Reply()

	if err != nil || res == nil {
		return
	}

	periods := make(map[randr.Mode]time.Duration, len(res.Modes))
	for _, mode := range res.Modes {
		periods[randr.Mode(mode.Id)] = modePeriod(mode)
	}

	w.outputs = w.outputs[:0]
	for _, id := range res.Crtcs {
		crtc, err := randr.GetCrtcInfo(w.conn, id, res.ConfigTimestamp).Reply()
		if err != nil || crtc == nil || crtc.Mode == 0 {
			continue
		}

		x, y := int(crtc.X), int(crtc.Y)
		bounds := image.Rect(x, y, x+int(crtc.Width), y+int(crtc.Height))

		w.outputs = append(w.outputs, output{bounds, periods[crtc.Mode]})
	}

	w.updateRefresh()
}

func (w *Window) updateRefresh() {
	var origin image.Point

	if len(w.outputs) > 1 {
		pos, err := xproto.TranslateCoordinates(w.conn, xproto.Window(w.Handle()), w.screen.Root, 0, 0).Reply()
		if err != nil || pos == nil {
			return
		}

		origin = image.Pt(int(pos.DstX), int(pos.DstY))
	} else if len(w.outputs) == 1 {
		origin = w.outputs[0].bounds.Min
	}

	w.selectOutput(origin)
}

func (w *Window) selectOutput(origin image.Point) {
	w.mu.Lock()
	defer w.mu.Unlock()

	window := image.Rect(0, 0, w.w, w.h).Add(origin)
	old := w.refreshInterval()

	w.refresh = 0

	best := int64(0)

	for _, out := range w.outputs {
		r := window.Intersect(out.bounds)
		area := int64(r.Dx()) * int64(r.Dy())

		if area > best {
			best, w.refresh = area, out.period
		}
	}

	if !w.frameDue.IsZero() {
		w.frameDue = w.frameDue.Add(w.refreshInterval() - old)
	}
}

func (w *Window) waitDuration() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.xid == 0 {
		return -1 // Closed windows have no timer deadline.
	}

	wait := time.Duration(-1)
	if w.renderPending {
		wait = 0
		if !w.frameDue.IsZero() {
			wait = max(time.Until(w.frameDue), 0)
		}
	}

	now := time.Now()
	for _, t := range w.timers {
		d := max(t.due.Sub(now), 0)
		if wait < 0 || d < wait {
			wait = d
		}
	}

	return wait
}

func (w *Window) runDueTimers() {
	now := time.Now()

	var due []windowTimer

	w.mu.Lock()

	if w.xid == 0 {
		w.mu.Unlock()

		return
	}

	for key, t := range w.timers {
		if !t.due.After(now) {
			due = append(due, *t)

			delete(w.timers, key)
		}
	}

	cb := w.cb
	w.mu.Unlock()
	slices.SortFunc(due, func(a, b windowTimer) int { return cmp.Compare(a.id, b.id) })

	for _, t := range due {
		if t.user {
			if cb.OnTimer != nil {
				cb.OnTimer(cb.Data, w, t.id)
			}
		} else if t.fn != nil {
			t.fn()
		}

		w.mu.Lock()

		closed := w.xid == 0
		w.mu.Unlock()

		if closed {
			return
		}
	}
}

func (w *Window) refreshInterval() time.Duration {
	if w.refresh > 0 {
		return w.refresh
	}

	return time.Second / 60
}

// wmMessage sends an EWMH client message about the window to the root.
func (w *Window) wmMessage(typ string, l0, l1, l2, l3, l4 uint32) {
	atom, err := internAtom(w.conn, typ)
	if err != nil {
		return
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: w.xid,
		Type:   atom,
		Data: xproto.ClientMessageDataUnionData32New(
			[]uint32{l0, l1, l2, l3, l4},
		),
	}
	xproto.SendEvent(w.conn, false, w.screen.Root,
		xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(ev.Bytes()))
}

// netWmState changes up to two _NET_WM_STATE atoms, appending additions directly before mapping.
func (w *Window) netWmState(add bool, prop1, prop2 string) {
	attrs, err := xproto.GetWindowAttributes(w.conn, w.xid).Reply()
	if err == nil && attrs != nil && attrs.MapState == xproto.MapStateUnmapped {
		if add {
			w.appendState(prop1, prop2)
		}

		return
	}

	mode := uint32(0) // _NET_WM_STATE_REMOVE
	if add {
		mode = 1 // _NET_WM_STATE_ADD
	}

	first, _ := internAtom(w.conn, prop1)
	second := uint32(0)

	if prop2 != "" {
		if atom, err := internAtom(w.conn, prop2); err == nil {
			second = uint32(atom)
		}
	}

	w.wmMessage("_NET_WM_STATE", mode, uint32(first), second, 0, 0)
}

func (w *Window) appendState(prop1, prop2 string) {
	first, err := internAtom(w.conn, prop1)
	if err != nil {
		return
	}

	atoms := binary.LittleEndian.AppendUint32(nil, uint32(first))
	count := uint32(1)

	if prop2 != "" {
		second, err := internAtom(w.conn, prop2)
		if err != nil {
			return
		}

		atoms = binary.LittleEndian.AppendUint32(atoms, uint32(second))
		count++
	}

	xproto.ChangeProperty(w.conn, xproto.PropModeAppend, w.xid, w.atoms.netWmState,
		xproto.AtomAtom, 32, count, atoms)
}

// motifFrame toggles decorations through _MOTIF_WM_HINTS.
func (w *Window) motifFrame(show bool) {
	if w.xid == 0 {
		return
	}

	data := motifHintBytes(show)
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, w.xid, w.atoms.motifHints,
		w.atoms.motifHints, 32, 4, data)
}

func (w *Window) stackWindow(xid xproto.Window, lift bool) {
	mode := uint32(xproto.StackModeBelow)
	if lift {
		mode = xproto.StackModeAbove
	}

	xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowStackMode, []uint32{mode})
}

func (w *Window) setOpacity(xid xproto.Window, a float64) {
	if value, ok := opacityValue(a); ok {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint32(data, value)
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.netWmOpacity,
			xproto.AtomCardinal, 32, 1, data)
	} else {
		xproto.DeleteProperty(w.conn, xid, w.atoms.netWmOpacity)
	}
}

func (w *Window) setState(xid xproto.Window, a float64) {
	switch state := wmState(a); state {
	case 1: // XIconifyWindow
		w.wmMessage("WM_CHANGE_STATE", 3, 0, 0, 0, 0) // IconicState

	case 2: // XWithdrawWindow: unmap, then tell the root
		xproto.UnmapWindow(w.conn, xid)

		ev := xproto.UnmapNotifyEvent{Event: w.screen.Root, Window: xid}
		xproto.SendEvent(w.conn, false, w.screen.Root,
			xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify,
			string(ev.Bytes()))
	default:
		xproto.MapWindow(w.conn, xid)
		w.netWmState(state == 3, "_NET_WM_STATE_MAXIMIZED_HORZ", "_NET_WM_STATE_MAXIMIZED_VERT")
	}
}

func (w *Window) setSizeHints(xid xproto.Window, key string, a, b float64) {
	hints := sizeHints(w.conn, xid)
	w.mu.Lock()

	curW, curH := w.w, w.h
	w.mu.Unlock()
	applySizeHints(key, a, b, w.scale, curW, curH, hints)

	data := make([]byte, 18*4)
	if _, err := binary.Encode(data, binary.LittleEndian, hints); err != nil {
		return
	}

	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, xproto.AtomWmNormalHints,
		xproto.AtomWmSizeHints, 32, 18, data)
}

func (w *Window) setTransparent(xid xproto.Window, want bool) bool {
	if want != (w.depth == 32) {
		wasViewable := false
		if attrs, err := xproto.GetWindowAttributes(w.conn, xid).Reply(); err == nil && attrs != nil {
			wasViewable = attrs.MapState == xproto.MapStateViewable
		}

		w.destroyXID()

		if !w.createXID(want) {
			return false // no window: closed
		}

		if wasViewable {
			xproto.MapWindow(w.conn, w.xid)
			w.sync()
		}

		w.mu.Lock()

		w.full = true
		w.renderPending = true
		w.mu.Unlock()
		w.wakeLoop()
	}

	return true
}

func (w *Window) beginMove(xid xproto.Window) bool {
	reply, err := xproto.QueryPointer(w.conn, xid).Reply()
	if err != nil || reply == nil {
		return false
	}

	xproto.UngrabPointer(w.conn, xproto.TimeCurrentTime) // the manager takes the press's grab

	if w.ctx != nil {
		rasm.CancelPress(w.ctx, 0) // and its release clicks nothing
	}

	w.mu.Lock()

	w.moving = true
	w.mu.Unlock()
	w.wmMessage("_NET_WM_MOVERESIZE", positionWord(int32(reply.RootX)), positionWord(int32(reply.RootY)),
		8, 1, 1) // _NET_WM_MOVERESIZE_MOVE, X11 button 1, normal application

	return true
}

func (w *Window) windowState(xid xproto.Window) float64 {
	found := 0
	reply, err := xproto.GetProperty(w.conn, false, xid, w.atoms.netWmState,
		xproto.AtomAtom, 0, 64).Reply()

	if err == nil && reply != nil && reply.Format == 32 {
		for i := 0; (i+1)*4 <= len(reply.Value); i++ {
			atom := xproto.Atom(binary.LittleEndian.Uint32(reply.Value[i*4:]))
			if atom == w.atoms.stateMaxHorz {
				found |= 1
			}

			if atom == w.atoms.stateMaxVert {
				found |= 2
			}
		}
	}

	if found == 3 {
		return 3
	}

	return 0
}
