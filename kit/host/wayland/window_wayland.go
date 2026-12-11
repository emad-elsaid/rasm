//go:build linux && !js

// Native Wayland window host; port of upstream kit_window_wayland.c.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/rajveermalviya/go-wayland/wayland/cursor"
	"github.com/rajveermalviya/go-wayland/wayland/stable/viewporter"
	xdg "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"
	fractionalscale "github.com/rajveermalviya/go-wayland/wayland/staging/fraction-sclae-v1"
	gestures "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-gestures-v1"
	primary "github.com/rajveermalviya/go-wayland/wayland/unstable/primary-selection-v1"
	textinput "github.com/rajveermalviya/go-wayland/wayland/unstable/text-input-v3"
	decoration "github.com/rajveermalviya/go-wayland/wayland/unstable/xdg-decoration-v1"
	"github.com/unxed/xkb-go"
	"golang.org/x/sys/unix"
)

const (
	maxTimers   = 16
	maxRects    = 32
	maxOutputs  = 8
	maxContacts = 10 // BK_MAX_TOUCH
)

// Buf is one wl_shm buffer and its mapping (Buf in the C).
type Buf struct {
	buffer *wl.Buffer
	data   []byte
	size   int
	w, h   int
	busy   bool
	valid  bool
}

// windowTimer is the C's Timer: id > 0 user, negative host timers.
type windowTimer struct {
	id  int
	due time.Time
	fn  func()
}

// Output is a wl_output and what the registry learned (Output in the C).
type Output struct {
	output *wl.Output
	scale  int
	w, h   int
}

// Contact is a wl_touch contact that is down (Contact in the C).
type Contact struct {
	win *Window
	id  int32
	x   float64
	y   float64
}

// Window is BKWindow: one wl_surface toplevel and its frame state.
type Window struct {
	host  *hostState
	ctx   *kit.Context
	prev  kit.Host
	title string

	surface    *wl.Surface
	xdgSurface *xdg.Surface
	toplevel   *xdg.Toplevel
	decoration *decoration.ToplevelDecoration
	layerSurf  *layerSurface
	layer      int // -1: toplevel, 0 background .. 3 overlay
	layerOn    bool
	keyboard   int
	anchor     int
	exclusive  int
	frac       *fractionalscale.FractionalScale
	viewport   *viewporter.Viewport
	frameCB    *wl.Callback
	bufs       [2]Buf

	open       bool
	configured bool
	hidden     bool
	frameless  bool
	maximized  bool

	bscale   int
	uiScale  float32
	rscale   float32
	fracUsed bool
	lw, lh   int
	w, h     int
	designW  int
	designH  int
	vpW, vpH int

	full          bool
	renderPending bool
	wantFrame     bool
	frameVsync    bool
	holdUntil     time.Time
	frameStart    time.Time
	frames        int
	cursor        int
	gpu           bool
	gpuAPI        string
	gpuForced     bool
	gpuErr        error
	vkBack        gpuFrameSource
	vkFrame       []uint32
	lastBuf       int

	lastN     int
	lastRects [maxRects][4]int
	lastFull  bool

	timers        [maxTimers]windowTimer
	nextTimer     int
	nextHostTimer int

	raster *gpu.Raster
	cb     kit.WindowCallbacks

	onDrag func(DragEvent)

	mu       sync.Mutex
	renderMu sync.Mutex
}

// hostState is the C's process-wide g plus g_windows.
type hostState struct {
	display           *wl.Display
	registry          *wl.Registry
	compositor        *wl.Compositor
	compositorVersion uint32
	shm               *wl.Shm
	wmBase            *xdg.WmBase
	layerShell        *layerShell
	decorationManager *decoration.DecorationManager
	viewporter        *viewporter.Viewporter
	fractionalManager *fractionalscale.FractionalScaleManager

	seat     *wl.Seat
	pointer  *pointerProxy
	keyboard *keyboardProxy
	touch    *touchProxy
	contacts [maxContacts]Contact

	gestures   *gestures.PointerGestures
	pinch      *gestures.PointerGesturePinch
	pinchScale float64

	dataManager  *wl.DataDeviceManager
	dataDevice   *dataDevice
	offer        *wl.DataOffer
	pendingOffer *wl.DataOffer
	offerMime    string
	source       *wl.DataSource

	offers     map[uint32]*wl.DataOffer
	offerMimes map[uint32][]string
	pendingFD  int

	dragSource *wl.DataSource
	dragWin    *Window
	drag       *dragState
	dragMu     sync.Mutex
	dragText   string
	dragURIs   []string

	textInputManager *textinput.TextInputManager
	textInput        *textInputDriver

	primaryManager *primary.PrimarySelectionDeviceManager
	primaryDevice  *primaryDevice
	primaryOffers  map[uint32]*primaryOffer
	primaryOffer   *primaryOffer
	primaryPending *primaryOffer
	primaryMime    string
	primarySource  *primary.PrimarySelectionSource
	primaryText    string

	outputs  [maxOutputs]Output
	noutputs int

	cursorTheme        *cursor.Theme
	cursorSurface      *wl.Surface
	cursorScale        int
	cursorShapeManager *cursorShapeManager
	cursorShapeDev     *cursorShapeDevice

	serial        uint32
	serialMu      sync.Mutex
	pointerSerial uint32
	pointerWin    *Window
	keyboardWin   *Window
	px, py        float64
	buttons       int

	xkbContext  *xkb.Context
	keymap      *xkb.Keymap
	xkbState    *xkb.State
	repeatRate  int
	repeatDelay int
	repeatKey   uint32
	repeatDue   time.Time

	windows []*Window

	initMu        sync.Mutex
	turnMu        sync.Mutex
	loopMu        sync.Mutex
	errMu         sync.Mutex
	opened        bool
	openErr       error
	readerStarted bool
	syncMode      bool
	readerDone    chan struct{}
	queue         chan func()
	wake          chan struct{}
	running       bool
	runningDone   chan struct{}
	quit          bool
	keepAlive     bool
	stop          func() bool
	wakeCB        func()

	clipMu   sync.Mutex
	clipText string

	openCount int
}

var g hostState

// setErr records the first protocol/transport error.
func (h *hostState) setErr(err error) {
	if err == nil {
		return
	}
	h.errMu.Lock()
	if h.openErr == nil {
		h.openErr = err
	}
	h.errMu.Unlock()
}

// err returns the recorded protocol/transport error.
func (h *hostState) err() error {
	h.errMu.Lock()
	defer h.errMu.Unlock()
	return h.openErr
}

// debugLog reports protocol setup when BUI_WAYLAND_DEBUG is set.
func debugLog(format string, args ...any) {
	if os.Getenv("BUI_WAYLAND_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "bui wayland: "+format+"\n", args...)
	}
}

// init installs the Wayland host's display probe.
func init() {
	kit.SetWindowSupported(Supported)
}

// Supported is BK_window_supported: the display connects and has a toplevel.
func Supported() bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	g.initMu.Lock()
	defer g.initMu.Unlock()
	if g.opened {
		return g.err() == nil
	}
	return g.openDisplay()
}

// refreshMs is refresh_ms.
func refreshMs() float64 { return 1000.0 / 60.0 }

// findWindow is find_window.
func (h *hostState) findWindow(s *wl.Surface) *Window {
	if s == nil {
		return nil
	}
	h.initMu.Lock()
	defer h.initMu.Unlock()
	for _, w := range h.windows {
		w.mu.Lock()
		match := w.surface == s
		w.mu.Unlock()
		if match {
			return w
		}
	}
	return nil
}

