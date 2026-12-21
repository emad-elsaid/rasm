//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/internal/desktop"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/rajveermalviya/go-wayland/wayland/cursor"
	"github.com/rajveermalviya/go-wayland/wayland/stable/viewporter"
	xdg "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"
	fractionalscale "github.com/rajveermalviya/go-wayland/wayland/staging/fraction-sclae-v1"
	constraints "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-constraints-v1"
	gestures "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-gestures-v1"
	primary "github.com/rajveermalviya/go-wayland/wayland/unstable/primary-selection-v1"
	relative "github.com/rajveermalviya/go-wayland/wayland/unstable/relative-pointer-v1"
	textinput "github.com/rajveermalviya/go-wayland/wayland/unstable/text-input-v3"
	decoration "github.com/rajveermalviya/go-wayland/wayland/unstable/xdg-decoration-v1"
	"github.com/unxed/xkb-go"
	"golang.org/x/sys/unix"
)

// Output tracks the dimensions and scale of a registered wl_output.
type Output struct {
	name, version uint32
	output        *wl.Output
	scale         int
	w, h          int
}

// Contact tracks an active wl_touch point in its target window.
type Contact struct {
	win *Window
	id  int32
	x   float64
	y   float64
}

// Window manages a Wayland surface and its frame state.
type Window struct {
	hostutil.ClipboardPolicy

	job   desktop.Job
	host  *hostState
	ctx   *rasm.Context
	prev  rasm.Host
	title string

	surface     *wl.Surface
	pointerLock *constraints.LockedPointer
	locked      bool
	xdgSurface  *xdg.Surface
	toplevel    *xdg.Toplevel
	decoration  *decoration.ToplevelDecoration
	layerSurf   *layerSurface
	layer       int // -1: toplevel, 0 background .. 3 overlay
	layerOn     bool
	keyboard    int
	anchor      int
	exclusive   int
	frac        *fractionalscale.FractionalScale
	viewport    *viewporter.Viewport
	frameCB     *wl.Callback
	bufs        [2]Buf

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

	full           bool
	renderPending  bool
	wantFrame      bool
	frameVsync     bool
	unpaced        bool
	holdUntil      time.Time
	frameStart     time.Time
	frames         int
	cursor         int
	gpu            bool
	gpuAPI         string
	gpuDefault     string
	gpuForced      bool
	vkBack         gpuFrameSource
	lastBuf        int
	dma            *dmabufSet
	rejectModifier func(uint64) bool
	dmaOff         bool
	zeroCopy       bool
	dmaInfo        string
	vkInfo         string

	timers        []windowTimer
	nextTimer     int
	nextHostTimer int

	raster *gpu.Raster
	cb     rasm.WindowCallbacks

	onDrag func(DragEvent)

	mu       sync.Mutex
	renderMu sync.Mutex
}

type queuedEvent struct {
	sender uint32
	fd     int
	run    func()
}

// Runtime shares a display and event loop between windows created on one UI goroutine.
type Runtime struct {
	mu          sync.Mutex
	host        *hostState
	keepAlive   bool
	stop        func() bool
	wakeCB      func()
	wakePending bool
}

// hostState shares the display and event loop across Wayland windows.
type hostState struct {
	runtime           *Runtime
	display           *wl.Display
	registry          *wl.Registry
	compositor        *wl.Compositor
	compositorVersion uint32
	shm               *wl.Shm
	wmBase            *xdg.WmBase
	layerShell        *layerShell
	dmabuf            *dmabufGlobal
	decorationManager *decoration.DecorationManager
	viewporter        *viewporter.Viewporter
	fractionalManager *fractionalscale.FractionalScaleManager

	seat        *wl.Seat
	pointer     *pointerProxy
	constraints *constraints.PointerConstraints
	relative    *relative.RelativePointerManager
	keyboard    *keyboardProxy
	touch       *touchProxy
	contacts    []Contact

	gestures   *gestures.PointerGestures
	pinch      *gestures.PointerGesturePinch
	pinchScale float64

	dataManager  *wl.DataDeviceManager
	dataActions  bool
	dataDevice   *dataDevice
	offer        *wl.DataOffer
	pendingOffer *wl.DataOffer
	offerMime    string
	source       *wl.DataSource

	srvBufs    map[uint32]*wl.Buffer // server-created dmabuf buffers by id
	offers     map[uint32]*wl.DataOffer
	offerMimes map[uint32][]string
	pendingFD  int // a keymap fd that rode in on an earlier message of its flush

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

	outputs []*Output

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
	repeatDelay time.Duration
	repeatKey   uint32
	repeatDue   time.Time

	windows []*Window

	initMu      sync.Mutex
	turnMu      sync.Mutex
	loopMu      sync.Mutex
	errMu       sync.Mutex
	openErr     error
	syncMode    bool
	readerStop  chan struct{}
	readerDone  chan struct{}
	queue       chan queuedEvent
	deferred    []queuedEvent
	wake        chan struct{}
	running     bool
	waitRunning func() error
	quit        bool

	clipMu   sync.Mutex
	clipText string

	openCount int
}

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

