//go:build linux

// X11 window host over xgb; port of upstream kit_window_x11.c.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/gl"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type windowAtoms struct {
	delete, clipboard, utf8, targets, buiSel  xproto.Atom
	wmProtocols, netWmName                    xproto.Atom
	netWmState, stateAbove                    xproto.Atom
	stateMaxHorz, stateMaxVert                xproto.Atom
	motifHints, netWmOpacity, netWmMoveResize xproto.Atom
	wmChangeState                             xproto.Atom
}

const maxTimers = 64 // BK_MAX_TIMERS

var clipTimeout = 300 * time.Millisecond // the C's 300.0 ms clipboard wait

type windowTimer struct {
	id   int
	key  int64
	due  time.Time
	user bool
	fn   func() // host timer callback (Host.After)
}

// Window is BKWindow: one X11 toplevel and its frame loop.
type Window struct {
	conn   *xgb.Conn
	setup  *xproto.SetupInfo
	screen *xproto.ScreenInfo
	atoms  windowAtoms
	ctx    *kit.Context

	mu        sync.Mutex
	xid       xproto.Window
	gc        xproto.Gcontext
	depth     int
	cmap      xproto.Colormap
	title     string
	w, h      int
	scale     float32
	raster    *gpu.Raster
	cb        kit.WindowCallbacks
	prevHost  kit.Host
	gpuWanted bool
	gpuAPI    string
	gpuForced bool
	gpuActive string
	gpuDirty  bool
	frames    int
	closed    bool

	glBack *gl.Backend
	vkBack *vulkan.Backend
	glDpy  uintptr
	glXid  xproto.Window
	gpuErr error

	frameless bool // "override": kept for a new X window
	above     bool // "topmost": kept for a new X window
	moving    bool // "move" asked the manager, until Button1 is released

	renderPending bool
	full          bool
	wantFrame     bool
	frameVsync    bool
	frameDue      time.Time
	nextTimer     int
	nextHostTimer int64
	timers        map[int64]*windowTimer
	clipText      string
	ownsClip      bool

	clipForeign   string // the last text read from another owner
	clipForeignOK bool
	clipPending   bool
	clipWait      chan struct{}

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
	lastPressTime    xproto.Timestamp
	lastPressKey     xproto.Keycode
}

// init registers the X11 host with the kit factory and its display probe.
func init() {
	kit.SetWindowFactory(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
		return NewWindow(title, ctx, w, h)
	})
	kit.SetWindowSupported(Supported)
}

// Supported is BK_window_supported: an X11 display can be opened.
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

// Host state is process-wide as the C's g_* statics: the loop, quit, keep-alive,
// stop check and the wake pipe. Run stays per-window (documented deviation).
var (
	hostMu        sync.Mutex
	hostWindows   = map[*Window]struct{}{}
	hostKeepAlive bool
	hostStop      func() bool
	hostWakeCB    func()
	hostQuit      bool
	hostWake      = make(chan struct{}, 1)
	hostScreenW   int
	hostScreenH   int
	hostScale     = float32(1)
)

// displayScale is display_scale: BUI_UI_SCALE, else Xft.dpi over 96.
func displayScale(conn *xgb.Conn, screen *xproto.ScreenInfo) float32 {
	if env := os.Getenv("BUI_UI_SCALE"); env != "" {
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
		scale = 1 // BK_MAX(1.0f, dpi / 96.0f)
	}
	return scale
}

// resourceManagerString is XResourceManagerString: the RESOURCE_MANAGER property.
func resourceManagerString(conn *xgb.Conn, root xproto.Window) (string, bool) {
	reply, err := xproto.GetProperty(conn, false, root, xproto.AtomResourceManager,
		xproto.AtomString, 0, 1<<20).Reply()
	if err != nil || reply == nil || len(reply.Value) == 0 {
		return "", false
	}
	return string(reply.Value), true
}

// parseXftDPI is XrmGetResource("Xft.dpi", "Xft.Dpi") over the resource string.
func parseXftDPI(rms string) (float64, bool) {
	for _, line := range strings.Split(rms, "\n") {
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

func internAtom(conn *xgb.Conn, name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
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
		{"TARGETS", &a.targets},
		{"BUI_SELECTION", &a.buiSel},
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

// NewWindow is BK_window_new: connect, create the toplevel, install the host.
func NewWindow(title string, ctx *kit.Context, width, height int) (*Window, error) {
	conn, err := xgb.NewConn()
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

	scale := displayScale(conn, screen)
	kit.SetScale(scale)
	w, h := int(float32(width)*scale), int(float32(height)*scale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	win := &Window{
		conn:          conn,
		setup:         setup,
		screen:        screen,
		atoms:         atoms,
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
		wake:          make(chan struct{}, 1),
		readerStop:    make(chan struct{}),
	}
	win.gpuAPI, win.gpuErr = requestedRenderer()
	win.gpuWanted = win.gpuAPI != selection.Software
	if !win.createXID(false) {
		conn.Close()
		return nil, errors.New("x11: cannot create the window")
	}
	win.loadKeymap()
	win.detectableRepeat = enableDetectableAutoRepeat(conn)
	if os.Getenv("BUI_X11_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "bui x11: detectable autorepeat=%v\n", win.detectableRepeat)
	}
	win.installHost()
	win.sync()

	hostMu.Lock()
	hostWindows[win] = struct{}{}
	hostScreenW = int(screen.WidthInPixels)
	hostScreenH = int(screen.HeightInPixels)
	hostScale = scale
	hostMu.Unlock()

	go win.readEvents()
	return win, nil
}

// createXID is create_xid: the X window, with the root visual or a 32-bit ARGB
// one (the transparent path). A window's visual is fixed, so a change makes a new window.
func (w *Window) createXID(transparent bool) bool {
	xid, err := xproto.NewWindowId(w.conn)
	if err != nil {
		return false
	}
	eventMask := uint32(xproto.EventMaskExposure | xproto.EventMaskStructureNotify |
		xproto.EventMaskPointerMotion | xproto.EventMaskButtonPress |
		xproto.EventMaskButtonRelease | xproto.EventMaskKeyPress |
		xproto.EventMaskKeyRelease | xproto.EventMaskLeaveWindow |
		xproto.EventMaskFocusChange)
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
	xproto.CreateWindow(w.conn, depth, xid, w.screen.Root, 0, 0, uint16(w.w), uint16(w.h), 0,
		xproto.WindowClassInputOutput, visual, mask, values)
	w.xid = xid
	w.gc = 0
	w.cmap = cmap
	w.setWMProtocolsAt(xid)
	title := w.title
	w.setTitleAt(xid, title)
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

// destroyXID is destroy_xid: drop the X window before a new one (the window stays open).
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

// findARGBVisual is XMatchVisualInfo(screen, 32, TrueColor).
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

func (w *Window) installHost() {
	w.prevHost = w.ctx.Host
	w.ctx.SetHost(w)
}

// Host.Request is the kit's render request.
func (w *Window) Request() { w.request() }

// Host.SetCursor changes the pointer shape.
func (w *Window) SetCursor(cursor int) { w.applyCursor(cursor) }

// Host.Warp moves the pointer.
func (w *Window) Warp(x, y int) { w.warp(x, y) }

// Host.ClipGet is the X11 clipboard (with the built-in fallback).
func (w *Window) ClipGet() (string, bool) { return w.clipGet() }

// Host.ClipSet sets the X11 clipboard.
func (w *Window) ClipSet(text string) { w.clipSet(text) }

// Host.Data is the window itself.
func (w *Window) Data() any { return w }

// Host.CanSchedule reports that the loop runs timers.
func (w *Window) CanSchedule() bool { return true }

// Host.After schedules f on the loop; Stop cancels it.
func (w *Window) After(ms int, f func()) kit.Timer {
	if f == nil {
		return nil
	}
	w.mu.Lock()
	if len(w.timers) >= maxTimers {
		w.mu.Unlock()
		return nil
	}
	key := w.nextHostTimer
	w.nextHostTimer--
	w.timers[key] = &windowTimer{key: key, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond), fn: f}
	w.mu.Unlock()
	w.wakeLoop()
	return timerHandle{w: w, key: key}
}

type timerHandle struct {
	w   *Window
	key int64
}

func (h timerHandle) Stop() {
	h.w.mu.Lock()
	delete(h.w.timers, h.key)
	h.w.mu.Unlock()
}

// SetCallbacks is BK_window_set_callbacks.
func (w *Window) SetCallbacks(cb kit.WindowCallbacks) {
	w.mu.Lock()
	w.cb = cb
	w.mu.Unlock()
}

// Show is BK_window_show.
func (w *Window) Show() {
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	xproto.MapWindow(w.conn, xid)
	w.sync()
	w.request()
}

// Close is BK_window_close: the X window goes; the Go object stays usable.
func (w *Window) Close() {
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	w.closed = true
	xid := w.xid
	w.xid = 0
	w.mu.Unlock()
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
	// close_window does not quit: Run ends when no window is open (keep-alive aside).
	w.wakeLoop()
}

// Free is BK_window_free.
func (w *Window) Free() {
	if w == nil {
		return
	}
	w.Close()
	if w.ctx != nil {
		w.ctx.SetHost(w.prevHost)
	}
	hostMu.Lock()
	delete(hostWindows, w)
	hostMu.Unlock()
	w.readerStopOnce.Do(func() { close(w.readerStop) })
	if w.conn != nil {
		for _, c := range w.cursors {
			if c != 0 {
				xproto.FreeCursor(w.conn, c)
			}
		}
		w.cursors = nil
		if w.cursorFont != 0 {
			xproto.CloseFont(w.conn, w.cursorFont)
			w.cursorFont = 0
		}
		w.conn.Close()
	}
}

// IsOpen is BK_window_is_open.
func (w *Window) IsOpen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.closed && w.xid != 0
}

// SetTitle is BK_window_set_title.
func (w *Window) SetTitle(title string) {
	w.mu.Lock()
	xid := w.xid
	w.title = title
	w.mu.Unlock()
	if xid != 0 {
		w.setTitleAt(xid, title)
	}
}

func (w *Window) setTitleAt(xid xproto.Window, title string) {
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.netWmName,
		w.atoms.utf8, 8, uint32(len(title)), []byte(title))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, xproto.AtomWmName,
		xproto.AtomString, 8, uint32(len(title)), []byte(title))
}

// SetSize is BK_window_set_size; width and height are logical pixels.
func (w *Window) SetSize(width, height int) {
	w.mu.Lock()
	xid := w.xid
	if xid == 0 {
		w.mu.Unlock()
		return
	}
	w.w = max(1, int(float32(width)*w.scale))
	w.h = max(1, int(float32(height)*w.scale))
	nw, nh := w.w, w.h
	w.renderPending = true
	w.mu.Unlock()
	xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(nw), uint32(nh)})
	w.wakeLoop()
}