// post runs a protocol callback on the loop, or inline while setting up.
func (h *hostState) post(f func()) {
	if h.syncMode {
		f()
		return
	}
	select {
	case h.queue <- f:
	default:
		// the loop is behind: block the reader so no event is dropped
		h.queue <- f
	}
	h.signal()
}

func (h *hostState) signal() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

// -- shm buffers --

func (h *hostState) bufferRelease(win *Window, b *wl.Buffer) {
	h.post(func() {
		for i := range win.bufs {
			if win.bufs[i].buffer == b {
				win.bufs[i].busy = false
			}
		}
		win.mu.Lock()
		win.renderPending = true // a render that waited for a free buffer
		win.mu.Unlock()
	})
}

func (b *Buf) destroy() {
	if b.buffer != nil {
		_ = b.buffer.Destroy()
	}
	if b.data != nil {
		_ = unix.Munmap(b.data)
	}
	*b = Buf{}
}

func (h *hostState) bufCreate(win *Window, b *Buf, w, hgt int) bool {
	stride := w * 4
	size := stride * hgt
	fd, err := unix.MemfdCreate("bui-shm", unix.MFD_CLOEXEC)
	if err != nil {
		return false
	}
	ok := false
	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()
	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		return false
	}
	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return false
	}
	pool, err := h.shm.CreatePool(fd, int32(size))
	if err != nil {
		_ = unix.Munmap(data)
		return false
	}
	// ARGB8888 is premultiplied: the raster's frame when it keeps alpha
	format := uint32(wl.ShmFormatXrgb8888)
	if win.raster.Alpha() {
		format = uint32(wl.ShmFormatArgb8888)
	}
	// CreateBuffer(offset, width, height, stride, format)
	buf, err := pool.CreateBuffer(0, int32(w), int32(hgt), int32(stride), format)
	_ = pool.Destroy()
	_ = unix.Close(fd)
	ok = true
	if err != nil {
		_ = unix.Munmap(data)
		return false
	}
	buf.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, buf) })
	b.buffer = buf
	b.data = data
	b.size = size
	b.w = w
	b.h = hgt
	b.busy = false
	b.valid = false
	return true
}

// bufAcquire is buf_acquire: a buffer of the size the compositor is not holding.
func (h *hostState) bufAcquire(win *Window, w, hgt int) *Buf {
	for i := range win.bufs { // a new size drops the old buffers
		b := &win.bufs[i]
		if b.buffer != nil && (b.w != w || b.h != hgt) {
			b.destroy()
		}
	}
	for i := range win.bufs {
		b := &win.bufs[i]
		if b.buffer == nil && !h.bufCreate(win, b, w, hgt) {
			continue
		}
		if !b.busy {
			return b
		}
	}
	return nil
}

func memcpyRect(dst []byte, dstW, dstH int, src []uint32, srcW int, r [4]int) {
	for y := r[1]; y < r[1]+r[3]; y++ {
		if y < 0 || y >= dstH {
			continue
		}
		n := r[2] * 4
		off := y*dstW*4 + r[0]*4
		if r[0] < 0 || off < 0 || off+n > len(dst) {
			continue
		}
		srcOff := y*srcW + r[0]
		if srcOff < 0 || srcOff+r[2] > len(src) {
			continue
		}
		row := unsafe.Slice((*byte)(unsafe.Pointer(&src[srcOff])), n)
		copy(dst[off:off+n], row)
	}
}

// blitDamage copies all or the two frames' damage into b; true means a full copy.
func blitDamage(b *Buf, px []uint32, w, hgt int, rects [][4]int, all, valid bool,
	lastRects [][4]int, lastN int, lastFull bool) bool {
	damagedAll := all || len(rects) > maxRects
	if !damagedAll && len(rects) == 1 {
		// one rect over the whole frame is a full copy (the sink path)
		r := rects[0]
		damagedAll = r[0] <= 0 && r[1] <= 0 && r[2] >= w && r[3] >= hgt
	}
	if damagedAll || !valid || lastFull {
		if len(b.data) >= w*hgt*4 && len(px) >= w*hgt {
			src := unsafe.Slice((*byte)(unsafe.Pointer(&px[0])), w*hgt*4)
			copy(b.data, src)
		}
		return true
	}
	for i := 0; i < lastN; i++ {
		memcpyRect(b.data, w, hgt, px, w, lastRects[i])
	}
	for i := 0; i < len(rects); i++ {
		memcpyRect(b.data, w, hgt, px, w, rects[i])
	}
	return false
}

// present is present: copy damage (or all) into b and commit it.
func (h *hostState) present(win *Window, b *Buf, all bool) {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()
	w := win.raster.Width()
	hgt := win.raster.Height()
	px := win.raster.Pixels()
	back := win.vulkan()
	if back != nil {
		// the sink drew into the Vulkan target: read it back for the same
		// damage copy the software raster uses
		frame, err := win.readFrame(back, w, hgt)
		if err != nil {
			win.detachVulkanLocked()
			win.gpuFailed(err)
			return // the next frame repaints in software
		}
		px = frame
	}
	var rects [][4]int
	if !all {
		rects = win.raster.Damage()
	}
	damagedAll := blitDamage(b, px, w, hgt, rects, all, b.valid, win.lastRects[:], win.lastN, win.lastFull)
	n := len(rects)
	// the surface changed only where this frame's raster did
	if damagedAll {
		_ = win.surface.DamageBuffer(0, 0, int32(w), int32(hgt))
	}
	for i := 0; !damagedAll && i < n; i++ {
		r := rects[i]
		_ = win.surface.DamageBuffer(int32(r[0]), int32(r[1]), int32(r[2]), int32(r[3]))
	}
	// the frame's own damage, not the copy
	win.lastFull = damagedAll
	win.lastN = 0
	if !damagedAll {
		win.lastN = min(n, maxRects)
		for i := 0; i < win.lastN; i++ {
			win.lastRects[i] = rects[i]
		}
	}
	b.valid = true
	b.busy = true
	win.mu.Lock()
	win.lastBuf = 0
	if &win.bufs[1] == b {
		win.lastBuf = 1
	}
	win.mu.Unlock()
	cb, err := win.surface.Frame()
	if err == nil {
		win.frameCB = cb
		cb.SetDoneHandler(func(wl.CallbackDoneEvent) {
			h.post(func() { h.frameDone(win, cb) })
		})
	}
	win.mu.Lock()
	bscale, fracUsed := win.bscale, win.fracUsed
	win.mu.Unlock()
	if fracUsed {
		_ = win.surface.SetBufferScale(1)
	} else {
		_ = win.surface.SetBufferScale(int32(bscale))
	}
	_ = win.surface.Attach(b.buffer, 0, 0)
	_ = win.surface.Commit()
}

// presentRaster presents the window's current raster damage, acquiring a buffer.
func (h *hostState) presentRaster(win *Window, all bool) {
	win.mu.Lock()
	open, configured := win.open, win.configured
	win.mu.Unlock()
	if !open || !configured {
		return
	}
	rw, rh := win.raster.Width(), win.raster.Height()
	b := h.bufAcquire(win, max(1, rw), max(1, rh))
	if b == nil {
		win.mu.Lock()
		win.renderPending = true
		win.mu.Unlock()
		return
	}
	h.present(win, b, all)
}