// debugLog reports protocol setup when RASM_WAYLAND_DEBUG is set.
func debugLog(format string, args ...any) {
	if os.Getenv("RASM_WAYLAND_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "rasm wayland: "+format+"\n", args...)
	}
}

// Supported reports whether the Wayland display supports top-level windows.
func Supported() bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}

	var h hostState

	defer h.disconnect()

	return h.openDisplay()
}

// Back off only when no submission or compositor event can advance a pending frame.
const stalledFrameRetry = 16 * time.Millisecond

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
	h.postFD(-1, f)
}

func (h *hostState) postFD(fd int, f func()) {
	if h.syncMode {
		f()

		return
	}

	event := queuedEvent{fd: fd, run: f}
	select {
	case h.queue <- event:
	default:
		// The loop cannot block on its own queue; preserve the queued prefix.
		for range len(h.queue) {
			h.deferred = append(h.deferred, <-h.queue)
		}

		h.deferred = append(h.deferred, event)
	}

	h.signal()
}

func (h *hostState) signal() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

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

// doRender reports whether a failed frame has a fallback pending.
func (h *hostState) doRender(win *Window) (bool, error) {
	if retry, err := win.syncVulkanPlan(nil, nil); err != nil {
		return retry, err
	}

	win.mu.Lock()

	w, hgt := max(1, win.w), max(1, win.h)
	win.mu.Unlock()

	var b *Buf

	zi := -1
	s := h.dmaEnsure(win, w, hgt)

	if err := h.err(); err != nil {
		return false, err
	}

	if s != nil {
		zi = s.acquire()
	} else {
		var err error

		b, err = h.bufAcquire(win, w, hgt)
		if err != nil {
			return false, err
		}
	}

	if b == nil && zi < 0 {
		win.mu.Lock()

		win.renderPending = true
		win.mu.Unlock()

		return false, nil
	}

	if s != nil {
		if ok, err := h.useDmabuf(win, zi); !ok {
			return err != nil, err
		}
	}

	win.mu.Lock()

	full := win.full

	win.full = false
	win.mu.Unlock()

	return h.drawFrame(win, w, hgt, full, b, s, zi)
}

func (h *hostState) drawFrame(win *Window, w, hgt int, full bool, b *Buf, s *dmabufSet, zi int) (bool, error) {
	win.renderMu.Lock()

	resized := win.raster.Width() != w || win.raster.Height() != hgt

	full = full || resized
	win.renderMu.Unlock()

	if s != nil {
		s.repair = s.missed[zi]
	}

	regions, err := win.ctx.Render(win.raster, w, hgt, full)
	if err != nil {
		switch {
		case s != nil && errors.Is(err, vulkan.ErrDmabufSize):
			h.dmaDemote(win, err)
		case win.vulkan() != nil:
			win.failRenderer(err)
		default:
			return false, err
		}

		return true, err
	}

	if regions == 0 && !full {
		if !win.ctx.Animating() {
			return false, nil
		}

		requested, err := h.requestFrameCallback(win)
		if !requested {
			return false, err
		}

		return false, win.surface.Commit()
	}

	if s != nil {
		err = h.presentDmabuf(win, s, zi)
	} else {
		err = h.present(win, b, full)
	}

	if err != nil {
		return h.err() == nil, err
	}

	win.mu.Lock()

	win.frames++
	win.mu.Unlock()

	return false, nil
}