// GetSize is BK_window_get_size, in physical pixels as the C returns them.
func (w *Window) GetSize() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.xid == 0 {
		return 0, 0
	}
	return w.w, w.h
}

// Raster is BK_window_raster.
func (w *Window) Raster() *gpu.Raster { return w.raster }

// Renderer is the window context's frame state (the kit's bk_draw).
func (w *Window) Renderer() *kit.Renderer { return w.ctx.RD }

// SetGPU asks for the GPU presenter: true follows BUI_GPU/SetRenderer (auto
// by default), false returns to software. It attaches on the next frame.
func (w *Window) SetGPU(on bool) {
	w.mu.Lock()
	if on {
		var err error
		if !w.gpuForced {
			w.gpuAPI, err = requestedRenderer()
		}
		if err != nil {
			w.gpuErr = err
			w.gpuWanted = false
		} else {
			w.gpuErr = nil
			w.gpuWanted = w.gpuAPI != selection.Software
		}
	} else {
		w.gpuAPI, w.gpuForced = selection.Software, false
		w.gpuWanted = false
	}
	w.gpuDirty = true
	w.mu.Unlock()
	w.requestFull()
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
	w.gpuErr = nil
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

// GPUErr is the last GPU attach/present failure, if any. A window falls back
// to software and keeps running.
func (w *Window) GPUErr() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gpuErr
}

// Frames is BK_window_frames.
func (w *Window) Frames() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.frames
}

// Handle is BK_window_handle: the X11 Window id.
func (w *Window) Handle() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return uint32(w.xid)
}

// -- window manager requests (GHOST_WindowX11 / EWMH) --

// WM size hint flags (ICCCM WM_NORMAL_HINTS).
const (
	sizeHintPMinSize = 1 << 4
	sizeHintPMaxSize = 1 << 5
)

// wmMessage is wm_message: an EWMH client message about the window, to the root.
func (w *Window) wmMessage(typ string, l0, l1, l2, l3, l4 int64) {
	atom, err := internAtom(w.conn, typ)
	if err != nil {
		return
	}
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: w.xid,
		Type:   atom,
		Data:   xproto.ClientMessageDataUnionData32New([]uint32{uint32(l0), uint32(l1), uint32(l2), uint32(l3), uint32(l4)}),
	}
	xproto.SendEvent(w.conn, false, w.screen.Root,
		xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(ev.Bytes()))
}

// netWmState is net_wm_state: add/remove up to two _NET_WM_STATE properties. A
// window still unmapped has them set directly (EWMH), so an add is appended.
func (w *Window) netWmState(add bool, prop1, prop2 string) {
	attrs, err := xproto.GetWindowAttributes(w.conn, w.xid).Reply()
	if err == nil && attrs != nil && attrs.MapState == xproto.MapStateUnmapped {
		if add {
			atoms := make([]byte, 4)
			first, err := internAtom(w.conn, prop1)
			if err != nil {
				return
			}
			binary.LittleEndian.PutUint32(atoms[0:], uint32(first))
			if prop2 != "" {
				second, err := internAtom(w.conn, prop2)
				if err != nil {
					return
				}
				atoms = append(atoms, 0, 0, 0, 0)
				binary.LittleEndian.PutUint32(atoms[4:], uint32(second))
			}
			xproto.ChangeProperty(w.conn, xproto.PropModeAppend, w.xid, w.atoms.netWmState,
				xproto.AtomAtom, 32, uint32(len(atoms)/4), atoms)
		}
		return
	}
	mode := int64(0) // _NET_WM_STATE_REMOVE
	if add {
		mode = 1 // _NET_WM_STATE_ADD
	}
	first, _ := internAtom(w.conn, prop1)
	second := int64(0)
	if prop2 != "" {
		if atom, err := internAtom(w.conn, prop2); err == nil {
			second = int64(atom)
		}
	}
	w.wmMessage("_NET_WM_STATE", mode, int64(first), second, 0, 0)
}

// motifFrame is motif_frame: _MOTIF_WM_HINTS decorations on or off.
func (w *Window) motifFrame(show bool) {
	if w.xid == 0 {
		return
	}
	data := motifHintBytes(show)
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, w.xid, w.atoms.motifHints,
		w.atoms.motifHints, 32, 4, data)
}

// motifHintBytes is the four-long _MOTIF_WM_HINTS decorations word.
func motifHintBytes(show bool) []byte {
	decorations := int32(0)
	if show {
		decorations = 1
	}
	data := make([]byte, 16)
	binary.LittleEndian.PutUint32(data[0:], 1<<1) // MWM_HINTS_DECORATIONS
	binary.LittleEndian.PutUint32(data[8:], uint32(decorations))
	return data
}

// wmState is BK_CLAMP((int)a, 0, 3) for the "state" request.
func wmState(a float64) int {
	state := int(a)
	if state < 0 {
		return 0
	}
	if state > 3 {
		return 3
	}
	return state
}

// opacityValue is the _NET_WM_WINDOW_OPACITY word; ok is false at full opacity.
func opacityValue(a float64) (uint32, bool) {
	if a < 0 {
		a = 0
	}
	if a >= 1 {
		return 0, false
	}
	return uint32(a*float64(0xffffffff) + 0.5), true
}

// sizeHints is XGetWMNormalHints: the 18 WM_SIZE_HINTS words, zero when absent.
func sizeHints(conn *xgb.Conn, xid xproto.Window) []int32 {
	hints := make([]int32, 18)
	reply, err := xproto.GetProperty(conn, false, xid, xproto.AtomWmNormalHints,
		xproto.AtomWmSizeHints, 0, 18).Reply()
	if err != nil || reply == nil || reply.Format != 32 {
		return hints
	}
	for i := 0; i < 18 && (i+1)*4 <= len(reply.Value); i++ {
		hints[i] = int32(binary.LittleEndian.Uint32(reply.Value[i*4:]))
	}
	return hints
}