// frameDone is frame_done.
func (h *hostState) frameDone(win *Window, cb *wl.Callback) {
	if win.frameCB != cb {
		return // closed or destroyed before the callback ran
	}
	win.frameCB = nil
	_ = cb.Destroy()
	win.mu.Lock()
	win.renderPending = win.ctx.Animating() || win.renderPending
	win.mu.Unlock()
}

// doRender is do_render.
func (h *hostState) doRender(win *Window) {
	win.mu.Lock()
	w, hgt := max(1, win.w), max(1, win.h)
	full := win.full
	win.mu.Unlock()
	b := h.bufAcquire(win, w, hgt)
	if b == nil {
		return // both buffers are with the compositor
	}
	win.syncVulkan()
	win.renderMu.Lock()
	resized := win.raster.Width() != w || win.raster.Height() != hgt
	full = full || resized
	win.renderMu.Unlock()
	if win.vulkan() != nil {
		// the Vulkan target is cleared and redrawn per frame: a partial
		// stream would drop the untouched regions, so present full frames
		full = true
	}
	win.mu.Lock()
	win.full = false
	win.mu.Unlock()
	regions := win.ctx.Render(win.raster, w, hgt, full)
	if regions != 0 || full {
		h.present(win, b, full)
		win.mu.Lock()
		win.frames++
		win.mu.Unlock()
	}
}

// renderWindow is render_window.
func (h *hostState) renderWindow(win *Window) {
	win.mu.Lock()
	if !win.open {
		win.mu.Unlock()
		return
	}
	wantFrame := win.wantFrame && win.cb.OnFrame != nil
	if wantFrame {
		win.wantFrame = false
		win.frameStart = time.Now()
	}
	win.renderPending = false
	cb := win.cb
	win.mu.Unlock()
	if wantFrame && cb.OnFrame != nil {
		cb.OnFrame(cb.Data, win)
	}
	win.mu.Lock()
	if !win.open { // the frame callback can close the window
		win.mu.Unlock()
		return
	}
	win.mu.Unlock()
	h.doRender(win)
	// the draw recorded the caret: the IME follows it
	h.imeSync(win)
	win.mu.Lock()
	if win.wantFrame { // the frame callback asked for the next frame
		win.renderPending = true
	}
	win.mu.Unlock()
	if win.ctx.Animating() {
		win.mu.Lock()
		win.renderPending = true // paced by the frame callback
		win.mu.Unlock()
	}
	win.mu.Lock()
	if win.renderPending && win.frameCB == nil {
		win.holdUntil = time.Now().Add(time.Duration(refreshMs()) * time.Millisecond) // nothing was presented: do not spin
	}
	win.mu.Unlock()
}

// applyScale is apply_scale for the output's integer buffer scale.
func (w *Window) applyScale(bscale int) {
	env := os.Getenv("BUI_UI_SCALE")
	if bscale < 1 {
		bscale = 1
	}
	w.mu.Lock()
	w.fracUsed = false
	w.bscale = bscale
	w.rscale = float32(bscale)
	w.uiScale = float32(bscale)
	if env != "" {
		if v, err := strconv.ParseFloat(env, 32); err == nil {
			w.uiScale = float32(v)
		}
	}
	kit.SetScale(w.uiScale)
	if !w.configured && w.designW > 0 {
		w.lw = max(1, int(float32(w.designW)*w.uiScale/float32(w.bscale)))
		w.lh = max(1, int(float32(w.designH)*w.uiScale/float32(w.bscale)))
	}
	w.w = max(1, int(math.Round(float64(w.lw)*float64(w.rscale))))
	w.h = max(1, int(math.Round(float64(w.lh)*float64(w.rscale))))
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.applyViewport()
}

// applyFractional is the fractional-scale path: raster pixels, logical destination.
func (w *Window) applyFractional(scale float32) {
	if !w.IsOpen() {
		return
	}
	env := os.Getenv("BUI_UI_SCALE")
	if scale < 1 {
		scale = 1
	}
	w.mu.Lock()
	w.fracUsed = true
	w.rscale = scale
	w.uiScale = scale
	if env != "" {
		if v, err := strconv.ParseFloat(env, 32); err == nil {
			w.uiScale = float32(v)
		}
	}
	kit.SetScale(w.uiScale)
	if !w.configured && w.designW > 0 {
		w.lw = max(1, int(float32(w.designW)*w.uiScale/scale))
		w.lh = max(1, int(float32(w.designH)*w.uiScale/scale))
	}
	w.w = max(1, int(math.Round(float64(w.lw)*float64(scale))))
	w.h = max(1, int(math.Round(float64(w.lh)*float64(scale))))
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.applyViewport()
}

// applyViewport pushes the logical size and scale to the surface.
func (w *Window) applyViewport() {
	w.mu.Lock()
	fracUsed, lw, lh := w.fracUsed, w.lw, w.lh
	xs := w.xdgSurface
	w.vpW, w.vpH = -1, -1
	if fracUsed {
		w.vpW, w.vpH = lw, lh
	}
	w.mu.Unlock()
	if xs != nil {
		_ = xs.SetWindowGeometry(0, 0, int32(lw), int32(lh))
	}
	if w.viewport == nil || w.surface == nil {
		return
	}
	if fracUsed {
		_ = w.surface.SetBufferScale(1)
		_ = w.viewport.SetDestination(int32(lw), int32(lh))
	} else {
		_ = w.viewport.SetDestination(-1, -1) // unset: the buffer's own size
	}
}

// -- host callbacks --

func (w *Window) Request() {
	w.mu.Lock()
	if w.open {
		w.renderPending = true
	}
	w.mu.Unlock()
	w.host.signal()
}

func (w *Window) SetCursor(c int) {
	w.mu.Lock()
	w.cursor = c
	w.mu.Unlock()
	w.host.applyCursor(w)
}

// Warp is host_warp: Wayland has no pointer warping for ordinary clients.
func (w *Window) Warp(int, int) {}

func (w *Window) ClipGet() (string, bool) { return w.host.clipboardGet() }

func (w *Window) ClipSet(text string) { w.host.clipboardSet(text) }

func (w *Window) Data() any { return w }

func (w *Window) CanSchedule() bool { return true }

// After is host_schedule for the Go Host contract: f runs on the loop.
func (w *Window) After(ms int, f func()) kit.Timer {
	if f == nil {
		return nil
	}
	w.mu.Lock()
	idx := w.freeTimer()
	if idx < 0 {
		w.mu.Unlock()
		return nil
	}
	w.nextHostTimer--
	key := w.nextHostTimer
	w.timers[idx] = windowTimer{id: key, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond), fn: f}
	w.mu.Unlock()
	w.host.signal()
	return timerHandle{w: w, key: key}
}

type timerHandle struct {
	w   *Window
	key int
}

func (t timerHandle) Stop() {
	t.w.mu.Lock()
	for i := range t.w.timers {
		if t.w.timers[i].id == t.key {
			t.w.timers[i] = windowTimer{}
		}
	}
	t.w.mu.Unlock()
}

// freeTimer returns a free slot (-1: none). Caller holds mu.
func (w *Window) freeTimer() int {
	for i := range w.timers {
		if w.timers[i].id == 0 {
			return i
		}
	}
	return -1
}

// -- xdg-shell --