func (h *hostState) useDmabuf(win *Window, zi int) (bool, error) {
	win.renderMu.Lock()

	src, _ := win.vulkan().(dmabufSource)

	var err error

	if src != nil {
		err = src.UseDmabufImage(zi)
	}

	win.renderMu.Unlock()

	if src == nil {
		return false, nil
	}

	if err != nil {
		h.dmaDemote(win, err)

		return false, err
	}

	return true, nil
}

func (h *hostState) renderWindow(win *Window) (bool, error) {
	win.mu.Lock()

	if !win.open {
		win.mu.Unlock()

		return false, nil
	}

	before := win.frames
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

		return false, nil
	}

	win.mu.Unlock()

	retry, err := h.doRender(win)
	// the draw recorded the caret: the IME follows it
	h.imeSync(win)

	animating := win.ctx.Animating()
	win.mu.Lock()

	if animating || (win.wantFrame && win.cb.OnFrame != nil) {
		win.renderPending = true
	}

	if win.frameReady() && (!win.unpaced || win.frames == before) {
		win.holdUntil = time.Now().Add(stalledFrameRetry)
	}

	win.mu.Unlock()

	return retry, err
}

// NewWindow installs the window as the context host and waits for its first configure event.
func NewWindow(title string, ctx *rasm.Context, width, height int) (*Window, error) {
	return NewWindowWithRenderer(title, ctx, width, height, "")
}

// NewWindowWithRenderer opens a window on a private runtime.
func NewWindowWithRenderer(title string, ctx *rasm.Context, width, height int, name string) (*Window, error) {
	return new(Runtime).NewWindowWithRenderer(title, ctx, width, height, name)
}

// NewWindowWithRenderer opens the display on first use and shares it until the last window is freed.
func (r *Runtime) NewWindowWithRenderer(
	title string,
	ctx *rasm.Context,
	width, height int,
	name string,
) (*Window, error) {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, errors.New("wayland: WAYLAND_DISPLAY is not set")
	}

	h := r.state()

	win, err := h.createWindow(title, ctx, width, height, name)
	if err != nil {
		h.releaseIfIdle()

		return nil, err
	}

	h.waitConfigure(win, configureTimeout)
	win.mu.Lock()

	configured := win.configured
	win.mu.Unlock()

	if !configured {
		err := h.err()
		if err == nil {
			err = errors.New("wayland: the surface was not configured")
		}

		win.Free()

		return nil, err
	}

	h.startReader()

	return win, nil
}

// -- host callbacks --

// Request wakes the host to render an open window.
func (w *Window) Request() {
	w.mu.Lock()

	if w.open {
		w.renderPending = true
	}

	w.mu.Unlock()
	w.host.signal()
}

// Warp does nothing because ordinary Wayland clients cannot warp the pointer.
func (w *Window) Warp(int, int) {}

// Data returns the window itself.
func (w *Window) Data() any {
	return w
}

// CanSchedule reports that the host loop supports timers.
func (w *Window) CanSchedule() bool {
	return true
}

// -- xdg-shell --

func (h *hostState) closeWindow(win *Window) {
	win.mu.Lock()

	if !win.open {
		win.mu.Unlock()

		return
	}

	win.open = false
	win.mu.Unlock()
	win.job.Close()

	if win.pointerLock != nil {
		win.ctx.Cancel(0)
	}

	win.teardownVulkan()
	h.closeWindowDrag(win)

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

func (h *hostState) closeWindowDrag(win *Window) {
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
}

func (h *hostState) closeRequested(win *Window) {
	win.mu.Lock()

	cb := win.cb
	win.mu.Unlock()

	if cb.OnClose == nil || cb.OnClose(cb.Data, win) {
		h.closeWindow(win)
	}
}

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

	for _, out := range h.outputs {
		if out.output == o {
			win.mu.Lock()

			bscale := win.bscale
			win.mu.Unlock()

			if out.scale != bscale {
				win.applyScale(out.scale)
			}
		}
	}
}

func (h *hostState) roleCreate(win *Window) {
	appID := os.Getenv("RASM_APP_ID")
	if appID == "" {
		appID = "rasm"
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
			win.configureSurface(xs, e.Serial)
		})
	})
	h.createToplevel(win, xs, appID, title)
}