// applySizeHints is the minsize / maxsize / resizable branch of BK_window_wm.
func applySizeHints(key string, a, b float64, scale float32, curW, curH int, hints []int32) {
	switch key {
	case "minsize":
		hints[0] |= sizeHintPMinSize
		hints[5] = int32(int(a * float64(scale)))
		hints[6] = int32(int(b * float64(scale)))
	case "maxsize":
		hints[0] |= sizeHintPMaxSize
		hints[7] = int32(int(a * float64(scale)))
		hints[8] = int32(int(b * float64(scale)))
	case "resizable":
		if a == 0 || b == 0 {
			hints[0] |= sizeHintPMinSize | sizeHintPMaxSize
			minW, minH := int32(1), int32(1)
			if a == 0 {
				minW = int32(curW)
			}
			if b == 0 {
				minH = int32(curH)
			}
			hints[5], hints[7] = minW, minW
			hints[6], hints[8] = minH, minH
			if a != 0 {
				hints[7] = 1 << 15
			}
			if b != 0 {
				hints[8] = 1 << 15
			}
		}
	}
}

// WM is BK_window_wm: "pos", "minsize", "maxsize", "resizable", "topmost",
// "alpha", "override", "state", "lift", "lower", "focus", "move",
// "transparent". alpha uses the _NET_WM_WINDOW_OPACITY hint (the C X11 host
// ignores it); transparent makes the window again on a 32-bit ARGB visual.
func (w *Window) WM(key string, a, b float64) {
	if w == nil {
		return
	}
	w.mu.Lock()
	xid := w.xid
	frameless := w.frameless
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	switch key {
	case "pos":
		xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{uint32(int32(a)), uint32(int32(b))})
	case "override":
		frameless = a != 0 // no frame (not override_redirect: that gets no keys)
		w.mu.Lock()
		w.frameless = frameless
		w.mu.Unlock()
		w.motifFrame(!frameless)
	case "move":
		reply, err := xproto.QueryPointer(w.conn, xid).Reply()
		if err != nil || reply == nil {
			return
		}
		xproto.UngrabPointer(w.conn, xproto.TimeCurrentTime) // the manager takes the press's grab
		if w.ctx != nil {
			kit.CancelPress(w.ctx, 0) // and its release clicks nothing
		}
		w.mu.Lock()
		w.moving = true
		w.mu.Unlock()
		w.wmMessage("_NET_WM_MOVERESIZE", int64(reply.RootX), int64(reply.RootY),
			8, 1, 1) // _NET_WM_MOVERESIZE_MOVE, X11 button 1, normal application
	case "topmost":
		above := a != 0
		w.mu.Lock()
		w.above = above
		w.mu.Unlock()
		w.netWmState(above, "_NET_WM_STATE_ABOVE", "")
	case "alpha":
		if value, ok := opacityValue(a); ok {
			data := make([]byte, 4)
			binary.LittleEndian.PutUint32(data, value)
			xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.netWmOpacity,
				xproto.AtomCardinal, 32, 1, data)
		} else {
			xproto.DeleteProperty(w.conn, xid, w.atoms.netWmOpacity)
		}
	case "transparent":
		want := a != 0
		if want != (w.depth == 32) {
			wasViewable := false
			if attrs, err := xproto.GetWindowAttributes(w.conn, xid).Reply(); err == nil && attrs != nil {
				wasViewable = attrs.MapState == xproto.MapStateViewable
			}
			w.destroyXID()
			if !w.createXID(want) {
				return // no window: closed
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
	case "minsize", "maxsize", "resizable":
		hints := sizeHints(w.conn, xid)
		w.mu.Lock()
		curW, curH := w.w, w.h
		w.mu.Unlock()
		applySizeHints(key, a, b, w.scale, curW, curH, hints)
		data := make([]byte, 18*4)
		for i, v := range hints {
			binary.LittleEndian.PutUint32(data[i*4:], uint32(v))
		}
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, xproto.AtomWmNormalHints,
			xproto.AtomWmSizeHints, 32, 18, data)
	case "lift":
		xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowStackMode,
			[]uint32{xproto.StackModeAbove})
	case "lower":
		xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowStackMode,
			[]uint32{xproto.StackModeBelow})
	case "focus":
		xproto.SetInputFocus(w.conn, revertToParent, xid, xproto.TimeCurrentTime)
	case "state":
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
	w.sync()
}

// ensureHostDisplay answers screen queries before any window exists.
var hostDisplayOnce sync.Once

func ensureHostDisplay() {
	hostMu.Lock()
	need := hostScreenW == 0
	hostMu.Unlock()
	if !need {
		return
	}
	hostDisplayOnce.Do(func() {
		conn, err := xgb.NewConn()
		if err != nil {
			return
		}
		setup := xproto.Setup(conn)
		screen := setup.DefaultScreen(conn)
		scale := float32(1)
		if v := os.Getenv("BUI_UI_SCALE"); v != "" {
			if f, err := strconv.ParseFloat(v, 32); err == nil && f > 0 {
				scale = float32(f)
			}
		}
		hostMu.Lock()
		if hostScreenW == 0 {
			hostScreenW, hostScreenH, hostScale = int(screen.WidthInPixels), int(screen.HeightInPixels), scale
		}
		hostMu.Unlock()
		conn.Close()
	})
}

// WMGet is BK_window_wm_get: "pos", "state", "screen", "pointer", "scale".
func (w *Window) WMGet(key string) (float64, float64, bool) {
	if w == nil {
		ensureHostDisplay()
		hostMu.Lock()
		sw, sh, scale := hostScreenW, hostScreenH, hostScale
		hostMu.Unlock()
		switch key {
		case "screen":
			if sw == 0 {
				return 0, 0, false
			}
			return float64(sw), float64(sh), true
		case "scale":
			if sw == 0 {
				return 0, 0, false
			}
			return float64(scale), float64(scale), true
		}
		return 0, 0, false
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
			return 3, 0, true
		}
		return 0, 0, true
	}
	return 0, 0, false
}

// SetProgress is BK_window_set_progress. X11 has no taskbar progress; upstream
// uses the D-Bus launcher entry (kit/intern/shell), deferred with the shell.
func (w *Window) SetProgress(state int, value float32) bool { return false }

// RenderNow is BK_window_render_now.
func (w *Window) RenderNow() {
	w.mu.Lock()
	xid := w.xid
	if xid != 0 { // render_window consumes the pending flags
		w.renderPending = false
		w.full = false
	}
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	w.render(true) // C renders inline, loop or not
	w.sync()
}

// Timer is BK_window_timer: a one-shot user timer, id > 0.
func (w *Window) Timer(ms int) int {
	w.mu.Lock()
	if len(w.timers) >= maxTimers {
		w.mu.Unlock()
		return -1
	}
	id := w.nextTimer
	w.nextTimer++
	w.timers[int64(id)] = &windowTimer{id: id, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond), user: true}
	w.mu.Unlock()
	w.wakeLoop()
	return id
}

// CancelTimer is BK_window_cancel_timer.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()
	delete(w.timers, int64(id))
	w.mu.Unlock()
}

// RequestFrame is BK_window_request_frame.
func (w *Window) RequestFrame(vsync bool) {
	w.mu.Lock()
	w.renderPending = true
	w.wantFrame = true
	w.frameVsync = vsync // frame_due is left alone, as the C
	w.mu.Unlock()
	w.wakeLoop()
}

// Run is BK_window_run: one loop until the window closes or Quit. A window
// with keep-alive runs on with no X window (the C loop is process-wide; this
// loop is per-window, so a multi-window app runs one loop per window).
func (w *Window) Run() {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return
	}
	w.running = true
	w.quitting = false
	w.mu.Unlock()
	hostMu.Lock()
	hostQuit = false
	hostMu.Unlock()
	defer func() {
		w.mu.Lock()
		w.running = false
		w.mu.Unlock()
	}()

	for {
		if !w.IsOpen() && !KeepAlive() {
			return
		}
		if w.isQuitting() {
			return
		}
		w.drainEvents()
		w.runDueTimers()
		w.renderIfPending()
		wait := w.waitDuration()
		var timeout <-chan time.Time
		var timer *time.Timer
		if wait >= 0 {
			timer = time.NewTimer(wait)
			timeout = timer.C
		}
		select {
		case <-w.wake:
		case <-hostWake:
			w.callWake()
		case ev, ok := <-w.events:
			if !ok {
				if timer != nil {
					timer.Stop()
				}
				return
			}
			w.queued = ev
		case <-timeout:
		}
		if timer != nil {
			timer.Stop()
		}
		if stop := StopCheck(); stop != nil && stop() {
			return
		}
	}
}

// RunFor runs the loop for at most d (d <= 0: until the window closes).
func (w *Window) RunFor(d time.Duration) {
	if d <= 0 {
		w.Run()
		return
	}
	timer := time.AfterFunc(d, w.Quit)
	defer timer.Stop()
	w.Run()
}