// roleDestroy is role_destroy.
func (w *Window) roleDestroy() {
	if w.frameCB != nil {
		_ = w.frameCB.Destroy()
		w.frameCB = nil
	}
	if w.decoration != nil {
		_ = w.decoration.Destroy()
		w.decoration = nil
	}
	if w.toplevel != nil {
		_ = w.toplevel.Destroy()
		w.toplevel = nil
	}
	if w.layerSurf != nil {
		w.layerSurf.destroy()
		w.layerSurf = nil
	}
	if w.xdgSurface != nil {
		_ = w.xdgSurface.Destroy()
		w.xdgSurface = nil
	}
	w.mu.Lock()
	w.configured = false
	w.mu.Unlock()
}

// surfaceExtensionsDestroy drops the surface-bound protocol objects.
func (w *Window) surfaceExtensionsDestroy() {
	if w.frameCB != nil {
		_ = w.frameCB.Destroy()
		w.frameCB = nil
	}
	if w.frac != nil {
		_ = w.frac.Destroy()
		w.frac = nil
	}
	if w.viewport != nil {
		_ = w.viewport.Destroy()
		w.viewport = nil
	}
}

// closeWindow is close_window.
func (h *hostState) closeWindow(win *Window) {
	win.mu.Lock()
	if !win.open {
		win.mu.Unlock()
		return
	}
	win.open = false
	win.mu.Unlock()
	win.teardownVulkan()
	if h.drag != nil && h.drag.win == win {
		h.finishDragOffer(h.drag.offer)
		h.drag = nil
	}
	if src, dw := h.dragOrigin(); src != nil && dw == win {
		h.clearDragSource(src)
		if src.Context() != nil {
			_ = src.Destroy()
		}
	}
	if h.pointerWin == win {
		h.pointerWin = nil
	}
	if h.keyboardWin == win {
		h.keyboardWin = nil
		h.repeatKey = 0
	}
	if h.textInput != nil {
		h.textInput.close(win)
	}
	h.contactsCancel(win)
	win.roleDestroy()
	win.surfaceExtensionsDestroy()
	win.mu.Lock()
	surface := win.surface
	win.surface = nil
	win.mu.Unlock()
	if surface != nil {
		_ = surface.Destroy()
	}
	win.bufs[0].destroy()
	win.bufs[1].destroy()
	h.initMu.Lock()
	h.openCount--
	h.initMu.Unlock()
	h.signal()
}

func (h *hostState) closeRequested(win *Window) {
	win.mu.Lock()
	cb := win.cb
	win.mu.Unlock()
	if cb.OnClose == nil || cb.OnClose(cb.Data, win) {
		h.closeWindow(win)
	}
}

// surfaceCreate is surface_create.
func (h *hostState) surfaceCreate(win *Window) bool {
	surface, err := h.compositor.CreateSurface()
	if err != nil {
		return false
	}
	win.mu.Lock()
	win.surface = surface
	win.mu.Unlock()
	surface.SetEnterHandler(func(e wl.SurfaceEnterEvent) {
		h.post(func() { h.surfaceEnter(win, e.Output) })
	})
	surface.SetLeaveHandler(func(wl.SurfaceLeaveEvent) {})
	if h.viewporter != nil {
		if vp, err := h.viewporter.GetViewport(surface); err == nil {
			win.mu.Lock()
			win.viewport = vp
			win.mu.Unlock()
		}
	}
	if h.fractionalManager != nil && win.viewport != nil {
		if fs, err := h.fractionalManager.GetFractionalScale(surface); err == nil {
			win.mu.Lock()
			win.frac = fs
			win.mu.Unlock()
			fs.SetPreferredScaleHandler(func(e fractionalscale.FractionalScalePreferredScaleEvent) {
				h.post(func() {
					win.applyFractional(float32(e.Scale) / 120)
				})
			})
		}
	}
	return true
}

func (h *hostState) surfaceEnter(win *Window, o *wl.Output) {
	win.mu.Lock()
	fracUsed, open := win.fracUsed, win.open
	win.mu.Unlock()
	if !open {
		return
	}
	if fracUsed {
		return // the fractional scale says it
	}
	for i := 0; i < h.noutputs; i++ {
		if h.outputs[i].output == o {
			win.mu.Lock()
			bscale := win.bscale
			win.mu.Unlock()
			if h.outputs[i].scale != bscale {
				win.applyScale(h.outputs[i].scale)
			}
		}
	}
}

// configureSize is configure_size: a configure's size in logical units.
func (w *Window) configureSize(cw, ch int32) {
	if cw > 0 && ch > 0 {
		w.mu.Lock()
		if int(cw) != w.lw || int(ch) != w.lh {
			w.lw, w.lh = int(cw), int(ch)
			scale := float64(w.rscale)
			if scale <= 0 {
				scale = 1
			}
			w.w = max(1, int(math.Round(float64(w.lw)*scale)))
			w.h = max(1, int(math.Round(float64(w.lh)*scale)))
			w.renderPending = true
		}
		w.mu.Unlock()
		// the scale or the destination may have changed even when the size did not
		w.applyViewport()
	}
}

func (h *hostState) roleCreate(win *Window) {
	appID := os.Getenv("BUI_APP_ID")
	if appID == "" {
		appID = "bui"
	}
	win.mu.Lock()
	surface, title := win.surface, win.title
	win.mu.Unlock()
	if surface == nil {
		return
	}
	win.mu.Lock()
	layer, layerOn, keyboard := win.layer, win.layerOn, win.keyboard
	win.mu.Unlock()
	if layerOn && layer >= 0 && h.layerShell != nil {
		ls, err := h.layerShell.getLayerSurface(win, surface, uint32(layer), appID)
		if err == nil {
			win.mu.Lock()
			win.layerSurf = ls
			win.mu.Unlock()
			_ = ls.setKeyboardInteractivity(uint32(keyboard))
			win.layerPlace()
			return
		}
		debugLog("layer surface: %v", err)
	}
	xs, err := h.wmBase.GetXdgSurface(surface)
	if err != nil {
		return
	}
	win.mu.Lock()
	win.xdgSurface = xs
	win.mu.Unlock()
	xs.SetConfigureHandler(func(e xdg.SurfaceConfigureEvent) {
		h.post(func() {
			win.mu.Lock()
			current := win.open && win.xdgSurface == xs
			win.mu.Unlock()
			if !current {
				return // the role went before the configure arrived
			}
			_ = xs.AckConfigure(e.Serial)
			win.mu.Lock()
			win.configured = true
			win.renderPending = true
			win.mu.Unlock()
		})
	})
	tl, err := xs.GetToplevel()
	if err != nil {
		return
	}
	win.mu.Lock()
	win.toplevel = tl
	win.mu.Unlock()
	tl.SetConfigureHandler(func(e xdg.ToplevelConfigureEvent) {
		h.post(func() { h.toplevelConfigure(win, e) })
	})
	tl.SetCloseHandler(func(xdg.ToplevelCloseEvent) {
		h.post(func() { h.closeRequested(win) })
	})
	_ = writeString(tl, 3, appID, -1) // set_app_id
	_ = writeString(tl, 2, title, -1) // set_title
	if h.decorationManager != nil {   // title bar and borders from the compositor
		if dec, err := h.decorationManager.GetToplevelDecoration(tl); err == nil {
			win.mu.Lock()
			win.decoration = dec
			win.mu.Unlock()
			win.setFrame()
		}
	}
}

func (h *hostState) toplevelConfigure(win *Window, e xdg.ToplevelConfigureEvent) {
	win.mu.Lock()
	win.maximized = false
	win.mu.Unlock()
	for i := 0; i+4 <= len(e.States); i += 4 {
		state := xdg.ToplevelState(binary.LittleEndian.Uint32(e.States[i:]))
		if state == xdg.ToplevelStateMaximized {
			win.mu.Lock()
			win.maximized = true
			win.mu.Unlock()
		}
	}
	win.configureSize(e.Width, e.Height)
}