func (h *hostState) createToplevel(win *Window, xs *xdg.Surface, appID, title string) {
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

	if h.decorationManager != nil { // title bar and borders from the compositor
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

// setHidden unmaps the surface or remaps it with a new role.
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

	h.waitConfigure(win, configureTimeout)
	win.mu.Lock()

	win.full = true
	win.mu.Unlock()
}

// waitConfigure dispatches events until the role's first configure or a timeout.
func (h *hostState) waitConfigure(win *Window, timeout time.Duration) {
	if h.readerDone == nil {
		deadline := time.Now().Add(timeout)

		for {
			win.mu.Lock()

			configured := win.configured
			win.mu.Unlock()

			if configured {
				return
			}

			if err := h.dispatchOneBefore(deadline); err != nil {
				h.setErr(fmt.Errorf("wayland: %w", err))

				return
			}
		}
	}

	deadline := time.NewTimer(timeout)

	defer deadline.Stop()

	for {
		h.runDeferred()
		win.mu.Lock()

		configured := win.configured
		win.mu.Unlock()

		if configured {
			return
		}

		select {
		case event := <-h.queue:
			event.run()
		case <-h.readerDone:
			return
		case <-deadline.C:
			return
		}
	}
}

// -- windows --

func (h *hostState) ensureDisplay() error {
	if h.display != nil {
		return h.err()
	}

	if h.openDisplay() {
		return nil
	}

	if err := h.err(); err != nil {
		return err
	}

	return errors.New("wayland: cannot open the display")
}

func (h *hostState) createWindow(title string, ctx *rasm.Context, width, height int, name string) (*Window, error) {
	h.initMu.Lock()
	defer h.initMu.Unlock()

	if err := h.ensureDisplay(); err != nil {
		return nil, err
	}

	api, err := requestedRenderer(name)
	if err != nil {
		return nil, err
	}

	win := &Window{
		host:       h,
		ctx:        ctx,
		prev:       ctx.Host,
		raster:     gpu.NewRaster(1, 1),
		title:      title,
		nextTimer:  1,
		open:       true,
		gpu:        api != selection.Software,
		gpuAPI:     api,
		gpuDefault: name,
		gpuForced:  name != "",
		layer:      -1,
	}
	if !h.surfaceCreate(win) {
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

	return win, nil
}

func (h *hostState) startReader() {
	h.initMu.Lock()

	if h.readerDone != nil {
		h.initMu.Unlock()

		return
	}

	h.syncMode = false
	h.readerStop = make(chan struct{})
	h.readerDone = make(chan struct{})

	h.initMu.Unlock()

	go h.readLoop()
}

// readLoop reads messages; only the loop touches the client context.
func (h *hostState) readLoop() {
	defer close(h.readerDone)

	ctx := h.display.Context()
	for {
		sender, opcode, fd, data, err := ctx.ReadMsg()
		if err != nil {
			closeFD(fd)

			select {
			case <-h.readerStop:
			default:
				h.setErr(fmt.Errorf("wayland: %w", err))
				h.signal()
			}

			return
		}

		event := queuedEvent{sender: sender, fd: fd, run: func() { h.dispatchMsg(sender, opcode, fd, data) }}
		select {
		case h.queue <- event:
			h.signal()
		case <-h.readerStop:
			closeFD(fd)

			return
		}
	}
}

func closeFD(fd int) {
	if fd >= 0 {
		_ = unix.Close(fd)
	}
}

func (h *hostState) disconnect() {
	if h.display == nil {
		return
	}

	if h.cursorTheme != nil {
		_ = h.cursorTheme.Destroy()
	}

	if h.readerStop != nil {
		close(h.readerStop)
	}

	_ = h.display.Context().Close()

	if h.readerDone != nil {
		<-h.readerDone
	}

	for range len(h.queue) {
		closeFD((<-h.queue).fd)
	}

	for _, event := range h.deferred {
		closeFD(event.fd)
	}

	h.deferred = nil
	h.setPendingFD(-1)

	h.display = nil
}

const configureTimeout = 5 * time.Second

// shared: errors.Is distinguishes a missed configure deadline from transport failures.
var errConfigureTimeout = errors.New("timed out waiting for the surface configure")

// dispatchOneBefore is dispatchOne with a deadline; a timeout closes the
// connection so the pending read returns instead of leaking.
func (h *hostState) dispatchOneBefore(deadline time.Time) error {
	type msg struct {
		sender, opcode uint32
		fd             int
		data           []byte
		err            error
	}

	ctx := h.display.Context()
	ch := make(chan msg, 1)

	go func() {
		var m msg

		m.sender, m.opcode, m.fd, m.data, m.err = ctx.ReadMsg()

		ch <- m
	}()

	t := time.NewTimer(time.Until(deadline))

	defer t.Stop()

	select {
	case m := <-ch:
		if m.err != nil {
			closeFD(m.fd)

			return m.err
		}

		h.dispatchMsg(m.sender, m.opcode, m.fd, m.data)

		return nil
	case <-t.C:
		_ = ctx.Close()

		closeFD((<-ch).fd)

		return errConfigureTimeout
	}
}

// dispatchOne reads and dispatches one message (setup, before the reader).
func (h *hostState) dispatchOne() error {
	ctx := h.display.Context()

	sender, opcode, fd, data, err := ctx.ReadMsg()
	if err != nil {
		closeFD(fd)

		return err
	}

	h.dispatchMsg(sender, opcode, fd, data)

	return nil
}

// dispatchMsg routes one message; server-created data offers route by id.
func (h *hostState) dispatchMsg(sender, opcode uint32, fd int, data []byte) {
	ctx := h.display.Context()
	p := ctx.GetProxy(sender)

	if p != nil {
		if d, ok := p.(wl.Dispatcher); ok {
			if fd >= 0 && !ownsFD(p) {
				h.setPendingFD(fd)
			}

			safeDispatch(d, opcode, fd, data)

			return
		}
	}

	if b := h.srvBufs[sender]; b != nil {
		safeDispatch(b, opcode, fd, data)

		return
	}

	if offer := h.offers[sender]; offer != nil {
		safeDispatch(offer, opcode, fd, data)

		return
	}

	debugLog("event %d for unknown object %d", opcode, sender)

	if fd >= 0 {
		_ = unix.Close(fd)
	}
}

// ownsFD is true for proxies whose handler consumes the fd of its own message.
func ownsFD(p wl.Proxy) bool {
	switch p.(type) {
	case *wl.DataSource, *primary.PrimarySelectionSource:
		return true
	}

	return false
}

// setPendingFD remembers fd for the keymap, closing one it replaces.
func (h *hostState) setPendingFD(fd int) {
	if h.pendingFD >= 0 && h.pendingFD != fd {
		_ = unix.Close(h.pendingFD)
	}

	h.pendingFD = fd
}

// safeDispatch drops a malformed message instead of panicking on a short payload.
func safeDispatch(d wl.Dispatcher, opcode uint32, fd int, data []byte) {
	defer func() {
		if r := recover(); r != nil {
			debugLog("dropped malformed message %d: %v", opcode, r)

			if fd >= 0 {
				_ = unix.Close(fd)
			}
		}
	}()

	d.Dispatch(opcode, fd, data)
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

// Show unhides an open window and requests a full redraw.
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

// Close releases the Wayland surface and its resources.
func (w *Window) Close() {
	w.host.closeWindow(w)
}

// Free closes and unregisters the window and restores the previous host.
func (w *Window) Free() {
	if w == nil {
		return
	}

	w.Close()

	h := w.host
	if w.ctx != nil && w.ctx.Host == w {
		w.ctx.SetHost(w.prev)
	}

	h.initMu.Lock()

	for i, win := range h.windows {
		if win == w {
			h.windows = slices.Delete(h.windows, i, i+1)

			break
		}
	}

	h.initMu.Unlock()
	h.releaseIfIdle()
}

// IsOpen reports whether the window is open, including when hidden.
func (w *Window) IsOpen() bool {
	if w == nil {
		return false
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	return w.open
}

// SetTitle stores the title and updates the top-level surface if present.
func (w *Window) SetTitle(title string) {
	w.mu.Lock()

	open, tl := w.open, w.toplevel

	w.title = title
	w.mu.Unlock()

	if open && tl != nil {
		_ = writeString(tl, 2, title, -1) // set_title
	}
}

// SetSize resizes the window in logical pixels.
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

// GetSize returns the dimensions in physical pixels, or two zeros if closed.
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

// Raster returns the window's raster for drawing frames.
func (w *Window) Raster() *gpu.Raster {
	return w.raster
}

// Renderer is the window context's frame state.
func (w *Window) Renderer() *rasm.Renderer {
	return w.ctx.RD
}

// SetGPU asks for the GPU presenter: true follows RASM_GPU/SetRenderer (auto
// by default), false returns to software.
func (w *Window) SetGPU(on bool) error {
	w.mu.Lock()

	if on && !w.gpuForced {
		api, err := requestedRenderer(w.gpuDefault)
		if err != nil {
			w.mu.Unlock()

			return err
		}

		w.gpuAPI = api
		w.gpuForced = w.gpuDefault != ""
	}

	if !on {
		w.gpuAPI, w.gpuForced = selection.Software, false
	}

	w.gpu = w.gpuAPI != selection.Software
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()

	return nil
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
func (w *Window) GPU() bool {
	return w.vulkan() != nil
}

// Frames returns the number of frames rendered by this window.
func (w *Window) Frames() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.frames
}

// Handle returns the wl_surface ID or zero if there is no surface.
func (w *Window) Handle() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.surface == nil {
		return 0
	}

	return w.surface.ID()
}

// RenderNow draws a full frame immediately if the window is open and configured.
func (w *Window) RenderNow() error {
	w.mu.Lock()

	open, configured := w.open, w.configured
	if open && configured {
		w.full = true
	}

	w.mu.Unlock()

	if open && configured {
		_, err := w.host.renderWindow(w)

		return err
	}

	return nil
}

// SetVSync controls waiting for compositor frame callbacks, not buffer availability.
func (w *Window) SetVSync(on bool) bool {
	w.mu.Lock()

	w.unpaced = !on
	w.holdUntil = time.Time{}
	w.mu.Unlock()
	w.host.signal()

	return true
}

// VSync reports whether commits request compositor pacing.
func (w *Window) VSync() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return !w.unpaced
}

// RequestFrame schedules a frame and records the requested sync preference.
func (w *Window) RequestFrame(vsync bool) {
	w.mu.Lock()

	w.wantFrame = true
	w.frameVsync = vsync
	w.renderPending = true
	w.mu.Unlock()
	w.host.signal()
}

// SetProgress updates the open window's desktop job on the UI loop.
func (w *Window) SetProgress(state int, value float32) bool {
	return w.IsOpen() && w.job.Set(state, value)
}

// -- the loop --

func (h *hostState) runDeferred() {
	for len(h.deferred) > 0 {
		event := h.deferred[0]

		h.deferred = h.deferred[1:]

		event.run()
	}

	h.deferred = nil
}

// processQueue runs queued protocol callbacks.
func (h *hostState) processQueue() {
	for {
		h.runDeferred()

		select {
		case event := <-h.queue:
			event.run()
		default:
			return
		}
	}
}

// turn processes events, timers and pending frames.
func (h *hostState) turn(pump bool) error {
	h.turnMu.Lock()
	defer h.turnMu.Unlock()

	h.dispatchWake()
	h.processQueue()

	if err := h.err(); err != nil {
		return err
	}

	h.runRepeat()
	h.runDueTimers()

	now := time.Now()

	h.initMu.Lock()

	windows := append([]*Window(nil), h.windows...)
	h.initMu.Unlock()

	for _, win := range windows {
		win.mu.Lock()

		ready := win.open && win.frameReady() && !win.holdUntil.After(now)
		win.mu.Unlock()

		if ready {
			retry, err := h.renderWindow(win)
			if err != nil && !retry && (!pump || h.err() != nil) {
				return err
			}

			win.ctx.ReportRenderError(err)
		}
	}

	return h.err()
}

// Run processes the runtime's windows until Quit or the last window closes without keep-alive.
func (w *Window) Run() (err error) {
	h := w.host
	h.loopMu.Lock()

	if h.running {
		wait := h.waitRunning
		h.loopMu.Unlock()

		return wait()
	}

	h.running = true
	h.quit = false

	done := make(chan struct{})

	h.waitRunning = func() error {
		<-done

		return err
	}
	h.loopMu.Unlock()

	defer func() {
		h.loopMu.Lock()

		h.running = false
		h.waitRunning = nil

		close(done)
		h.loopMu.Unlock()
	}()

	for {
		open := h.openWindows()
		h.loopMu.Lock()

		quit := h.quit
		h.loopMu.Unlock()

		if quit || open == 0 && !h.runtime.KeepAlive() || h.err() != nil {
			return h.err()
		}

		h.waitForTurn()

		if err := h.turn(false); err != nil {
			return err
		}

		if stop := h.runtime.StopCheck(); stop != nil && stop() {
			return nil
		}
	}
}

func (h *hostState) waitForTurn() {
	if wait := h.nextWait(); wait < 0 {
		<-h.wake
	} else if wait > 0 {
		timer := time.NewTimer(wait)
		select {
		case <-h.wake:
		case <-timer.C:
		}

		timer.Stop()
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

// Pump processes pending work without blocking and returns the number of open windows.
func (w *Window) Pump() int {
	h := w.host
	if h.display == nil {
		return 0
	}

	w.ctx.ReportRenderError(h.turn(true))

	return h.openWindows()
}

func (h *hostState) openWindows() int {
	h.initMu.Lock()
	defer h.initMu.Unlock()

	return h.openCount
}

// Running reports whether a loop is active.
func (w *Window) Running() bool {
	return w.isRunning()
}

// Quit asks the shared Wayland event loop to stop.
func (w *Window) Quit() {
	w.host.quitLoop()
}

func (w *Window) frameReady() bool {
	if !w.renderPending || !w.configured || (!w.unpaced && w.frameCB != nil) {
		return false
	}

	if s := w.dma; s != nil && s.ready {
		return !w.gpu || s.w != w.w || s.h != w.h || s.acquire() >= 0
	}

	for i := range w.bufs {
		b := &w.bufs[i]
		if !b.busy || b.w != w.w || b.h != w.h {
			return true
		}
	}

	return false
}

// applyScale updates the surface for the output's integer buffer scale.
func (w *Window) applyScale(bscale int) {
	env := os.Getenv("RASM_UI_SCALE")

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

	uiScale := w.uiScale

	if !w.configured && w.designW > 0 {
		w.lw = max(1, int(float32(w.designW)*w.uiScale/float32(w.bscale)))
		w.lh = max(1, int(float32(w.designH)*w.uiScale/float32(w.bscale)))
	}

	w.w = max(1, int(math.Round(float64(w.lw)*float64(w.rscale))))
	w.h = max(1, int(math.Round(float64(w.lh)*float64(w.rscale))))
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.ctx.SetScale(uiScale)
	w.applyViewport()
}

// applyFractional is the fractional-scale path: raster pixels, logical destination.
func (w *Window) applyFractional(scale float32) {
	if !w.IsOpen() {
		return
	}

	env := os.Getenv("RASM_UI_SCALE")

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

	uiScale := w.uiScale

	if !w.configured && w.designW > 0 {
		w.lw = max(1, int(float32(w.designW)*w.uiScale/scale))
		w.lh = max(1, int(float32(w.designH)*w.uiScale/scale))
	}

	w.w = max(1, int(math.Round(float64(w.lw)*float64(scale))))
	w.h = max(1, int(math.Round(float64(w.lh)*float64(scale))))
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	w.ctx.SetScale(uiScale)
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

// configureSize applies the configured dimensions in logical units.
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

func (win *Window) configureSurface(xs *xdg.Surface, serial uint32) {
	win.mu.Lock()

	current := win.open && win.xdgSurface == xs
	win.mu.Unlock()

	if !current {
		return // the role went before the configure arrived
	}

	_ = xs.AckConfigure(serial)

	win.mu.Lock()

	win.configured = true
	win.renderPending = true
	win.mu.Unlock()
}

// setFrame requests server-side decorations unless the window uses client-side framing.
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

func (w *Window) isRunning() bool {
	h := w.host
	h.loopMu.Lock()
	defer h.loopMu.Unlock()

	return h.running
}

// Quit stops the current event loop.
func (r *Runtime) Quit() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.host != nil {
		r.host.quitLoop()
	}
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
	defer r.mu.Unlock()

	r.keepAlive = on
	if r.host != nil {
		r.host.signal()
	}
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

// WakeInit registers the UI loop callback for coalesced Wake requests.
func (r *Runtime) WakeInit(cb func()) bool {
	r.mu.Lock()

	r.wakeCB = cb
	r.mu.Unlock()

	return true
}

// Wake signals the event loop from any goroutine.
func (r *Runtime) Wake() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.wakePending = true
	if r.host != nil {
		r.host.signal()
	}
}

func (r *Runtime) state() *hostState {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.host == nil {
		r.host = &hostState{runtime: r, wake: make(chan struct{}, 1)}
		if r.wakePending {
			r.host.signal()
		}
	}

	return r.host
}

func (h *hostState) dispatchWake() {
	r := h.runtime
	r.mu.Lock()

	if !r.wakePending || r.host != h {
		r.mu.Unlock()

		return
	}

	r.wakePending = false

	cb := r.wakeCB
	r.mu.Unlock()

	if cb != nil {
		cb()
	}
}

func (h *hostState) quitLoop() {
	h.loopMu.Lock()

	h.quit = true
	h.loopMu.Unlock()
	h.signal()
}

func (h *hostState) releaseIfIdle() {
	h.initMu.Lock()
	defer h.initMu.Unlock()

	if len(h.windows) != 0 || h.runtime == nil {
		return
	}

	r := h.runtime
	r.mu.Lock()

	if r.host == h {
		r.host = nil
	}

	r.mu.Unlock()
	h.quitLoop()
	h.disconnect()
}

// -- display and registry --

// openDisplay connects once and binds the globals needed to create windows.
func (h *hostState) openDisplay() bool {
	h.syncMode = true

	display, err := wl.Connect("")
	if err != nil {
		h.setErr(fmt.Errorf("wayland: connect: %w", err))

		return false
	}

	h.display = display
	h.pendingFD = -1
	h.queue = make(chan queuedEvent, 256)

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
	registry.SetGlobalRemoveHandler(func(e wl.RegistryGlobalRemoveEvent) {
		h.removeOutput(e.Name)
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

	h.initInput()
	h.errMu.Lock()

	h.openErr = nil
	h.errMu.Unlock()

	return true
}

func (h *hostState) initInput() {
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
	for _, out := range h.outputs {
		h.cursorScale = max(h.cursorScale, out.scale)
	}

	h.repeatRate = 25
	h.repeatDelay = 600 * time.Millisecond
}

// roundtrip dispatches events until the display acknowledges the sync request.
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

// bindGlobal encodes wl_registry.bind with the interface length excluding padding.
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
	case "zwp_linux_dmabuf_v1":
		h.setupDmabuf(bind, version)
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
	default:
		h.bindInputGlobal(name, iface, version, bind)
	}
}

func (h *hostState) bindInputGlobal(name uint32, iface string, version uint32, bind func(wl.Proxy, string, uint32)) {
	switch iface {
	case "wl_output":
		h.bindOutput(name, version, bind)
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
	case "zwp_pointer_constraints_v1":
		h.constraints = constraints.NewPointerConstraints(h.display.Context())
		bind(h.constraints, iface, min(version, 1))
	case "zwp_relative_pointer_manager_v1":
		h.relative = relative.NewRelativePointerManager(h.display.Context())
		bind(h.relative, iface, min(version, 1))
	case "wl_seat":
		if h.seat != nil {
			return
		}

		obj := wl.NewSeat(h.display.Context())
		bind(obj, iface, min(version, 5))

		h.seat = obj
		h.setupSeat(version)
	case "wl_data_device_manager":
		obj := wl.NewDataDeviceManager(h.display.Context())
		bind(obj, iface, min(version, 3)) // set_actions needs v3

		h.dataManager = obj
		h.dataActions = version >= 3
	case "zwp_text_input_manager_v3":
		obj := textinput.NewTextInputManager(h.display.Context())
		bind(obj, iface, min(version, 1))

		h.textInputManager = obj
	case "zwp_primary_selection_device_manager_v1":
		obj := primary.NewPrimarySelectionDeviceManager(h.display.Context())
		bind(obj, iface, min(version, 1))

		h.primaryManager = obj
	}
}

func (h *hostState) bindOutput(name, version uint32, bind func(wl.Proxy, string, uint32)) {
	obj := wl.NewOutput(h.display.Context())
	out := &Output{name: name, version: min(version, 3), output: obj, scale: 1}
	bind(obj, "wl_output", out.version)

	h.outputs = append(h.outputs, out)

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

func (h *hostState) removeOutput(name uint32) {
	for i, out := range h.outputs {
		if out.name != name {
			continue
		}

		h.outputs = slices.Delete(h.outputs, i, i+1)

		if out.version >= 3 {
			_ = out.output.Release()
		} else {
			out.output.Context().Unregister(out.output)
		}

		return
	}
}