// Pump is BK_window_pump: handle what is pending and return the open windows.
func (w *Window) Pump() int {
	if w != nil && !w.isRunning() {
		w.pumpOne()
	}
	// C's pump turns every open window; Go keeps one connection per window
	hostMu.Lock()
	all := make([]*Window, 0, len(hostWindows))
	for win := range hostWindows {
		all = append(all, win)
	}
	hostMu.Unlock()
	for _, win := range all {
		if win != w && !win.isRunning() {
			win.pumpOne()
		}
	}
	return openWindowCount()
}

// Running reports whether the window's loop is active.
func (w *Window) Running() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

// isRunning reports whether the window's own loop owns its state.
func (w *Window) isRunning() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

// pumpOne is one window's part of turn().
func (w *Window) pumpOne() {
	w.drainWake()
	// turn(max(0, frame_wait())): wait for a pending frame, taking an event meanwhile.
	if d := w.frameWait(); d > 0 {
		timer := time.NewTimer(d)
		select {
		case <-w.wake:
		case <-hostWake:
			w.callWake()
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
	w.drainEvents()
	w.runDueTimers()
	w.renderIfPending()
}

// openWindowCount is g_open: the process's open windows.
func openWindowCount() int {
	hostMu.Lock()
	windows := make([]*Window, 0, len(hostWindows))
	for win := range hostWindows {
		windows = append(windows, win)
	}
	hostMu.Unlock()
	n := 0
	for _, win := range windows {
		if win.IsOpen() {
			n++
		}
	}
	return n
}

// frameWait is frame_wait: ms until this window's pending frame is due.
func (w *Window) frameWait() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.xid == 0 || !w.renderPending {
		return -1
	}
	if w.frameDue.IsZero() {
		return 0
	}
	d := time.Until(w.frameDue)
	if d < 0 {
		d = 0
	}
	return d
}

// Quit is BK_window_quit for this window's loop: a close or RunFor timeout.
func (w *Window) Quit() {
	w.mu.Lock()
	w.quitting = true
	w.mu.Unlock()
	w.wakeLoop()
}

// Quit is BK_window_quit: every running loop stops.
func Quit() {
	hostMu.Lock()
	hostQuit = true
	windows := make([]*Window, 0, len(hostWindows))
	for win := range hostWindows {
		windows = append(windows, win)
	}
	hostMu.Unlock()
	select {
	case hostWake <- struct{}{}:
	default:
	}
	for _, win := range windows {
		win.wakeLoop()
	}
}

// KeepAlive is the g_keep_alive read: the loop runs with no windows open.
func KeepAlive() bool {
	hostMu.Lock()
	defer hostMu.Unlock()
	return hostKeepAlive
}

// SetKeepAlive is BK_window_set_keep_alive.
func SetKeepAlive(on bool) {
	hostMu.Lock()
	hostKeepAlive = on
	hostMu.Unlock()
}

// StopCheck is the g_stop read.
func StopCheck() func() bool {
	hostMu.Lock()
	defer hostMu.Unlock()
	return hostStop
}

// SetStopCheck is BK_window_set_stop_check.
func SetStopCheck(stop func() bool) {
	hostMu.Lock()
	hostStop = stop
	hostMu.Unlock()
}

// WakeInit is BK_window_wake_init: cb runs on the loop's thread soon after a
// Wake (coalesced). Go channels need no pipe setup, so it is always ready.
func WakeInit(cb func()) bool {
	hostMu.Lock()
	hostWakeCB = cb
	hostMu.Unlock()
	return true
}

// Wake is BK_window_wake: thread-safe, wakes the loop to call its wake callback.
func Wake() {
	select {
	case hostWake <- struct{}{}:
	default:
	}
}

func (w *Window) callWake() {
	hostMu.Lock()
	cb := hostWakeCB
	hostMu.Unlock()
	if cb != nil {
		cb()
	}
}

func (w *Window) drainWake() {
	select {
	case <-hostWake:
		w.callWake()
	default:
	}
}

func (w *Window) isQuitting() bool {
	hostMu.Lock()
	stop := hostQuit
	hostMu.Unlock()
	if stop {
		return true
	}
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

func (w *Window) request() {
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
			if os.Getenv("BUI_X11_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "bui x11: %v\n", err)
			}
			continue
		}
		// Take clipboard answers here so a clipGet on the loop's thread can wait.
		if sn, ok := ev.(xproto.SelectionNotifyEvent); ok && w.clipIsOurs(&sn) {
			w.clipNotify(&sn)
			continue
		}
		select {
		case w.events <- ev:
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

func (w *Window) renderIfPending() {
	w.mu.Lock()
	pending, full := w.renderPending, w.full
	if pending && !w.frameDue.IsZero() && time.Now().Before(w.frameDue) {
		w.mu.Unlock()
		return // turn(): render only once the frame is due
	}
	w.renderPending = false
	w.full = false
	w.mu.Unlock()
	if pending {
		w.render(full)
	}
}

func (w *Window) waitDuration() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.xid == 0 {
		return -1 // run_timers / next_wait skip a window with no xid
	}
	wait := time.Duration(-1)
	if w.renderPending {
		wait = 0
		if !w.frameDue.IsZero() {
			wait = time.Until(w.frameDue)
			if wait < 0 {
				wait = 0
			}
		}
	}
	now := time.Now()
	for _, t := range w.timers {
		d := t.due.Sub(now)
		if d < 0 {
			d = 0
		}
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
	if w.xid == 0 { // run_timers only visits open windows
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
		closed := w.xid == 0 // C stops run_timers once the window is gone
		w.mu.Unlock()
		if closed {
			return
		}
	}
}

func refreshInterval() time.Duration { return time.Second / 60 }

func (w *Window) render(full bool) {
	start := time.Now()
	w.mu.Lock()
	xid := w.xid
	wantFrame := w.wantFrame
	hasFrameCB := w.cb.OnFrame != nil
	if wantFrame && hasFrameCB { // the C clears it only for an on_frame callback
		w.wantFrame = false
	}
	vsync := w.frameVsync
	cb := w.cb
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	// attach or drop the GL presenter before drawing this frame
	w.syncGPU()
	if wantFrame && hasFrameCB && cb.OnFrame != nil {
		cb.OnFrame(cb.Data, w)
	}
	w.mu.Lock()
	xid = w.xid
	ww, hh := w.w, w.h
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	ww, hh = max(1, ww), max(1, hh)
	if w.raster.Width() != ww || w.raster.Height() != hh {
		full = true
	}
	regions := w.ctx.Render(w.raster, ww, hh, full)
	if regions != 0 || full {
		w.Present(nil, w.raster)
	}
	// The post-render bookkeeping runs even when nothing was presented: a
	// requested or animated frame must keep the pump going (C render_window).
	w.mu.Lock()
	if regions != 0 || full {
		w.frames++
	}
	if w.wantFrame { // the frame callback asked for the next frame
		w.renderPending = true
	}
	if w.ctx.Animating() {
		w.renderPending = true
	}
	// the next frame is due one refresh after this one started, except an
	// uncapped frame request (C's frame_due = uncapped ? 0 : start + refresh)
	if wantFrame || w.ctx.Animating() {
		if wantFrame && !vsync {
			w.frameDue = time.Time{}
		} else {
			w.frameDue = start.Add(refreshInterval())
		}
	}
	w.mu.Unlock()
}

func (w *Window) present(all bool) {
	w.mu.Lock()
	xid, gc := w.xid, w.gc
	depth := w.depth
	back := w.glBack
	vk := w.vkBack
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	if vk != nil {
		// the sink drew into the offscreen target: copy into a swapchain
		// image and present. A hard failure hands the window to software.
		if err := vk.Present(); err != nil {
			w.gpuFailed(err)
		}
		return
	}
	if back != nil {
		// the sink drew into the offscreen target: blit and swap. A failed
		// swap hands the window back to the software raster.
		if err := back.Present(); err != nil {
			w.gpuFailed(err)
		}
		return
	}
	pixels := w.raster.Pixels()
	rw, rh := w.raster.Width(), w.raster.Height()
	rects := [][4]int{{0, 0, rw, rh}}
	if !all {
		d := w.raster.Damage()
		if len(d) == 0 {
			return // nothing changed: no upload
		}
		rects = d
	}
	for _, rc := range rects {
		w.putImage(pixels, rw, rh, xid, gc, depth, rc)
	}
}

// putImage sends one rect, in bands under X's 256 KiB request cap.
func (w *Window) putImage(pixels []uint32, rw, rh int, xid xproto.Window, gc xproto.Gcontext, depth int, rc [4]int) {
	rx, ry := max(0, rc[0]), max(0, rc[1])
	rx1, ry1 := min(rw, rc[0]+rc[2]), min(rh, rc[1]+rc[3])
	if rx1 <= rx || ry1 <= ry {
		return
	}
	ww, hh := rx1-rx, ry1-ry
	const maxRequest = 240000
	rows := maxRequest / (ww * 4)
	if rows < 1 {
		rows = 1
	}
	alpha := depth == 32
	for y := 0; y < hh; y += rows {
		n := min(rows, hh-y)
		buf := w.presentScratch(n * ww * 4)
		for r := 0; r < n; r++ {
			src := pixels[(ry+y+r)*rw+rx:]
			dst := buf[r*ww*4:]
			for x := 0; x < ww; x++ {
				v := src[x]
				dst[4*x+0] = byte(v)
				dst[4*x+1] = byte(v >> 8)
				dst[4*x+2] = byte(v >> 16)
				if alpha {
					dst[4*x+3] = byte(v >> 24)
				} else {
					dst[4*x+3] = 0
				}
			}
		}
		xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(xid), gc,
			uint16(ww), uint16(n), int16(rx), int16(ry+y), 0, byte(depth), buf)
	}
}

func (w *Window) presentScratch(n int) []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	if cap(w.presentBuf) < n {
		w.presentBuf = make([]byte, n)
	}
	return w.presentBuf[:n]
}

// Touch is a touch contact for the window's context, the host seam of
// BK_touch. XInput 2 delivery is a documented host gap: xgb reads fixed
// 32-byte events and its GeGenericEvent drops the XI2 event body, so a
// binding that owns an XI2 connection (or another toolkit) forwards its
// contacts here. x, y are window pixels as Motion takes them.
func (w *Window) Touch(id, phase int, x, y float32, timeMs float64, mods int) int {
	if w == nil || w.ctx == nil {
		return 0
	}
	return w.ctx.Touch(id, phase, x, y, timeMs, mods)
}

// -- input mapping (GHOST_SystemX11::processEvent) --

func modsOf(state uint16) int {
	m := 0
	if state&xproto.KeyButMaskShift != 0 {
		m |= kit.Shift
	}
	if state&xproto.KeyButMaskControl != 0 {
		m |= kit.Ctrl
	}
	if state&xproto.KeyButMaskMod1 != 0 {
		m |= kit.Alt
	}
	if state&xproto.KeyButMaskButton1 != 0 {
		m |= kit.Button1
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
	level := 0
	if isKPKeysym(w.keymap[base+gbase]) {
		// the keypad key type: NumLock selects the digit level, Shift is
		// ignored (XLookupString)
		if state&xproto.KeyButMaskMod2 != 0 {
			level = 1
		}
	} else {
		if state&xproto.KeyButMaskShift != 0 {
			level = 1
		}
		if state&xproto.KeyButMaskMod5 != 0 && stride >= 4 { // AltGr needs a third level
			level += 2
		}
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
		if level == 1 {
			level = 0
		} else {
			level = 1
		}
		idx = gbase + level
		if idx >= per {
			idx = level % per
		}
		ks = w.keymap[base+idx]
	}
	return ks
}

// isKPKeysym is XKB's keypad key type range.
func isKPKeysym(ks xproto.Keysym) bool { return ks >= 0xff80 && ks <= 0xffbd }

func isLetterKeysym(ks xproto.Keysym) bool {
	if (ks >= 'a' && ks <= 'z') || (ks >= 'A' && ks <= 'Z') {
		return true
	}
	if r, ok := keysymUnicode[ks]; ok {
		return unicode.IsLetter(r)
	}
	return false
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
		w.lastPressTime, w.lastPressKey = e.Time, e.Detail
		w.handleKey(e, true)
	case xproto.KeyReleaseEvent:
		if !w.detectableRepeat {
			// C peeks only when another event is already queued: an
			// autorepeat is a release followed by a press at the same time
			if next, ok := w.peekEvent(); ok {
				if kp, ok := next.(xproto.KeyPressEvent); ok && kp.Time == e.Time && kp.Detail == e.Detail {
					return // the press stays queued and repeats
				}
			}
		}
		w.handleKey(xproto.KeyPressEvent(e), false)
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
	case xproto.SelectionRequestEvent:
		w.serveSelection(&e)
	case xproto.SelectionNotifyEvent:
		w.clipNotify(&e)
	case xproto.SelectionClearEvent:
		if e.Selection == w.atoms.clipboard {
			w.mu.Lock()
			w.ownsClip = false
			w.mu.Unlock()
		}
	case xproto.MappingNotifyEvent:
		w.loadKeymap() // MappingNotify is delivered to every client
	}
}

// peekEvent takes the next event without consuming it, like XPeekEvent.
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
		w.ctx.Press(int(e.EventX), int(e.EventY), mods|kit.Button1)
	case 2:
		w.ctx.Button(int(e.EventX), int(e.EventY), 2, false, mods)
	case 3:
		w.ctx.ContextMenu(int(e.EventX), int(e.EventY), mods)
	case 4, 5:
		dy := float32(1)
		if e.Detail == 5 {
			dy = -1
		}
		w.ctx.Scroll(int(e.EventX), int(e.EventY), 0, dy, mods&^kit.Button1)
	case 6, 7:
		dx := float32(-1)
		if e.Detail == 7 {
			dx = 1
		}
		w.ctx.Scroll(int(e.EventX), int(e.EventY), dx, 0, mods&^kit.Button1)
	}
}