// setFrame is set_frame: server-side decorations, client-side for "override".
func (w *Window) setFrame() {
	win := w
	win.mu.Lock()
	dec, frameless := win.decoration, win.frameless
	win.mu.Unlock()
	if dec == nil {
		return
	}
	mode := decoration.ToplevelDecorationModeServerSide
	if frameless {
		mode = decoration.ToplevelDecorationModeClientSide
	}
	_ = dec.SetMode(uint32(mode))
}

// setHidden is set_hidden: unmap or map again with a new role.
func (h *hostState) setHidden(win *Window, hidden bool) {
	win.mu.Lock()
	if win.hidden == hidden {
		win.mu.Unlock()
		return
	}
	win.hidden = hidden
	surface := win.surface
	win.mu.Unlock()
	if hidden {
		if surface != nil {
			_ = surface.Attach(nil, 0, 0)
			_ = surface.Commit()
		}
		win.roleDestroy()
		return
	}
	h.roleCreate(win)
	if surface == nil {
		return
	}
	_ = surface.Commit()
	h.waitConfigure(win)
	win.mu.Lock()
	win.full = true
	win.mu.Unlock()
}

// waitConfigure dispatches until the role's first configure, as GHOST does.
func (h *hostState) waitConfigure(win *Window) {
	if !h.readerStarted {
		for {
			win.mu.Lock()
			configured := win.configured
			win.mu.Unlock()
			if configured {
				return
			}
			if err := h.dispatchOne(); err != nil {
				h.setErr(fmt.Errorf("wayland: %w", err))
				return
			}
		}
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for {
		win.mu.Lock()
		configured := win.configured
		win.mu.Unlock()
		if configured {
			return
		}
		select {
		case f := <-h.queue:
			f()
		case <-h.readerDone:
			return
		case <-deadline.C:
			return
		}
	}
}

// -- windows --

// NewWindow is bk_wl_window_new.
func NewWindow(title string, ctx *kit.Context, width, height int) (*Window, error) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, errors.New("wayland: WAYLAND_DISPLAY is not set")
	}
	g.initMu.Lock()
	if !g.opened {
		if !g.openDisplay() {
			err := g.err()
			g.initMu.Unlock()
			if err == nil {
				err = errors.New("wayland: cannot open the display")
			}
			return nil, err
		}
	} else if err := g.err(); err != nil {
		g.initMu.Unlock()
		return nil, err
	}
	h := &g
	api, apiErr := requestedRenderer()
	win := &Window{
		host:      h,
		ctx:       ctx,
		prev:      ctx.Host,
		raster:    gpu.NewRaster(1, 1),
		title:     title,
		nextTimer: 1,
		open:      true,
		gpu:       api != selection.Software && apiErr == nil,
		gpuAPI:    api,
		gpuErr:    apiErr,
		layer:     -1,
	}
	if !h.surfaceCreate(win) {
		g.initMu.Unlock()
		return nil, errors.New("wayland: cannot create the surface")
	}
	h.roleCreate(win)
	win.mu.Lock()
	win.designW, win.designH = width, height
	win.lw, win.lh = width, height
	win.w, win.h = width, height
	win.mu.Unlock()
	win.applyScale(1)
	h.windows = append(h.windows, win)
	h.openCount++
	ctx.SetHost(win)
	if win.surface != nil {
		_ = win.surface.Commit() // the first commit asks for the configure
	}
	g.initMu.Unlock()
	h.waitConfigure(win)
	win.mu.Lock()
	configured := win.configured
	win.mu.Unlock()
	if !configured {
		err := h.openErr
		if err == nil {
			err = errors.New("wayland: the surface was not configured")
		}
		h.closeWindow(win)
		h.initMu.Lock()
		for i, v := range h.windows {
			if v == win {
				h.windows = append(h.windows[:i], h.windows[i+1:]...)
				break
			}
		}
		h.initMu.Unlock()
		ctx.SetHost(win.prev)
		return nil, err
	}
	h.startReader()
	return win, nil
}

func (h *hostState) startReader() {
	h.initMu.Lock()
	if h.readerStarted {
		h.initMu.Unlock()
		return
	}
	h.readerStarted = true
	h.syncMode = false
	h.readerDone = make(chan struct{})
	done := h.readerDone
	h.initMu.Unlock()
	go h.readLoop(done)
}

// readLoop reads messages; only the loop touches the client context.
func (h *hostState) readLoop(done chan struct{}) {
	ctx := h.display.Context()
	for {
		sender, opcode, fd, data, err := ctx.ReadMsg()
		if err != nil {
			h.setErr(fmt.Errorf("wayland: %w", err))
			close(done)
			h.signal()
			return
		}
		h.post(func() { h.dispatchMsg(sender, opcode, fd, data) })
	}
}

// dispatchOne reads and dispatches one message (setup, before the reader).
func (h *hostState) dispatchOne() error {
	ctx := h.display.Context()
	sender, opcode, fd, data, err := ctx.ReadMsg()
	if err != nil {
		return err
	}
	h.dispatchMsg(sender, opcode, fd, data)
	return nil
}

// dispatchMsg routes one message; server-created data offers route by id.
func (h *hostState) dispatchMsg(sender, opcode uint32, fd int, data []byte) {
	ctx := h.display.Context()
	// a keymap fd may arrive on an earlier message of the same flush
	if fd >= 0 {
		h.pendingFD = fd
	}
	if p := ctx.GetProxy(sender); p != nil {
		if d, ok := p.(wl.Dispatcher); ok {
			d.Dispatch(opcode, fd, data)
			return
		}
	}
	if offer := h.offers[sender]; offer != nil {
		offer.Dispatch(opcode, fd, data)
		return
	}
	debugLog("event %d for unknown object %d", opcode, sender)
	if fd >= 0 {
		_ = unix.Close(fd)
	}
}

// SetCallbacks is bk_wl_window_set_callbacks.
func (w *Window) SetCallbacks(cb kit.WindowCallbacks) {
	w.mu.Lock()
	w.cb = cb
	w.mu.Unlock()
}

// Show is bk_wl_window_show.
func (w *Window) Show() {
	w.mu.Lock()
	open := w.open
	w.mu.Unlock()
	if !open {
		return
	}
	w.host.setHidden(w, false)
	w.mu.Lock()
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()
}

// Close is bk_wl_window_close.
func (w *Window) Close() { w.host.closeWindow(w) }

// Free is bk_wl_window_free.
func (w *Window) Free() {
	if w == nil {
		return
	}
	w.Close()
	h := w.host
	if w.ctx != nil {
		w.ctx.SetHost(w.prev)
	}
	h.initMu.Lock()
	for i, win := range h.windows {
		if win == w {
			h.windows = append(h.windows[:i], h.windows[i+1:]...)
			break
		}
	}
	h.initMu.Unlock()
}

// IsOpen is bk_wl_window_is_open.
func (w *Window) IsOpen() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.open
}

// SetTitle is bk_wl_window_set_title.
func (w *Window) SetTitle(title string) {
	w.mu.Lock()
	open, tl := w.open, w.toplevel
	w.title = title
	w.mu.Unlock()
	if open && tl != nil {
		_ = writeString(tl, 2, title, -1) // set_title
	}
}

// SetSize is bk_wl_window_set_size.
func (w *Window) SetSize(width, height int) {
	w.mu.Lock()
	if !w.open {
		w.mu.Unlock()
		return
	}
	rscale := w.rscale
	if rscale <= 0 {
		rscale = 1
	}
	w.lw = max(1, int(float32(width)*w.uiScale/rscale))
	w.lh = max(1, int(float32(height)*w.uiScale/rscale))
	w.w = max(1, int(math.Round(float64(w.lw)*float64(rscale))))
	w.h = max(1, int(math.Round(float64(w.lh)*float64(rscale))))
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.applyViewport()
	w.mu.Lock()
	hasLayer, surface := w.layerSurf != nil, w.surface
	w.mu.Unlock()
	if hasLayer {
		w.layerPlace()
		if surface != nil {
			_ = surface.Commit()
		}
	}
	w.host.signal()
}

// GetSize is bk_wl_window_get_size, in physical pixels.
func (w *Window) GetSize() (int, int) {
	if w == nil {
		return 0, 0
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.open {
		return 0, 0
	}
	return w.w, w.h
}

// Raster is bk_wl_window_raster.
func (w *Window) Raster() *gpu.Raster { return w.raster }

// Renderer is the window context's frame state.
func (w *Window) Renderer() *kit.Renderer { return w.ctx.RD }

// SetGPU asks for the GPU presenter: true follows BUI_GPU/SetRenderer (auto
// by default), false returns to software.
func (w *Window) SetGPU(on bool) {
	w.mu.Lock()
	if on {
		var err error
		if !w.gpuForced {
			w.gpuAPI, err = requestedRenderer()
		}
		if err != nil {
			w.gpuErr = err
			w.gpu = false
		} else {
			w.gpuErr = nil
			w.gpu = w.gpuAPI != selection.Software
		}
	} else {
		w.gpuAPI, w.gpuForced = selection.Software, false
		w.gpu = false
	}
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()
}

// SetRenderer forces one renderer for this window; an unavailable explicit
// renderer returns an error instead of silently using another.
func (w *Window) SetRenderer(name string) error {
	mode, err := selection.NormalizeRenderer(name)
	if err != nil {
		return err
	}
	if _, _, err := selection.PlanRenderers(mode, selection.Wayland, RendererCandidates()); err != nil {
		return err
	}
	w.mu.Lock()
	w.gpuAPI = mode
	w.gpuForced = mode != selection.Auto
	w.gpu = mode != selection.Software
	w.gpuErr = nil
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()
	return nil
}

// RendererName is the attached renderer, or software.
func (w *Window) RendererName() string {
	if w.vulkan() != nil {
		return selection.Vulkan
	}
	return selection.Software
}

// GPU reports whether a readback presenter is attached.
func (w *Window) GPU() bool { return w.vulkan() != nil }

// Frames is bk_wl_window_frames.
func (w *Window) Frames() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.frames
}

// Handle is bk_wl_window_handle: the wl_surface's id.
func (w *Window) Handle() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.surface == nil {
		return 0
	}
	return w.surface.ID()
}

// RenderNow is bk_wl_window_render_now.
func (w *Window) RenderNow() {
	w.mu.Lock()
	open, configured := w.open, w.configured
	if open && configured {
		w.full = true
	}
	w.mu.Unlock()
	if open && configured {
		w.host.renderWindow(w) // C renders inline, loop or not
	}
}

// Timer is bk_wl_window_timer: a one-shot user timer, id > 0.
func (w *Window) Timer(ms int) int {
	w.mu.Lock()
	idx := w.freeTimer()
	if idx < 0 {
		w.mu.Unlock()
		return -1
	}
	id := w.nextTimer
	w.nextTimer++
	w.timers[idx] = windowTimer{id: id, due: time.Now().Add(time.Duration(max(0, ms)) * time.Millisecond)}
	w.mu.Unlock()
	w.host.signal()
	return id
}

// CancelTimer is bk_wl_window_cancel_timer.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()
	for i := range w.timers {
		if w.timers[i].id == id {
			w.timers[i] = windowTimer{}
		}
	}
	w.mu.Unlock()
}

// RequestFrame is bk_wl_window_request_frame.
func (w *Window) RequestFrame(vsync bool) {
	w.mu.Lock()
	w.wantFrame = true
	w.frameVsync = vsync
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()
}

// WM is bk_wl_window_wm: min/max size, maximize, minimize, hide, move.
func (w *Window) WM(key string, a, b float64) {
	if w == nil {
		return
	}
	w.mu.Lock()
	open, tl := w.open, w.toplevel
	rscale := float64(w.rscale)
	w.mu.Unlock()
	if !open {
		return
	}
	if rscale <= 0 {
		rscale = 1
	}
	if key == "state" {
		w.host.setHidden(w, a == 2) // 2: withdrawn
	}
	if key == "layer" {
		// a wl_surface keeps its first role: a new role needs a new surface
		w.mu.Lock()
		shown := !w.hidden
		w.mu.Unlock()
		w.host.setHidden(w, true)
		w.surfaceExtensionsDestroy()
		w.mu.Lock()
		surface := w.surface
		w.surface = nil
		w.mu.Unlock()
		if surface != nil {
			_ = surface.Destroy()
		}
		w.mu.Lock()
		w.layer = min(max(int(a), -1), 3)
		w.layerOn = w.layer >= 0
		w.keyboard = min(max(int(b), 0), 2)
		w.mu.Unlock()
		w.host.surfaceCreate(w)
		if shown {
			w.host.setHidden(w, false)
		}
		return
	}
	if key == "anchor" {
		w.mu.Lock()
		w.anchor = int(a) & 15
		w.exclusive = int(b)
		ls := w.layerSurf
		surface := w.surface
		w.mu.Unlock()
		if ls != nil {
			w.layerPlace()
			if surface != nil {
				_ = surface.Commit()
			}
		}
		return
	}
	if key == "override" {
		w.mu.Lock()
		w.frameless = a != 0
		w.mu.Unlock()
		if w.decoration != nil {
			w.setFrame()
		}
	}
	if key == "move" {
		buttons := w.host.buttons
		if tl != nil && w.host.seat != nil {
			_ = tl.Move(w.host.seat, w.host.lastSerial())
			if buttons&kit.Button1 != 0 { // the compositor has the pointer
				w.host.buttons &^= kit.Button1
				kit.CancelPress(w.ctx, 0)
			}
		}
	}
	if key == "transparent" {
		want := a != 0
		if want != w.raster.Alpha() {
			w.raster.SetAlpha(want)
			w.bufs[0].destroy() // new buffers in the other format
			w.bufs[1].destroy()
			w.mu.Lock()
			w.full = true
			w.renderPending = true
			w.mu.Unlock()
		}
	}
	if tl == nil {
		return
	}
	switch key {
	case "minsize":
		_ = tl.SetMinSize(int32(a/rscale), int32(b/rscale))
	case "maxsize":
		_ = tl.SetMaxSize(int32(a/rscale), int32(b/rscale))
	case "state":
		switch int(a) {
		case 1:
			_ = tl.SetMinimized()
		case 3:
			_ = tl.SetMaximized()
		case 0:
			_ = tl.UnsetMaximized()
		}
	}
}