func (w *Window) handleButtonRelease(e *xproto.ButtonReleaseEvent) {
	mods := modsOf(e.State) &^ kit.Button1
	switch e.Detail {
	case 1:
		w.mu.Lock()
		moving := w.moving
		w.moving = false
		w.mu.Unlock()
		if moving { // released before the manager took the pointer
			w.wmMessage("_NET_WM_MOVERESIZE", int64(e.RootX), int64(e.RootY),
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
		if len(w.ctx.Popups) > 0 && kit.PieDataOf(w.ctx.Popups[len(w.ctx.Popups)-1]) != nil {
			w.ctx.ClosePopups() // bk_window_focus: a pie menu closes on deactivate
		}
	}
	w.mu.Lock()
	cb := w.cb
	w.mu.Unlock()
	if cb.OnFocus != nil {
		cb.OnFocus(cb.Data, w, active)
	}
}

// -- host services --

func (w *Window) applyCursor(cursor int) {
	cursor = kit.ClampI(cursor, 0, 12)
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
		w.cursors[cursor] = cur
		w.mu.Unlock()
	}
	xproto.ChangeWindowAttributes(w.conn, xid, xproto.CwCursor, []uint32{uint32(cur)})
}

var xCursorGlyphs = [13]uint16{
	68, 108, 116, 152, 34, 60, 52, 68, 12, 14, 0, 150, 150,
}

func (w *Window) createCursor(shape int) (xproto.Cursor, error) {
	if shape == kit.CursorNone {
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
	glyph := xCursorGlyphs[shape]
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
	w.cursorFont = fid
	w.mu.Unlock()
	return fid, nil
}

func (w *Window) warp(x, y int) {
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	xproto.WarpPointer(w.conn, xproto.WindowNone, xid, 0, 0, 0, 0, int16(x), int16(y))
}

func (w *Window) clipGet() (string, bool) {
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return "", false
	}
	reply, err := xproto.GetSelectionOwner(w.conn, w.atoms.clipboard).Reply()
	if err == nil && reply != nil {
		if reply.Owner == xid {
			w.mu.Lock()
			text := w.clipText
			w.mu.Unlock()
			return text, true
		}
		if reply.Owner == 0 {
			return "", false
		}
	}
	// host_clipboard_get asks; the reader's SelectionNotify fills the cache.
	w.mu.Lock()
	wait := w.clipWait
	pending := w.clipPending
	if !pending {
		wait = make(chan struct{})
		w.clipWait = wait
		w.clipPending = true
		w.clipForeign, w.clipForeignOK = "", false // never serve the previous owner
	}
	w.mu.Unlock()
	if !pending {
		xproto.ConvertSelection(w.conn, xid, w.atoms.clipboard, w.atoms.utf8,
			w.atoms.buiSel, xproto.TimeCurrentTime)
		w.sync()
	}
	w.clipAwait(wait)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.clipForeignOK {
		return w.clipForeign, true
	}
	return "", false
}

// clipAwait waits for the reader's answer; on timeout the request is dropped and
// the cached text is the fallback (host_clipboard_get's 300 ms loop).
func (w *Window) clipAwait(wait chan struct{}) {
	timer := time.NewTimer(clipTimeout)
	select {
	case <-wait:
	case <-timer.C:
		w.mu.Lock()
		if w.clipWait == wait {
			w.clipPending = false
			w.clipWait = nil
		}
		w.mu.Unlock()
	}
	timer.Stop()
}

// clipIsOurs reports a SelectionNotify for the pending CLIPBOARD conversion.
func (w *Window) clipIsOurs(e *xproto.SelectionNotifyEvent) bool {
	w.mu.Lock()
	xid := w.xid
	pending := w.clipPending
	w.mu.Unlock()
	return pending && xid != 0 && e.Requestor == xid && e.Selection == w.atoms.clipboard &&
		(e.Property == w.atoms.buiSel || e.Property == xproto.AtomNone)
}

// clipNotify is the SelectionNotify half of XConvertSelection: the owner put its
// text on our BUI_SELECTION property; take it and wake a waiting clipGet.
func (w *Window) clipNotify(e *xproto.SelectionNotifyEvent) {
	if !w.clipIsOurs(e) {
		return
	}
	w.mu.Lock()
	xid := w.xid
	wait := w.clipWait
	w.mu.Unlock()
	text, ok := "", false
	if e.Property != xproto.AtomNone {
		reply, err := xproto.GetProperty(w.conn, true, xid, e.Property, xproto.AtomAny, 0, 1<<18).Reply()
		if err == nil && reply != nil && reply.Format == 8 {
			text, ok = string(reply.Value), true
		}
	}
	w.mu.Lock()
	w.clipForeign, w.clipForeignOK = text, ok
	if w.clipPending && w.clipWait == wait {
		w.clipPending = false
		if w.clipWait != nil {
			close(w.clipWait)
			w.clipWait = nil
		}
	}
	w.mu.Unlock()
}

func (w *Window) clipSet(text string) {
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
	if rq.Property == xproto.AtomNone {
		notify.Property = xproto.AtomNone
		xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
		return
	}
	switch {
	case rq.Target == w.atoms.targets:
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data[0:], uint32(w.atoms.targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(w.atoms.utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, rq.Property,
			xproto.AtomAtom, 32, 3, data)
	case rq.Target == w.atoms.utf8 || rq.Target == xproto.AtomString:
		w.mu.Lock()
		text, owns := w.clipText, w.ownsClip
		w.mu.Unlock()
		if !owns {
			notify.Property = xproto.AtomNone
			break
		}
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, rq.Property,
			rq.Target, 8, uint32(len(text)), []byte(text))
	default:
		notify.Property = xproto.AtomNone
	}
	xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
}

type legacyKeysym struct {
	name string
	r    rune
}

// legacyKeysyms covers the classic non-Latin keysyms and named media/dead keys.
var legacyKeysyms = map[xproto.Keysym]legacyKeysym{
	0x05c1:     {"Arabic_hamza", 0x0621},
	0x05c2:     {"Arabic_maddaonalef", 0x0622},
	0x05c3:     {"Arabic_hamzaonalef", 0x0623},
	0x05c4:     {"Arabic_hamzaonwaw", 0x0624},
	0x05c5:     {"Arabic_hamzaunderalef", 0x0625},
	0x05c6:     {"Arabic_hamzaonyeh", 0x0626},
	0x05c7:     {"Arabic_alef", 0x0627},
	0x05c8:     {"Arabic_beh", 0x0628},
	0x05c9:     {"Arabic_tehmarbuta", 0x0629},
	0x05ca:     {"Arabic_teh", 0x062a},
	0x05cb:     {"Arabic_theh", 0x062b},
	0x05cc:     {"Arabic_jeem", 0x062c},
	0x05cd:     {"Arabic_hah", 0x062d},
	0x05ce:     {"Arabic_khah", 0x062e},
	0x05cf:     {"Arabic_dal", 0x062f},
	0x05d0:     {"Arabic_thal", 0x0630},
	0x05d1:     {"Arabic_ra", 0x0631},
	0x05d2:     {"Arabic_zain", 0x0632},
	0x05d3:     {"Arabic_seen", 0x0633},
	0x05d4:     {"Arabic_sheen", 0x0634},
	0x05d5:     {"Arabic_sad", 0x0635},
	0x05d6:     {"Arabic_dad", 0x0636},
	0x05d7:     {"Arabic_tah", 0x0637},
	0x05d8:     {"Arabic_zah", 0x0638},
	0x05d9:     {"Arabic_ain", 0x0639},
	0x05da:     {"Arabic_ghain", 0x063a},
	0x05e0:     {"Arabic_tatweel", 0x0640},
	0x05e1:     {"Arabic_feh", 0x0641},
	0x05e2:     {"Arabic_qaf", 0x0642},
	0x05e3:     {"Arabic_kaf", 0x0643},
	0x05e4:     {"Arabic_lam", 0x0644},
	0x05e5:     {"Arabic_meem", 0x0645},
	0x05e6:     {"Arabic_noon", 0x0646},
	0x05e7:     {"Arabic_ha", 0x0647},
	0x05e8:     {"Arabic_waw", 0x0648},
	0x05e9:     {"Arabic_alefmaksura", 0x0649},
	0x05ea:     {"Arabic_yeh", 0x064a},
	0x05eb:     {"Arabic_fathatan", 0x064b},
	0x05ec:     {"Arabic_dammatan", 0x064c},
	0x05ed:     {"Arabic_kasratan", 0x064d},
	0x05ee:     {"Arabic_fatha", 0x064e},
	0x05ef:     {"Arabic_damma", 0x064f},
	0x05f0:     {"Arabic_kasra", 0x0650},
	0x05f1:     {"Arabic_shadda", 0x0651},
	0x05f2:     {"Arabic_sukun", 0x0652},
	0x06a3:     {"Cyrillic_io", 0x0451},
	0x06a8:     {"Cyrillic_je", 0x0458},
	0x06a9:     {"Cyrillic_lje", 0x0459},
	0x06aa:     {"Cyrillic_nje", 0x045a},
	0x06af:     {"Cyrillic_dzhe", 0x045f},
	0x06b3:     {"Cyrillic_IO", 0x0401},
	0x06b8:     {"Cyrillic_JE", 0x0408},
	0x06b9:     {"Cyrillic_LJE", 0x0409},
	0x06ba:     {"Cyrillic_NJE", 0x040a},
	0x06bf:     {"Cyrillic_DZHE", 0x040f},
	0x06c0:     {"Cyrillic_yu", 0x044e},
	0x06c1:     {"Cyrillic_a", 0x0430},
	0x06c2:     {"Cyrillic_be", 0x0431},
	0x06c3:     {"Cyrillic_tse", 0x0446},
	0x06c4:     {"Cyrillic_de", 0x0434},
	0x06c5:     {"Cyrillic_ie", 0x0435},
	0x06c6:     {"Cyrillic_ef", 0x0444},
	0x06c7:     {"Cyrillic_ghe", 0x0433},
	0x06c8:     {"Cyrillic_ha", 0x0445},
	0x06c9:     {"Cyrillic_i", 0x0438},
	0x06ca:     {"Cyrillic_shorti", 0x0439},
	0x06cb:     {"Cyrillic_ka", 0x043a},
	0x06cc:     {"Cyrillic_el", 0x043b},
	0x06cd:     {"Cyrillic_em", 0x043c},
	0x06ce:     {"Cyrillic_en", 0x043d},
	0x06cf:     {"Cyrillic_o", 0x043e},
	0x06d0:     {"Cyrillic_pe", 0x043f},
	0x06d1:     {"Cyrillic_ya", 0x044f},
	0x06d2:     {"Cyrillic_er", 0x0440},
	0x06d3:     {"Cyrillic_es", 0x0441},
	0x06d4:     {"Cyrillic_te", 0x0442},
	0x06d5:     {"Cyrillic_u", 0x0443},
	0x06d6:     {"Cyrillic_zhe", 0x0436},
	0x06d7:     {"Cyrillic_ve", 0x0432},
	0x06d8:     {"Cyrillic_softsign", 0x044c},
	0x06d9:     {"Cyrillic_yeru", 0x044b},
	0x06da:     {"Cyrillic_ze", 0x0437},
	0x06db:     {"Cyrillic_sha", 0x0448},
	0x06dc:     {"Cyrillic_e", 0x044d},
	0x06dd:     {"Cyrillic_shcha", 0x0449},
	0x06de:     {"Cyrillic_che", 0x0447},
	0x06df:     {"Cyrillic_hardsign", 0x044a},
	0x06e0:     {"Cyrillic_YU", 0x042e},
	0x06e1:     {"Cyrillic_A", 0x0410},
	0x06e2:     {"Cyrillic_BE", 0x0411},
	0x06e3:     {"Cyrillic_TSE", 0x0426},
	0x06e4:     {"Cyrillic_DE", 0x0414},
	0x06e5:     {"Cyrillic_IE", 0x0415},
	0x06e6:     {"Cyrillic_EF", 0x0424},
	0x06e7:     {"Cyrillic_GHE", 0x0413},
	0x06e8:     {"Cyrillic_HA", 0x0425},
	0x06e9:     {"Cyrillic_I", 0x0418},
	0x06ea:     {"Cyrillic_SHORTI", 0x0419},
	0x06eb:     {"Cyrillic_KA", 0x041a},
	0x06ec:     {"Cyrillic_EL", 0x041b},
	0x06ed:     {"Cyrillic_EM", 0x041c},
	0x06ee:     {"Cyrillic_EN", 0x041d},
	0x06ef:     {"Cyrillic_O", 0x041e},
	0x06f0:     {"Cyrillic_PE", 0x041f},
	0x06f1:     {"Cyrillic_YA", 0x042f},
	0x06f2:     {"Cyrillic_ER", 0x0420},
	0x06f3:     {"Cyrillic_ES", 0x0421},
	0x06f4:     {"Cyrillic_TE", 0x0422},
	0x06f5:     {"Cyrillic_U", 0x0423},
	0x06f6:     {"Cyrillic_ZHE", 0x0416},
	0x06f7:     {"Cyrillic_VE", 0x0412},
	0x06f8:     {"Cyrillic_SOFTSIGN", 0x042c},
	0x06f9:     {"Cyrillic_YERU", 0x042b},
	0x06fa:     {"Cyrillic_ZE", 0x0417},
	0x06fb:     {"Cyrillic_SHA", 0x0428},
	0x06fc:     {"Cyrillic_E", 0x042d},
	0x06fd:     {"Cyrillic_SHCHA", 0x0429},
	0x06fe:     {"Cyrillic_CHE", 0x0427},
	0x06ff:     {"Cyrillic_HARDSIGN", 0x042a},
	0x07c1:     {"Greek_ALPHA", 0x0391},
	0x07c2:     {"Greek_BETA", 0x0392},
	0x07c3:     {"Greek_GAMMA", 0x0393},
	0x07c4:     {"Greek_DELTA", 0x0394},
	0x07c5:     {"Greek_EPSILON", 0x0395},
	0x07c6:     {"Greek_ZETA", 0x0396},
	0x07c7:     {"Greek_ETA", 0x0397},
	0x07c8:     {"Greek_THETA", 0x0398},
	0x07c9:     {"Greek_IOTA", 0x0399},
	0x07ca:     {"Greek_KAPPA", 0x039a},
	0x07cb:     {"Greek_LAMDA", 0x039b},
	0x07cc:     {"Greek_MU", 0x039c},
	0x07cd:     {"Greek_NU", 0x039d},
	0x07ce:     {"Greek_XI", 0x039e},
	0x07cf:     {"Greek_OMICRON", 0x039f},
	0x07d0:     {"Greek_PI", 0x03a0},
	0x07d1:     {"Greek_RHO", 0x03a1},
	0x07d2:     {"Greek_SIGMA", 0x03a3},
	0x07d4:     {"Greek_TAU", 0x03a4},
	0x07d5:     {"Greek_UPSILON", 0x03a5},
	0x07d6:     {"Greek_PHI", 0x03a6},
	0x07d7:     {"Greek_CHI", 0x03a7},
	0x07d8:     {"Greek_PSI", 0x03a8},
	0x07d9:     {"Greek_OMEGA", 0x03a9},
	0x07e1:     {"Greek_alpha", 0x03b1},
	0x07e2:     {"Greek_beta", 0x03b2},
	0x07e3:     {"Greek_gamma", 0x03b3},
	0x07e4:     {"Greek_delta", 0x03b4},
	0x07e5:     {"Greek_epsilon", 0x03b5},
	0x07e6:     {"Greek_zeta", 0x03b6},
	0x07e7:     {"Greek_eta", 0x03b7},
	0x07e8:     {"Greek_theta", 0x03b8},
	0x07e9:     {"Greek_iota", 0x03b9},
	0x07ea:     {"Greek_kappa", 0x03ba},
	0x07eb:     {"Greek_lamda", 0x03bb},
	0x07ec:     {"Greek_mu", 0x03bc},
	0x07ed:     {"Greek_nu", 0x03bd},
	0x07ee:     {"Greek_xi", 0x03be},
	0x07ef:     {"Greek_omicron", 0x03bf},
	0x07f0:     {"Greek_pi", 0x03c0},
	0x07f1:     {"Greek_rho", 0x03c1},
	0x07f2:     {"Greek_sigma", 0x03c3},
	0x07f3:     {"Greek_finalsmallsigma", 0x03c2},
	0x07f4:     {"Greek_tau", 0x03c4},
	0x07f5:     {"Greek_upsilon", 0x03c5},
	0x07f6:     {"Greek_phi", 0x03c6},
	0x07f7:     {"Greek_chi", 0x03c7},
	0x07f8:     {"Greek_psi", 0x03c8},
	0x07f9:     {"Greek_omega", 0x03c9},
	0x0ce0:     {"hebrew_aleph", 0x05d0},
	0x0ce1:     {"hebrew_bet", 0x05d1},
	0x0ce2:     {"hebrew_gimel", 0x05d2},
	0x0ce3:     {"hebrew_dalet", 0x05d3},
	0x0ce4:     {"hebrew_he", 0x05d4},
	0x0ce5:     {"hebrew_waw", 0x05d5},
	0x0ce6:     {"hebrew_zain", 0x05d6},
	0x0ce7:     {"hebrew_chet", 0x05d7},
	0x0ce8:     {"hebrew_tet", 0x05d8},
	0x0ce9:     {"hebrew_yod", 0x05d9},
	0x0cea:     {"hebrew_finalkaph", 0x05da},
	0x0ceb:     {"hebrew_kaph", 0x05db},
	0x0cec:     {"hebrew_lamed", 0x05dc},
	0x0ced:     {"hebrew_finalmem", 0x05dd},
	0x0cee:     {"hebrew_mem", 0x05de},
	0x0cef:     {"hebrew_finalnun", 0x05df},
	0x0cf0:     {"hebrew_nun", 0x05e0},
	0x0cf1:     {"hebrew_samech", 0x05e1},
	0x0cf2:     {"hebrew_ayin", 0x05e2},
	0x0cf3:     {"hebrew_finalpe", 0x05e3},
	0x0cf4:     {"hebrew_pe", 0x05e4},
	0x0cf5:     {"hebrew_finalzade", 0x05e5},
	0x0cf6:     {"hebrew_zade", 0x05e6},
	0x0cf7:     {"hebrew_qoph", 0x05e7},
	0x0cf8:     {"hebrew_resh", 0x05e8},
	0x0cf9:     {"hebrew_shin", 0x05e9},
	0x0cfa:     {"hebrew_taw", 0x05ea},
	0xfe50:     {"dead_grave", 0},
	0xfe51:     {"dead_acute", 0},
	0xfe52:     {"dead_circumflex", 0},
	0xfe53:     {"dead_tilde", 0},
	0xfe54:     {"dead_macron", 0},
	0xfe55:     {"dead_breve", 0},
	0xfe56:     {"dead_abovedot", 0},
	0xfe57:     {"dead_diaeresis", 0},
	0xfe58:     {"dead_abovering", 0},
	0xfe59:     {"dead_doubleacute", 0},
	0xfe5a:     {"dead_caron", 0},
	0xfe5b:     {"dead_cedilla", 0},
	0xfe5c:     {"dead_ogonek", 0},
	0xfe5d:     {"dead_iota", 0},
	0xfe5e:     {"dead_voiced_sound", 0},
	0xfe5f:     {"dead_semivoiced_sound", 0},
	0xfe60:     {"dead_belowdot", 0},
	0xfe61:     {"dead_hook", 0},
	0xfe62:     {"dead_horn", 0},
	0xfe63:     {"dead_stroke", 0},
	0xfe64:     {"dead_abovecomma", 0},
	0xfe65:     {"dead_abovereversedcomma", 0},
	0xfe66:     {"dead_doublegrave", 0},
	0xfe67:     {"dead_belowring", 0},
	0xfe68:     {"dead_belowmacron", 0},
	0xfe69:     {"dead_belowcircumflex", 0},
	0xfe6a:     {"dead_belowtilde", 0},
	0xfe6b:     {"dead_belowbreve", 0},
	0xfe6c:     {"dead_belowdiaeresis", 0},
	0xfe6d:     {"dead_invertedbreve", 0},
	0xfe6e:     {"dead_belowcomma", 0},
	0xfe6f:     {"dead_currency", 0},
	0xfe03:     {"ISO_Level3_Shift", 0},
	0xfe20:     {"ISO_Left_Tab", 0},
	0xff7e:     {"ISO_Group_Shift", 0},
	0x1008ff02: {"XF86MonBrightnessUp", 0},
	0x1008ff03: {"XF86MonBrightnessDown", 0},
	0x1008ff11: {"XF86AudioLowerVolume", 0},
	0x1008ff12: {"XF86AudioMute", 0},
	0x1008ff13: {"XF86AudioRaiseVolume", 0},
	0x1008ff14: {"XF86AudioPlay", 0},
	0x1008ff15: {"XF86AudioStop", 0},
	0x1008ff16: {"XF86AudioPrev", 0},
	0x1008ff17: {"XF86AudioNext", 0},
	0x1008ff19: {"XF86Mail", 0},
	0x1008ff1b: {"XF86Search", 0},
	0x1008ff1d: {"XF86Calculator", 0},
	0x1008ff26: {"XF86Back", 0},
	0x1008ff27: {"XF86Forward", 0},
	0x1008ff29: {"XF86Refresh", 0},
	0x1008ff2a: {"XF86PowerOff", 0},
	0x1008ff2b: {"XF86WakeUp", 0},
	0x1008ff2e: {"XF86WWW", 0},
	0x1008ff2f: {"XF86Sleep", 0},
	0x1008ff31: {"XF86AudioPause", 0},
	0x1008ff32: {"XF86AudioMedia", 0},
	0x1008ff56: {"XF86Close", 0},
	0x1008ff57: {"XF86Copy", 0},
	0x1008ff58: {"XF86Cut", 0},
	0x1008ff6b: {"XF86Open", 0},
	0x1008ff6d: {"XF86Paste", 0},
	0x1008ff72: {"XF86Reply", 0},
	0x1008ff73: {"XF86Reload", 0},
	0x1008ff77: {"XF86Save", 0},
	0x1008ff7b: {"XF86Send", 0},
}

// -- keysym names --

var keysymNames = map[xproto.Keysym]string{
	0xff08: "BackSpace",
	0xff09: "Tab",
	0xff0a: "Linefeed",
	0xff0b: "Clear",
	0xff0d: "Return",
	0xff13: "Pause",
	0xff14: "Scroll_Lock",
	0xff15: "Sys_Req",
	0xff1b: "Escape",
	0xff50: "Home",
	0xff51: "Left",
	0xff52: "Up",
	0xff53: "Right",
	0xff54: "Down",
	0xff55: "Prior",
	0xff56: "Next",
	0xff57: "End",
	0xff58: "Begin",
	0xff60: "Select",
	0xff61: "Print",
	0xff62: "Execute",
	0xff63: "Insert",
	0xff65: "Undo",
	0xff66: "Redo",
	0xff67: "Menu",
	0xff68: "Find",
	0xff69: "Cancel",
	0xff6a: "Help",
	0xff6b: "Break",
	0xfe03: "ISO_Level3_Shift",
	0xfe20: "ISO_Left_Tab",
	0xff7e: "ISO_Group_Shift",
	0xff7f: "Num_Lock",
	0xff80: "KP_Space",
	0xff89: "KP_Tab",
	0xff8d: "KP_Enter",
	0xffaa: "KP_Multiply",
	0xffab: "KP_Add",
	0xffac: "KP_Separator",
	0xffad: "KP_Subtract",
	0xffae: "KP_Decimal",
	0xffaf: "KP_Divide",
	0xff95: "KP_Home",
	0xff96: "KP_Left",
	0xff97: "KP_Up",
	0xff98: "KP_Right",
	0xff99: "KP_Down",
	0xff9a: "KP_Prior",
	0xff9b: "KP_Next",
	0xff9c: "KP_End",
	0xff9d: "KP_Begin",
	0xff9e: "KP_Insert",
	0xff9f: "KP_Delete",
	0xffb0: "KP_0",
	0xffb1: "KP_1",
	0xffb2: "KP_2",
	0xffb3: "KP_3",
	0xffb4: "KP_4",
	0xffb5: "KP_5",
	0xffb6: "KP_6",
	0xffb7: "KP_7",
	0xffb8: "KP_8",
	0xffb9: "KP_9",
	0xffbd: "KP_Equal",
	0xffff: "Delete",
	0xffe1: "Shift_L",
	0xffe2: "Shift_R",
	0xffe3: "Control_L",
	0xffe4: "Control_R",
	0xffe5: "Caps_Lock",
	0xffe6: "Shift_Lock",
	0xffe7: "Meta_L",
	0xffe8: "Meta_R",
	0xffe9: "Alt_L",
	0xffea: "Alt_R",
	0xffeb: "Super_L",
	0xffec: "Super_R",
	0xffed: "Hyper_L",
	0xffee: "Hyper_R",
}

var asciiKeysymNames = map[xproto.Keysym]string{
	' ': "space", '!': "exclam", '"': "quotedbl", '#': "numbersign",
	'$': "dollar", '%': "percent", '&': "ampersand", '\'': "apostrophe",
	'(': "parenleft", ')': "parenright", '*': "asterisk", '+': "plus",
	',': "comma", '-': "minus", '.': "period", '/': "slash",
	':': "colon", ';': "semicolon", '<': "less", '=': "equal",
	'>': "greater", '?': "question", '@': "at", '[': "bracketleft",
	'\\': "backslash", ']': "bracketright", '^': "asciicircum",
	'_': "underscore", '`': "grave", '{': "braceleft", '|': "bar",
	'}': "braceright", '~': "asciitilde",
}

// keysymName is XKeysymToString for the core keysyms the kit uses.
func keysymName(ks xproto.Keysym) string {
	if name, ok := keysymNames[ks]; ok {
		return name
	}
	if key, ok := legacyKeysyms[ks]; ok {
		return key.name
	}
	if ks >= 0xffbe && ks <= 0xffe0 {
		return "F" + strconv.Itoa(int(ks-0xffbe)+1)
	}
	if name, ok := asciiKeysymNames[ks]; ok {
		return name
	}
	if name, ok := xKeysymNames[ks]; ok { // XKeysymToString's database
		return name
	}
	if (ks >= '0' && ks <= '9') || (ks >= 'a' && ks <= 'z') || (ks >= 'A' && ks <= 'Z') {
		return string(rune(ks))
	}
	if ks >= 0x20 && ks <= 0x7e {
		return string(rune(ks))
	}
	if ks >= 0xa0 && ks <= 0xff {
		return string(rune(ks))
	}
	if ks&0xff000000 == 0x01000000 { // X's unnamed Unicode keysyms
		return fmt.Sprintf("U%04X", ks&0x00ffffff)
	}
	return ""
}

func keysymRune(ks xproto.Keysym) rune {
	if key, ok := legacyKeysyms[ks]; ok && key.r != 0 {
		return key.r
	}
	if r, ok := keysymUnicode[ks]; ok {
		return r
	}
	switch ks {
	case 0xff08: // BackSpace
		return '\b'
	case 0xff09:
		return '\t'
	case 0xff0d, 0xff8d: // Return, KP_Enter
		return '\r'
	case 0xff80:
		return ' '
	case 0xffaa:
		return '*'
	case 0xffab:
		return '+'
	case 0xffac:
		return ','
	case 0xffad:
		return '-'
	case 0xffae:
		return '.'
	case 0xffaf:
		return '/'
	case 0xffbd:
		return '='
	}
	switch {
	case ks >= 0x20 && ks <= 0x7e, ks >= 0xa0 && ks <= 0xff:
		return rune(ks)
	case ks >= 0xffb0 && ks <= 0xffb9: // keypad digits
		return rune('0' + (ks - 0xffb0))
	case ks&0xff000000 == 0x01000000:
		return rune(ks & 0x00ffffff)
	}
	return -1
}

// keysymText is XLookupString's text: printable characters only, no Ctrl.
func keysymText(ks xproto.Keysym, mods int) string {
	if mods&kit.Ctrl != 0 {
		return ""
	}
	r := keysymRune(ks)
	if r < 0x20 || r == 0x7f {
		return ""
	}
	return string(r)
}