// WMGet is bk_wl_window_wm_get.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	h := &g
	switch key {
	case "screen":
		if h.noutputs == 0 {
			return 0, 0, false
		}
		return float64(h.outputs[0].w), float64(h.outputs[0].h), true
	case "scale":
		if w == nil {
			return 1, 1, true
		}
		w.mu.Lock()
		scale := w.uiScale
		w.mu.Unlock()
		return float64(scale), float64(scale), true
	case "pointer": // Wayland gives no global position: the window's own
		if h.pointerWin == nil {
			return 0, 0, false
		}
		return h.px, h.py, true
	case "layer": // the compositor has layer-shell; the window's layer
		layer := -1
		if w != nil {
			w.mu.Lock()
			if w.layerOn {
				layer = w.layer
			}
			w.mu.Unlock()
		}
		has := 0.0
		if h.layerShell != nil {
			has = 1
		}
		return has, float64(layer), true
	case "state": // maximized (3) from the configure
		if w == nil {
			return 0, 0, false
		}
		w.mu.Lock()
		m := w.maximized
		w.mu.Unlock()
		if m {
			return 3, 0, true
		}
		return 0, 0, true
	}
	return 0, 0, false // "pos": not available to a Wayland client
}

// SetProgress is bk_window_set_progress: no taskbar progress here.
func (w *Window) SetProgress(int, float32) bool { return false }

// -- the loop --

func (h *hostState) runDueTimers() {
	now := time.Now()
	h.initMu.Lock()
	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()
	for _, win := range windows {
		win.mu.Lock()
		if !win.open {
			win.mu.Unlock()
			continue
		}
		var due []windowTimer
		for i := range win.timers {
			t := &win.timers[i]
			if t.id != 0 && !t.due.After(now) {
				due = append(due, *t)
				*t = windowTimer{}
			}
		}
		cb := win.cb
		win.mu.Unlock()
		for _, t := range due {
			if t.fn != nil {
				t.fn()
				continue
			}
			if cb.OnTimer != nil {
				cb.OnTimer(cb.Data, win, t.id)
			}
		}
	}
}

// nextWait is next_wait: the milliseconds until the next timer, frame or repeat.
func (h *hostState) nextWait() float64 {
	wait := -1.0
	now := time.Now()
	h.initMu.Lock()
	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()
	for _, win := range windows {
		win.mu.Lock()
		if !win.open {
			win.mu.Unlock()
			continue
		}
		if win.renderPending && win.configured && win.frameCB == nil {
			hold := win.holdUntil.Sub(now)
			if hold <= 0 {
				win.mu.Unlock()
				return 0
			}
			d := float64(hold) / 1e6
			if wait < 0 || d < wait {
				wait = d
			}
		}
		for i := range win.timers {
			if win.timers[i].id != 0 {
				d := max(0.0, float64(win.timers[i].due.Sub(now))/1e6)
				if wait < 0 || d < wait {
					wait = d
				}
			}
		}
		win.mu.Unlock()
	}
	if h.repeatKey != 0 {
		d := max(0.0, float64(h.repeatDue.Sub(now))/1e6)
		if wait < 0 || d < wait {
			wait = d
		}
	}
	return wait
}

// drainWake is drain_wake: run the queued protocol callbacks.
func (h *hostState) processQueue() {
	for {
		select {
		case f := <-h.queue:
			f()
		default:
			return
		}
	}
}

// turn is turn: events, timers, renders.
func (h *hostState) turn() {
	h.turnMu.Lock()
	defer h.turnMu.Unlock()
	h.processQueue()
	h.runRepeat()
	h.runDueTimers()
	now := time.Now()
	h.initMu.Lock()
	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()
	for _, win := range windows {
		win.mu.Lock()
		ready := win.open && win.configured && win.renderPending && win.frameCB == nil &&
			!win.holdUntil.After(now)
		win.mu.Unlock()
		if ready {
			h.renderWindow(win)
		}
	}
}

// runRepeat is run_repeat: calls for the held key at the compositor's rate.
func (h *hostState) runRepeat() {
	if h.repeatKey == 0 || h.keyboardWin == nil || h.repeatRate <= 0 {
		return
	}
	t := time.Now()
	for h.repeatKey != 0 && !t.Before(h.repeatDue) {
		h.sendKey(h.keyboardWin, h.repeatKey, true)
		h.repeatDue = h.repeatDue.Add(time.Second / time.Duration(h.repeatRate))
	}
}

// Run is bk_wl_window_run: the process-wide loop until no window is open.
func (w *Window) Run() {
	h := w.host
	h.loopMu.Lock()
	if h.running {
		done := h.runningDone
		h.loopMu.Unlock()
		<-done
		return
	}
	h.running = true
	h.quit = false
	h.runningDone = make(chan struct{})
	h.loopMu.Unlock()
	defer func() {
		h.loopMu.Lock()
		h.running = false
		close(h.runningDone)
		h.loopMu.Unlock()
	}()
	for {
		h.initMu.Lock()
		open := h.openCount
		h.initMu.Unlock()
		h.loopMu.Lock()
		keepAlive, quit := h.keepAlive, h.quit
		h.loopMu.Unlock()
		if open == 0 && !keepAlive {
			return
		}
		if quit {
			return
		}
		if wait := h.nextWait(); wait < 0 {
			<-h.wake
		} else if wait > 0 {
			timer := time.NewTimer(time.Duration(wait * float64(time.Millisecond)))
			select {
			case <-h.wake:
			case <-timer.C:
			}
			timer.Stop()
		}
		h.turn()
		h.loopMu.Lock()
		stop := h.stop
		h.loopMu.Unlock()
		if stop != nil && stop() {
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

// Pump is bk_wl_window_pump: a non-blocking turn and the open windows.
func (w *Window) Pump() int {
	h := &g
	if h.display == nil {
		return 0
	}
	h.turn()
	h.initMu.Lock()
	defer h.initMu.Unlock()
	return h.openCount
}

// Running reports whether a loop is active.
func (w *Window) Running() bool { return w.isRunning() }

func (w *Window) isRunning() bool {
	h := w.host
	h.loopMu.Lock()
	defer h.loopMu.Unlock()
	return h.running
}

// Quit is bk_wl_window_quit: every running loop stops.
func (w *Window) Quit() {
	h := w.host
	h.loopMu.Lock()
	h.quit = true
	h.loopMu.Unlock()
	h.signal()
}

// Quit stops the process loop.
func Quit() {
	g.loopMu.Lock()
	g.quit = true
	g.loopMu.Unlock()
	g.signal()
}

// KeepAlive is the g_keep_alive read.
func KeepAlive() bool {
	g.loopMu.Lock()
	defer g.loopMu.Unlock()
	return g.keepAlive
}

// SetKeepAlive is bk_wl_window_set_keep_alive.
func SetKeepAlive(on bool) {
	g.loopMu.Lock()
	g.keepAlive = on
	g.loopMu.Unlock()
}

// StopCheck is the g_stop read.
func StopCheck() func() bool {
	g.loopMu.Lock()
	defer g.loopMu.Unlock()
	return g.stop
}

// SetStopCheck is bk_wl_window_set_stop_check.
func SetStopCheck(stop func() bool) {
	g.loopMu.Lock()
	g.stop = stop
	g.loopMu.Unlock()
}

// WakeInit is bk_wl_window_wake_init: cb runs on the loop after a Wake.
func WakeInit(cb func()) bool {
	g.loopMu.Lock()
	g.wakeCB = cb
	g.loopMu.Unlock()
	return true
}

// Wake is bk_wl_window_wake: thread-safe, wakes the loop.
func Wake() { g.signal() }

// -- display and registry --

// openDisplay is open_display: connect once and bind what a window needs.
func (h *hostState) openDisplay() bool {
	h.syncMode = true
	display, err := wl.Connect("")
	if err != nil {
		h.setErr(fmt.Errorf("wayland: connect: %w", err))
		return false
	}
	h.display = display
	h.pendingFD = -1
	h.queue = make(chan func(), 256)
	h.wake = make(chan struct{}, 1)
	display.SetErrorHandler(func(e wl.DisplayErrorEvent) {
		debugLog("display error on object %d: %s", e.ObjectId, e.Message)
		h.setErr(fmt.Errorf("wayland: protocol error on object %d: %s", e.ObjectId, e.Message))
	})
	registry, err := display.GetRegistry()
	if err != nil {
		h.setErr(fmt.Errorf("wayland: registry: %w", err))
		return false
	}
	h.registry = registry
	registry.SetGlobalHandler(func(e wl.RegistryGlobalEvent) {
		debugLog("global %s v%d", e.Interface, e.Version)
		h.registryGlobal(e.Name, e.Interface, e.Version)
	})
	if err := h.roundtrip(); err != nil { // the globals
		h.setErr(fmt.Errorf("wayland: globals: %w", err))
		return false
	}
	if err := h.roundtrip(); err != nil { // their first events: outputs, seat
		h.setErr(fmt.Errorf("wayland: roundtrip: %w", err))
		return false
	}
	if h.compositor == nil || h.shm == nil || h.wmBase == nil {
		h.setErr(errors.New("wayland: the compositor lacks wl_compositor, wl_shm or xdg_wm_base"))
		return false
	}
	if h.dataManager != nil && h.seat != nil {
		h.dataDevice = &dataDevice{h: h}
		h.dataDevice.SetContext(h.display.Context())
		h.display.Context().Register(h.dataDevice)
		_ = writeIDs(h.dataManager, 1, h.dataDevice.ID(), h.seat.ID()) // get_data_device
		h.offers = map[uint32]*wl.DataOffer{}
		h.offerMimes = map[uint32][]string{}
	}
	h.setupTextInput()
	h.setupPrimary()
	h.cursorScale = 1
	for i := 0; i < h.noutputs; i++ {
		if h.outputs[i].scale > h.cursorScale {
			h.cursorScale = h.outputs[i].scale
		}
	}
	h.repeatRate = 25
	h.repeatDelay = 600
	h.errMu.Lock()
	h.openErr = nil
	h.errMu.Unlock()
	h.opened = true
	return true
}

// roundtrip is wl_display_roundtrip: sync and dispatch until done.
func (h *hostState) roundtrip() error {
	cb, err := h.display.Sync()
	if err != nil {
		return err
	}
	done := false
	cb.SetDoneHandler(func(wl.CallbackDoneEvent) { done = true })
	defer func() { _ = cb.Destroy() }()
	for !done {
		if err := h.dispatchOne(); err != nil {
			debugLog("roundtrip dispatch: %v (openErr %v)", err, h.err())
			return err
		}
	}
	return nil
}

// bindGlobal is wl_registry.bind; the upstream binding pads the string length.
func (h *hostState) bindGlobal(name uint32, iface string, version uint32, obj wl.Proxy) error {
	strLen := len(iface) + 1
	pad := (strLen + 3) &^ 3
	total := 8 + 4 + 4 + pad + 4 + 4
	buf := make([]byte, total)
	wl.PutUint32(buf[0:], h.registry.ID())
	wl.PutUint32(buf[4:], uint32(total<<16))
	wl.PutUint32(buf[8:], name)
	wl.PutUint32(buf[12:], uint32(strLen))
	copy(buf[16:], iface)
	wl.PutUint32(buf[16+pad:], version)
	wl.PutUint32(buf[20+pad:], obj.ID())
	return h.registry.Context().WriteMsg(buf, nil)
}

// registryGlobal is registry_global.
func (h *hostState) registryGlobal(name uint32, iface string, version uint32) {
	bind := func(obj wl.Proxy, iface string, v uint32) {
		if err := h.bindGlobal(name, iface, v, obj); err != nil {
			debugLog("bind %s v%d: %v", iface, v, err)
		}
	}
	switch iface {
	case "wl_compositor":
		h.compositorVersion = min(version, 6)
		obj := wl.NewCompositor(h.display.Context())
		bind(obj, iface, h.compositorVersion)
		h.compositor = obj
	case "wl_shm":
		obj := wl.NewShm(h.display.Context())
		bind(obj, iface, 1)
		h.shm = obj
	case "xdg_wm_base":
		obj := xdg.NewWmBase(h.display.Context())
		bind(obj, iface, 1)
		h.wmBase = obj
		obj.SetPingHandler(func(e xdg.WmBasePingEvent) { _ = obj.Pong(e.Serial) })
	case "zwlr_layer_shell_v1":
		obj := &layerShell{h: h}
		h.display.Context().Register(obj)
		bind(obj, iface, min(version, 4))
		h.layerShell = obj
	case "zxdg_decoration_manager_v1":
		obj := decoration.NewDecorationManager(h.display.Context())
		bind(obj, iface, 1)
		h.decorationManager = obj
	case "wp_viewporter":
		obj := viewporter.NewViewporter(h.display.Context())
		bind(obj, iface, 1)
		h.viewporter = obj
	case "wp_fractional_scale_manager_v1":
		obj := fractionalscale.NewFractionalScaleManager(h.display.Context())
		bind(obj, iface, 1)
		h.fractionalManager = obj
	case "wp_cursor_shape_manager_v1":
		obj := &cursorShapeManager{}
		h.display.Context().Register(obj)
		bind(obj, iface, min(version, 1))
		h.cursorShapeManager = obj
	case "zwp_pointer_gestures_v1":
		obj := gestures.NewPointerGestures(h.display.Context())
		bind(obj, iface, min(version, 1))
		h.gestures = obj
		h.pinchAttach()
	case "wl_seat":
		if h.seat != nil {
			return
		}
		obj := wl.NewSeat(h.display.Context())
		bind(obj, iface, min(version, 5))
		h.seat = obj
		h.setupSeat()
	case "wl_data_device_manager":
		obj := wl.NewDataDeviceManager(h.display.Context())
		bind(obj, iface, 1)
		h.dataManager = obj
	case "zwp_text_input_manager_v3":
		obj := textinput.NewTextInputManager(h.display.Context())
		bind(obj, iface, min(version, 1))
		h.textInputManager = obj
	case "zwp_primary_selection_device_manager_v1":
		obj := primary.NewPrimarySelectionDeviceManager(h.display.Context())
		bind(obj, iface, min(version, 1))
		h.primaryManager = obj
	case "wl_output":
		if h.noutputs >= maxOutputs {
			return
		}
		out := &h.outputs[h.noutputs]
		h.noutputs++
		out.scale = 1
		obj := wl.NewOutput(h.display.Context())
		bind(obj, iface, min(version, 2))
		out.output = obj
		obj.SetGeometryHandler(func(wl.OutputGeometryEvent) {})
		obj.SetModeHandler(func(e wl.OutputModeEvent) {
			h.post(func() {
				if e.Flags&uint32(wl.OutputModeCurrent) != 0 {
					out.w, out.h = int(e.Width), int(e.Height)
				}
			})
		})
		obj.SetScaleHandler(func(e wl.OutputScaleEvent) {
			h.post(func() { out.scale = int(e.Factor) })
		})
	}
}
