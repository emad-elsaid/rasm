//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	stdcontext "context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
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

	if win.ctx != nil && win.ctx.OnHostClosed != nil {
		win.ctx.OnHostClosed()
	}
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
		ls, err := h.layerShell.getLayerSurface(win, surface, uint32(min(layer, 3)), appID)
		if err == nil {
			win.mu.Lock()

			win.layerSurf = ls
			win.mu.Unlock()

			_ = ls.setKeyboardInteractivity(uint32(min(max(keyboard, 0), 2)))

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

const errConfigureTimeout sentinel = "timed out waiting for the surface configure"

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

// ClipImage receives the first supported image representation without text conversion.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	h := w.host
	if h == nil || h.source != nil || h.offer == nil {
		return rasm.ClipboardImage{}, false
	}

	for _, mime := range []string{"image/png", "image/jpeg", "image/webp", "image/gif"} {
		if slices.Contains(h.offerMimes[h.offer.ID()], mime) {
			data, ok := w.readOffer(h.offer, 1, mime)
			if ok && len(data) > 0 {
				return rasm.ClipboardImage{MIME: mime, Data: data}, true
			}

			break
		}
	}

	return rasm.ClipboardImage{}, false
}

// ClipGet reads text from the Wayland clipboard.
func (w *Window) ClipGet() (string, bool) {
	h := w.host
	h.clipMu.Lock()

	own := h.source != nil
	text := h.clipText
	h.clipMu.Unlock()

	if own {
		return w.localOfferText(text)
	}

	return w.readOfferText(h.offer, 1, h.offerMime)
}

// ClipSet offers text on the Wayland clipboard.
func (w *Window) ClipSet(text string) {
	h := w.host
	if h.dataManager == nil || h.dataDevice == nil || len(text) > w.ClipboardBudget() {
		return
	}

	h.clipMu.Lock()

	h.clipText = text
	h.clipMu.Unlock()

	src, err := h.dataManager.CreateDataSource()
	if err != nil {
		return
	}

	src.SetSendHandler(func(e wl.DataSourceSendEvent) {
		h.clipMu.Lock()

		data := h.clipText
		h.clipMu.Unlock()
		sendAsync(e.Fd, data)
	})
	src.SetCancelledHandler(func(wl.DataSourceCancelledEvent) {
		h.post(func() {
			if h.source == src {
				h.source = nil
			}

			_ = src.Destroy()
		})
	})

	_ = writeString(src, 0, "text/plain;charset=utf-8", -1) // offer
	_ = writeString(src, 0, "UTF8_STRING", -1)
	_ = writeString(src, 0, "text/plain", -1)
	_ = h.dataDevice.SetSelection(src, h.lastSerial())

	if h.source != nil {
		_ = h.source.Destroy()
	}

	h.source = src
	// the same text becomes the primary selection, a separate channel
	h.primarySet(text)
}

// SetCursor selects the pointer shape for this window.
func (w *Window) SetCursor(c int) {
	w.mu.Lock()

	w.cursor = c
	w.mu.Unlock()
	w.host.applyCursor(w)
}

// GPUZeroCopy reports whether frames reach the compositor through dmabuf.
func (w *Window) GPUZeroCopy() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.zeroCopy
}

// GPUInfo describes the attached presenter and how its frames are presented.
func (w *Window) GPUInfo() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.vkBack == nil {
		return "software"
	}

	return w.vkInfo + "; " + w.dmaInfo
}

// DragStart is wl_data_device.start_drag for the window's surface: offers
// text and/or text/uri-list. The serial is the last input event's, as the
// protocol requires; without one the compositor refuses the drag.
func (w *Window) DragStart(text string, uris []string) bool {
	if w == nil || (text == "" && len(uris) == 0) {
		return false
	}

	h := w.host
	if h == nil || h.dataManager == nil || h.dataDevice == nil {
		return false
	}

	w.mu.Lock()

	open, surface := w.open, w.surface
	w.mu.Unlock()

	serial := h.lastSerial()
	if !open || surface == nil || serial == 0 {
		return false
	}

	src, err := h.dataManager.CreateDataSource()
	if err != nil {
		return false
	}

	h.offerDrag(src, text, uris)

	if err := h.dataDevice.StartDrag(src, surface, nil, serial); err != nil {
		_ = src.Destroy()

		return false
	}

	h.setDragSource(src, w)

	return true
}

// SetDragHandler installs the destination callback; nil clears it.
func (w *Window) SetDragHandler(fn func(DragEvent)) {
	w.mu.Lock()

	w.onDrag = fn
	w.mu.Unlock()
}

// LockPointer returns an unlock function reporting whether the compositor activated the lock.
func (w *Window) LockPointer(x, y int) func() bool {
	h := w.host
	if h.constraints == nil || h.relative == nil || h.pointer == nil || h.pointerWin != w {
		return nil
	}

	if w.pointerLock != nil || w.surface == nil {
		return nil
	}

	// Use a one-shot compositor lock.
	ptr := &wl.Pointer{}
	ptr.SetContext(h.display.Context())
	ptr.SetID(h.pointer.ID())

	rel, err := h.relative.GetRelativePointer(ptr)
	if err != nil {
		return nil
	}

	lock, err := h.constraints.LockPointer(w.surface, ptr, nil, uint32(constraints.PointerConstraintsLifetimeOneshot))
	if err != nil {
		_ = rel.Destroy()

		return nil
	}

	w.pointerLock = lock
	h.bindPointerLock(w, lock, rel)

	return func() bool {
		scale := w.surfacePx(1)
		active := w.locked && scale > 0

		if active {
			_ = lock.SetCursorPositionHint(float64(x)/scale, float64(y)/scale)
			_ = w.surface.Commit()
			h.px, h.py = float64(x), float64(y)
		}

		w.pointerLock, w.locked = nil, false
		_ = lock.Destroy()
		_ = rel.Destroy()

		return active
	}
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
	if r == nil || r == w.raster {
		return w.host.presentRaster(w, false)
	}

	return nil
}

// After schedules f on the loop after delay, returning nil if f is nil.
func (w *Window) After(delay time.Duration, f func()) rasm.Timer {
	if f == nil {
		return nil
	}

	w.mu.Lock()

	idx := w.freeTimer()
	w.nextHostTimer--

	key := w.nextHostTimer

	w.timers[idx] = windowTimer{id: key, due: time.Now().Add(max(0, delay)), fn: f}
	w.mu.Unlock()
	w.host.signal()

	return timerHandle{w: w, key: key}
}

// Timer schedules a one-shot event after delay and returns its positive ID.
func (w *Window) Timer(delay time.Duration) int {
	w.mu.Lock()

	idx := w.freeTimer()
	id := w.nextTimer
	w.nextTimer++

	w.timers[idx] = windowTimer{id: id, due: time.Now().Add(max(0, delay))}
	w.mu.Unlock()
	w.host.signal()

	return id
}

// CancelTimer cancels a pending timer by ID and ignores unknown IDs.
func (w *Window) CancelTimer(id int) {
	w.mu.Lock()

	for i := range w.timers {
		if w.timers[i].id == id {
			w.timers[i] = windowTimer{}
		}
	}

	w.mu.Unlock()
}

// WM applies supported window requests, including size limits, state changes and interactive moves.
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

	switch key {
	case "state":
		w.host.setHidden(w, a == 2) // 2: withdrawn
	case "layer":
		w.changeLayer(a, b)

	case "anchor":
		w.changeAnchor(a, b)

	case "override":
		w.mu.Lock()

		w.frameless = a != 0
		w.mu.Unlock()

		if w.decoration != nil {
			w.setFrame()
		}
	case "move":
		buttons := w.host.buttons
		if tl != nil && w.host.seat != nil {
			_ = tl.Move(w.host.seat, w.host.lastSerial())
			if buttons&rasm.Button1 != 0 { // the compositor has the pointer
				w.host.buttons &^= rasm.Button1
				rasm.CancelPress(w.ctx, 0)
			}
		}
	case "transparent":
		w.changeTransparency(a != 0)
	}

	if tl == nil {
		return
	}

	applyToplevel(tl, key, a, b, rscale)
}

// WMGet queries screen size, scale, surface-relative pointer position, layer or state.
func (w *Window) WMGet(key string) (float64, float64, bool) {
	switch key {
	case "screen":
		if w == nil || w.host == nil || len(w.host.outputs) == 0 {
			return 0, 0, false
		}

		return float64(w.host.outputs[0].w), float64(w.host.outputs[0].h), true
	case "scale":
		if w == nil {
			return 1, 1, true
		}

		w.mu.Lock()

		scale := w.uiScale
		w.mu.Unlock()

		return float64(scale), float64(scale), true
	case "pointer": // Wayland gives no global position: the window's own
		if w == nil || w.host == nil || w.host.pointerWin == nil {
			return 0, 0, false
		}

		return w.host.px, w.host.py, true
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
		if w != nil && w.host != nil && w.host.layerShell != nil {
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
		_ = xs.SetWindowGeometry(0, 0, coordinate(lw), coordinate(lh))
	}

	if w.viewport == nil || w.surface == nil {
		return
	}

	if fracUsed {
		_ = w.surface.SetBufferScale(1)
		_ = w.viewport.SetDestination(coordinate(lw), coordinate(lh))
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

func (win *Window) recordDamage(b *Buf, frameAll bool, rects [][4]int) {
	b.resetMiss(false)

	b.valid = true
	b.busy = true

	for i := range win.bufs {
		o := &win.bufs[i]
		if o == b {
			continue
		}

		if frameAll {
			o.resetMiss(true)
		} else {
			o.addMiss(rects)
		}
	}

	win.mu.Lock()

	win.lastBuf = 0
	if &win.bufs[1] == b {
		win.lastBuf = 1
	}

	win.mu.Unlock()
}

func (w *Window) localOfferText(text string) (string, bool) {
	if len(text) > w.ClipboardBudget() {
		return "", false
	}

	return text, true
}

// readOfferText receives one mime type from an offer into a pipe.
func (w *Window) readOfferText(offer wl.Proxy, opcode uint32, mime string) (string, bool) {
	data, ok := w.readOffer(offer, opcode, mime)

	return hostutil.ClipSanitize(string(data)), ok
}

func (w *Window) readOffer(offer wl.Proxy, opcode uint32, mime string) ([]byte, bool) {
	if offer == nil || mime == "" {
		return nil, false
	}

	var fds [2]int

	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		return nil, false
	}

	err := writeString(offer, opcode, mime, fds[1])

	_ = unix.Close(fds[1])

	defer func() { _ = unix.Close(fds[0]) }()

	if err != nil {
		return nil, false
	}

	return w.readOfferPipe(fds[0])
}

func (w *Window) readOfferPipe(fd int) ([]byte, bool) {
	if fd < 0 || fd > math.MaxInt32 {
		return nil, false
	}

	var out []byte

	buf := make([]byte, 4096)

	limit := w.ClipboardBudget()

	deadline := time.Now().Add(w.ClipboardTimeout())
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil, false
		}

		pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(pfd, int(left/time.Millisecond)+1)

		if err == unix.EINTR {
			continue
		}

		if err != nil || n <= 0 {
			return nil, false
		}

		nr, err := unix.Read(fd, buf)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}

		if err != nil {
			return nil, false
		}

		if nr == 0 {
			return out, true
		}

		if nr > limit-len(out) {
			return nil, false
		}

		out = append(out, buf[:nr]...)
	}
}

// dragEmit runs the destination callback on the loop.
func (w *Window) dragEmit(e DragEvent) {
	w.mu.Lock()

	fn := w.onDrag
	w.mu.Unlock()

	if fn != nil {
		fn(e)
	} else if e.Phase == DragDrop && len(e.URIs) != 0 {
		w.ctx.DropFiles(int(w.surfacePx(e.X)), int(w.surfacePx(e.Y)), localFiles(e.URIs))
	}
}

// vulkan returns the attached readback presenter.
func (w *Window) vulkan() gpuFrameSource {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.vkBack
}

// syncVulkanPlan reports whether an attach failure allows automatic software fallback.
func (w *Window) syncVulkanPlan(
	candidates []selection.RendererOption,
	makePresenter func(int, int) (gpuFrameSource, error),
) (bool, error) {
	w.mu.Lock()

	want := w.gpu && w.open
	api, forced := w.gpuAPI, w.gpuForced
	w.mu.Unlock()

	attached := w.vulkan()
	if !want {
		if attached != nil {
			w.teardownVulkan()
		}

		return false, nil
	}

	w.mu.Lock()

	r := w.raster
	w.mu.Unlock()

	if r == nil {
		return false, nil
	}

	plan, explicit, err := rendererPlan(api, forced, candidates)
	if err != nil {
		w.failRenderer(err)

		return false, err
	}

	if len(plan) == 0 || plan[0].Name != selection.Vulkan {
		w.mu.Lock()

		w.gpu = false
		w.mu.Unlock()

		if attached != nil {
			w.teardownVulkan()
		}

		return false, nil
	}

	if attached != nil {
		return false, nil
	}

	ww, hh := max(1, r.Width()), max(1, r.Height())
	if err := w.setupVulkanWith(ww, hh, makePresenter); err != nil {
		w.failRenderer(err)

		return !explicit, err
	}

	return false, nil
}

// setupVulkanWith creates the headless presenter and attaches its sink to
// the raster; a nil constructor uses the real Vulkan backend.
func (w *Window) setupVulkanWith(ww, hh int, makePresenter func(int, int) (gpuFrameSource, error)) error {
	if makePresenter == nil {
		makePresenter = func(ww, hh int) (gpuFrameSource, error) {
			return vulkan.NewWithConfig(vulkan.Config{Width: ww, Height: hh})
		}
	}

	back, err := makePresenter(ww, hh)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoVulkanPresenter, err)
	}

	if back == nil {
		return fmt.Errorf("%w: nil presenter", ErrNoVulkanPresenter)
	}

	w.renderMu.Lock()
	w.mu.Lock()

	w.vkBack = back
	w.full = true
	w.dmaOff = false
	w.dmaInfo = ""
	w.mu.Unlock()

	w.raster.AttachSink(w.presentationSink(back.Sink()))
	w.raster.Invalidate()
	w.renderMu.Unlock()

	if b, ok := back.(*vulkan.Backend); ok {
		w.mu.Lock()

		w.vkInfo = b.Info().String()
		w.mu.Unlock()
		debugLog("Vulkan presenter: %s", b.Info())
	}

	return nil
}

func (w *Window) presentationSink(sink gpu.Sink) gpu.Sink {
	f, ok := sink.(*gpu.FuncSink)
	if !ok || f == nil {
		return sink
	}

	local := *f

	local.BeginFrameFunc = func(width, height int) {
		if s := w.dma; s != nil && s.ready {
			s.prepareDamage(w.ctx)
		}

		f.BeginFrame(width, height)
	}

	return &local
}

// failRenderer returns to software outside the presentation lock.
func (w *Window) failRenderer(err error) {
	w.teardownVulkan()
	w.gpuFailed(err)
}

// detachVulkanLocked drops the sink and closes the presenter. The caller
// holds renderMu.
func (w *Window) detachVulkanLocked() {
	w.mu.Lock()

	back := w.vkBack

	w.vkBack = nil

	r := w.raster
	w.mu.Unlock()

	if back == nil {
		return
	}

	if r != nil {
		r.DetachSink()
		r.Invalidate()
	}

	w.host.dmaFree(w, back)
	back.Close()
}

// teardownVulkan is detachVulkanLocked for callers outside the present path.
func (w *Window) teardownVulkan() {
	w.renderMu.Lock()
	defer w.renderMu.Unlock()

	w.detachVulkanLocked()
}

// gpuFailed schedules a full software repaint.
func (w *Window) gpuFailed(err error) {
	w.mu.Lock()

	w.gpu = false
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	debugLog("Vulkan present failed: %v", err)
}

// surfacePx converts a surface-local coordinate to raster pixels.
func (w *Window) surfacePx(v float64) float64 {
	w.mu.Lock()

	s := float64(w.rscale)
	w.mu.Unlock()

	return v * s
}

func (w *Window) relativeMotion(dx, dy float64) {
	h := w.host
	scale := w.surfacePx(1)

	h.px += dx * scale
	h.py += dy * scale
	w.ctx.Motion(int(h.px), int(h.py), h.modsNow())
}

// layerPlace applies the surface size, anchors and exclusive zone.
func (w *Window) layerPlace() {
	w.mu.Lock()

	ls := w.layerSurf
	a, lw, lh, exclusive := w.anchor, w.lw, w.lh, w.exclusive
	w.mu.Unlock()

	if ls == nil {
		return
	}

	ww, hh := layerSize(a, lw, lh)

	_ = ls.setSize(ww, hh)
	_ = ls.setAnchor(uint32(a & 15))
	_ = ls.setExclusiveZone(coordinate(exclusive))
}

// freeTimer reuses an idle slot or grows the timer list while mu is held.
func (w *Window) freeTimer() int {
	for i := range w.timers {
		if w.timers[i].id == 0 {
			return i
		}
	}

	w.timers = append(w.timers, windowTimer{})

	return len(w.timers) - 1
}

func (w *Window) changeTransparency(want bool) {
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

func (w *Window) changeAnchor(a, b float64) {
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
}

func (w *Window) changeLayer(a, b float64) {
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
	return writeArgs(h.registry, name, iface, version, obj.ID())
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

func (h *hostState) bufferRelease(win *Window, b *wl.Buffer) {
	h.post(func() {
		win.mu.Lock()

		win.holdUntil = time.Time{}
		win.mu.Unlock()

		if d := win.dma; d != nil {
			for i := range d.bufs {
				if d.bufs[i] == b {
					d.busy[i] = false
				}
			}
		}

		for i := range win.bufs {
			if win.bufs[i].buffer == b {
				win.bufs[i].busy = false
			}
		}
	})
}

func (h *hostState) bufCreate(win *Window, w, hgt int) (Buf, error) {
	if w <= 0 || hgt <= 0 || w > math.MaxInt32/4/hgt {
		return Buf{}, unix.EINVAL
	}

	stride := w * 4
	size := stride * hgt

	fd, err := unix.MemfdCreate("rasm-shm", unix.MFD_CLOEXEC)
	if err != nil {
		return Buf{}, err
	}

	ok := false

	defer func() {
		if !ok {
			_ = unix.Close(fd)
		}
	}()

	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		return Buf{}, err
	}

	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return Buf{}, err
	}

	pool, err := h.shm.CreatePool(fd, coordinate(size))
	if err != nil {
		_ = unix.Munmap(data)

		return Buf{}, err
	}

	// ARGB8888 is premultiplied: the raster's frame when it keeps alpha
	format := uint32(wl.ShmFormatXrgb8888)
	if win.raster.Alpha() {
		format = uint32(wl.ShmFormatArgb8888)
	}

	// CreateBuffer(offset, width, height, stride, format)
	buf, err := pool.CreateBuffer(0, coordinate(w), coordinate(hgt), coordinate(stride), format)

	_ = pool.Destroy()
	_ = unix.Close(fd)
	ok = true

	if err != nil {
		_ = unix.Munmap(data)

		return Buf{}, err
	}

	buf.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, buf) })

	return Buf{buffer: buf, data: data, size: size, w: w, h: hgt}, nil
}

// bufAcquire obtains a correctly sized buffer not held by the compositor.
func (h *hostState) bufAcquire(win *Window, w, hgt int) (*Buf, error) {
	for i := range win.bufs { // a new size drops the old buffers
		b := &win.bufs[i]
		if b.buffer != nil && (b.w != w || b.h != hgt) {
			b.destroy()
		}
	}

	for i := range win.bufs {
		b := &win.bufs[i]
		if b.buffer == nil {
			created, err := h.bufCreate(win, w, hgt)
			if err != nil {
				return nil, err
			}

			*b = created
		}

		if !b.busy {
			return b, nil
		}
	}

	return nil, nil
}

// present copies the damaged regions or the full frame into b and commits it.
func (h *hostState) present(win *Window, b *Buf, all bool) error {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()

	w := win.raster.Width()
	hgt := win.raster.Height()

	var rects [][4]int

	if !all {
		rects = win.raster.Damage()
	}

	frameAll := damageIsFull(rects, all, w, hgt)
	full := needsFullCopy(b, frameAll)

	if back := win.vulkan(); back != nil {
		if err := b.readFrame(back, rects, full); err != nil {
			win.detachVulkanLocked()
			win.gpuFailed(err)

			return err
		}
	} else {
		full = blitDamage(b, win.raster.Pixels(), w, hgt, rects, full)
	}

	n := len(rects)

	if full {
		if err := win.surface.DamageBuffer(0, 0, coordinate(w), coordinate(hgt)); err != nil {
			h.setErr(err)

			return err
		}
	}

	for i := 0; !full && i < n; i++ {
		r := rects[i]
		if err := win.surface.DamageBuffer(
			coordinate(r[0]),
			coordinate(r[1]),
			coordinate(r[2]),
			coordinate(r[3]),
		); err != nil {
			h.setErr(err)

			return err
		}
	}

	if err := h.commit(win, b.buffer); err != nil {
		h.setErr(err)

		return err
	}

	win.recordDamage(b, frameAll, rects)

	return nil
}

func (h *hostState) requestFrameCallback(win *Window) (bool, error) {
	if !win.VSync() || win.frameCB != nil {
		return false, nil
	}

	cb, err := win.surface.Frame()
	if err != nil {
		return false, err
	}

	win.frameCB = cb
	cb.SetDoneHandler(func(wl.CallbackDoneEvent) {
		h.post(func() { h.frameDone(win, cb) })
	})

	return true, nil
}

// commit requests pacing when enabled, sets the scale and commits the buffer.
func (h *hostState) commit(win *Window, buffer *wl.Buffer) error {
	if _, err := h.requestFrameCallback(win); err != nil {
		return err
	}

	win.mu.Lock()

	bscale, fracUsed := win.bscale, win.fracUsed
	win.mu.Unlock()

	if fracUsed {
		bscale = 1
	}

	if err := win.surface.SetBufferScale(int32(bscale)); err != nil {
		return err
	}

	if err := win.surface.Attach(buffer, 0, 0); err != nil {
		return err
	}

	return win.surface.Commit()
}

// presentRaster presents the window's current raster damage, acquiring a buffer.
func (h *hostState) presentRaster(win *Window, all bool) error {
	win.mu.Lock()

	open, configured := win.open, win.configured
	win.mu.Unlock()

	if !open || !configured {
		return nil
	}

	if err := h.err(); err != nil {
		return err
	}

	rw, rh := win.raster.Width(), win.raster.Height()

	b, err := h.bufAcquire(win, max(1, rw), max(1, rh))
	if err != nil {
		return err
	}

	if b == nil {
		win.mu.Lock()

		win.renderPending = true
		win.mu.Unlock()

		return nil
	}

	return h.present(win, b, all)
}

func (h *hostState) selectOffer(offer *wl.DataOffer) {
	if h.offer != nil && h.offer != offer {
		h.forgetOffer(h.offer)
	}

	h.offer = offer
	h.offerMime = ""

	if offer == nil {
		h.pendingOffer = nil

		return
	}

	for _, mime := range h.offerMimes[offer.ID()] {
		switch mime {
		case "text/plain;charset=utf-8", "UTF8_STRING", "text/plain":
			h.offerMime = mime

			return
		}
	}
}

// applyCursor selects a pointer shape or a themed cursor.
func (h *hostState) applyCursor(win *Window) {
	if h.pointer == nil || h.pointerWin != win {
		return
	}

	win.mu.Lock()

	c := rasm.ClampI(win.cursor, 0, 12)
	win.mu.Unlock()

	if c == rasm.CursorNone {
		_ = h.pointer.SetCursor(h.pointerSerial, nil, 0, 0)

		return
	}

	if h.ensureCursorShape() {
		if err := h.cursorShapeDev.SetShape(h.pointerSerial, cursorShapeFor(c)); err != nil {
			debugLog("cursor shape: %v", err)
		}

		return
	}

	if !h.cursorThemeEnsure() {
		return
	}

	cur := h.cursorTheme.GetCursor(hostutil.CursorFor(c).Wayland)
	if cur == nil || len(cur.Images) == 0 {
		return
	}

	image := cur.Images[0]
	if image.Width > math.MaxInt32 || image.Height > math.MaxInt32 || image.HotspotX > math.MaxInt32 ||
		image.HotspotY > math.MaxInt32 {
		return
	}

	scale := coordinate(h.cursorScale)

	buf, err := image.GetBuffer()
	if err != nil {
		return
	}

	_ = h.cursorSurface.SetBufferScale(scale)
	_ = h.cursorSurface.Attach(buf, 0, 0)
	_ = h.cursorSurface.DamageBuffer(0, 0, int32(image.Width), int32(image.Height))
	_ = h.cursorSurface.Commit()
	_ = h.pointer.SetCursor(h.pointerSerial, h.cursorSurface,
		int32(image.HotspotX)/scale, int32(image.HotspotY)/scale)
}

func (h *hostState) cursorThemeEnsure() bool {
	if h.cursorTheme != nil {
		return h.cursorSurface != nil
	}

	size := 24

	if v := os.Getenv("XCURSOR_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			size = n
		}
	}

	theme, err := cursor.LoadTheme(os.Getenv("XCURSOR_THEME"), size*h.cursorScale, h.shm)
	if err != nil {
		debugLog("cursor theme: %v", err)

		return false
	}

	h.cursorTheme = theme

	s, err := h.compositor.CreateSurface()
	if err == nil {
		h.cursorSurface = s
	}

	return h.cursorTheme != nil && h.cursorSurface != nil
}

// ensureCursorShape binds a cursor shape device to the pointer.
func (h *hostState) ensureCursorShape() bool {
	if h.cursorShapeDev != nil {
		return true
	}

	if h.cursorShapeManager == nil || h.pointer == nil || h.display == nil {
		return false
	}

	dev := &cursorShapeDevice{}
	h.display.Context().Register(dev)

	// get_pointer(new_id, pointer)
	if err := writeIDs(h.cursorShapeManager, 1, dev.ID(), h.pointer.ID()); err != nil {
		debugLog("cursor shape device: %v", err)

		return false
	}

	h.cursorShapeDev = dev

	return true
}

func (h *hostState) dmabufOffer() dmabufOffer {
	d := h.dmabuf
	if d.feedback != nil {
		if main, ok := d.feedback.mainDevice(); ok {
			return dmabufOffer{Main: main, HasMain: true, Tranches: d.feedback.trancheList()}
		}
	}

	return dmabufOffer{Tranches: []dmabufTranche{{Formats: h.dmabufFormats()}}}
}

// dmaEnsure returns the ready dmabuf set for a w x h frame, or nil to present through readback.
func (h *hostState) dmaEnsure(win *Window, w, hgt int) *dmabufSet {
	src, _ := win.vulkan().(dmabufSource)
	if src == nil || win.dmaOff {
		return nil
	}

	switch {
	case os.Getenv(dmabufEnv) == "0":
		h.dmaOffFor(win, src, errDmabufDisabled)

		return nil
	case h.dmabuf == nil:
		h.dmaOffFor(win, src, errNoDmabufGlobal)

		return nil
	}

	if err := h.err(); err != nil {
		h.dmaDemote(win, err)

		return nil
	}

	s := win.dma
	if s != nil && (s.w != w || s.h != hgt) {
		h.dmaFree(win, src)

		s = nil
	}

	if s == nil {
		h.dmaStart(win, src, w, hgt)

		s = win.dma
	}

	if s != nil && !s.ready && win.Frames() == 0 {
		h.waitFirstDmabuf(win, s)
	}

	if s == nil || !s.ready {
		return nil
	}

	return s
}

// waitFirstDmabuf dispatches only buffer replies so RenderNow cannot reenter application callbacks.
func (h *hostState) waitFirstDmabuf(win *Window, s *dmabufSet) {
	timer := time.NewTimer(dmabufNegotiationTimeout)
	defer timer.Stop()

	for win.dma == s && !s.ready {
		select {
		case event := <-h.queue:
			if event.sender != 0 {
				if p, ok := h.display.Context().GetProxy(event.sender).(*dmabufParams); ok && p.probe == s {
					event.run()

					continue
				}
			}

			h.deferred = append(h.deferred, event)
		case <-timer.C:
			debugLog("first dmabuf pending; using readback until the compositor replies")

			return
		case <-h.readerDone:
			return
		}
	}
}

func (h *hostState) dmaStart(win *Window, src dmabufSource, w, hgt int) {
	vkDevs := []uint64(nil)
	if p, r, ok := src.DrmDevices(); ok {
		vkDevs = slices.DeleteFunc([]uint64{p, r}, func(d uint64) bool { return d == 0 })
	}

	mods, match, err := dmabufNegotiate(h.dmabufOffer(), src.DmabufFormats(), vkDevs)
	if err != nil {
		h.dmaOffFor(win, src, err)

		return
	}

	s := &dmabufSet{w: w, h: hgt, cands: mods, match: match, last: -1}

	win.dma = s
	h.dmaTry(win, src, s)
}

// dmaTry starts the next candidate modifier, or gives up when none is left.
func (h *hostState) dmaTry(win *Window, src dmabufSource, s *dmabufSet) {
	for len(s.cands) > 0 {
		mod := s.cands[0]

		s.cands = s.cands[1:]

		if h.dmaCreate(win, src, s, mod) {
			return
		}
	}

	h.dmaOffFor(win, src, errProbeFailed)
}

// dmaCreate exports images for mod and sends the async creates; false when Vulkan refuses.
func (h *hostState) dmaCreate(win *Window, src dmabufSource, s *dmabufSet, mod uint64) bool {
	imgs, err := src.NewDmabufImages(s.w, s.h, dmabufBuffers, drmFormatARGB8888, []uint64{mod})
	if err != nil {
		debugLog("dmabuf images for modifier %#x: %v", mod, err)

		return false
	}

	defer func() {
		for _, img := range imgs {
			for _, p := range img.Planes {
				_ = unix.Close(p.FD)
			}
		}
	}()

	if len(imgs) == 0 || imgs[0].Modifier != mod {
		src.FreeDmabufImages()

		return false
	}

	s.mod, s.failed = mod, false
	s.bufs = make([]*wl.Buffer, len(imgs))
	s.busy = make([]bool, len(imgs))

	s.pending, s.creating = len(imgs), true
	for i, img := range imgs {
		done := func(b *wl.Buffer, ok bool) { h.dmaCreated(win, src, s, i, b, ok) }
		if win.rejectModifier != nil && win.rejectModifier(mod) {
			done(nil, false)

			continue
		}

		planes := make([]dmabufPlane, len(img.Planes))
		for j, p := range img.Planes {
			planes[j] = dmabufPlane{FD: p.FD, Offset: p.Offset, Stride: p.Stride}
		}

		if err := h.dmabufCreateAsync(s, drmFormatARGB8888, mod, planes, done); err != nil {
			debugLog("dmabuf create: %v", err)
			done(nil, false)
		}
	}

	s.creating = false
	if s.pending == 0 {
		h.dmaFinish(win, src, s)
	}

	return true
}

func (h *hostState) dmaCreated(win *Window, src dmabufSource, s *dmabufSet, i int, b *wl.Buffer, ok bool) {
	if win.dma != s { // freed while the request was in flight
		h.dmabufBufDestroy(b)

		return
	}

	if ok {
		s.bufs[i] = b
		b.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, b) })
	} else {
		s.failed = true
	}

	s.pending--
	if s.pending == 0 && !s.creating {
		h.dmaFinish(win, src, s)
	}
}

func (h *hostState) dmaFinish(win *Window, src dmabufSource, s *dmabufSet) {
	if s.failed {
		debugLog("compositor rejected dmabuf modifier %#x", s.mod)

		for _, b := range s.bufs {
			h.dmabufBufDestroy(b)
		}

		s.bufs = nil

		src.FreeDmabufImages()
		h.dmaTry(win, src, s)

		return
	}

	s.ready = true
	for i := range s.missed {
		s.missed[i] = rasm.R(0, 0, s.w, s.h)
	}

	for i := range win.bufs {
		win.bufs[i].destroy()
	}

	info := fmt.Sprintf("zero-copy dmabuf ARGB8888 modifier %#x device match %s", s.mod, s.match)

	win.mu.Lock()

	win.zeroCopy, win.dmaInfo = true, info
	if win.frames > 0 {
		win.full, win.renderPending = true, true
	}

	win.mu.Unlock()
	debugLog("%s", info)
	h.signal()
}

// dmaFree destroys the wl_buffers, then frees the images; idempotent.
func (h *hostState) dmaFree(win *Window, back gpuFrameSource) {
	if s := win.dma; s != nil {
		win.dma = nil

		for _, b := range s.bufs {
			h.dmabufBufDestroy(b)
		}
	}

	if src, ok := back.(dmabufSource); ok {
		src.FreeDmabufImages()
	}

	win.mu.Lock()

	if win.zeroCopy {
		win.full = true
	}

	win.zeroCopy = false
	win.mu.Unlock()
}

// dmaOffFor ends zero-copy for this presenter without it being an error.
func (h *hostState) dmaOffFor(win *Window, src dmabufSource, reason error) {
	h.dmaFree(win, src)

	info := "readback (" + reason.Error() + ")"

	win.mu.Lock()

	win.dmaOff, win.dmaInfo = true, info
	win.mu.Unlock()
	debugLog("%s", info)
}

// dmaDemote schedules a full readback frame after a zero-copy failure.
func (h *hostState) dmaDemote(win *Window, err error) {
	h.dmaFree(win, win.vulkan())
	win.mu.Lock()

	win.dmaOff = true
	win.dmaInfo = "readback (zero-copy failed: " + err.Error() + ")"
	win.full, win.renderPending = true, true
	win.mu.Unlock()
	debugLog("%s", win.dmaInfo)
}

// presentDmabuf attaches the image just rendered into buffer i.
func (h *hostState) presentDmabuf(win *Window, s *dmabufSet, i int) error {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()

	src, _ := win.vulkan().(dmabufSource)
	win.mu.Lock()

	surface := win.surface
	win.mu.Unlock()

	if src == nil || surface == nil {
		return nil
	}

	if err := src.Err(); err != nil {
		h.dmaDemote(win, err)

		return err
	}

	changed := s.changed
	if err := surface.DamageBuffer(
		coordinate(changed.Xmin),
		coordinate(changed.Ymin),
		coordinate(changed.W()),
		coordinate(changed.H()),
	); err != nil {
		h.setErr(err)

		return err
	}

	if err := h.commit(win, s.bufs[i]); err != nil {
		h.setErr(err)

		return err
	}

	for i := range win.bufs { // shm buffers are stale after a dmabuf frame
		win.bufs[i].resetMiss(true)
	}

	s.busy[i], s.last = true, i
	s.recordDamage(i, changed)
	win.mu.Lock()

	win.lastBuf = i
	win.mu.Unlock()

	return nil
}

// setupDmabuf binds zwp_linux_dmabuf_v1 (v2+) and asks v4 for default feedback.
func (h *hostState) setupDmabuf(bind func(wl.Proxy, string, uint32), version uint32) {
	if version < 2 {
		return
	}

	d := &dmabufGlobal{h: h, version: min(version, 4)}
	h.display.Context().Register(d)
	bind(d, "zwp_linux_dmabuf_v1", d.version)

	h.dmabuf = d
	if d.version >= 4 {
		fb := newDmabufFeedback(h)
		h.display.Context().Register(fb)

		if err := writeIDs(d, 2, fb.ID()); err != nil { // get_default_feedback
			debugLog("dmabuf feedback: %v", err)
			h.display.Context().Unregister(fb)

			return
		}

		d.feedback = fb
	}
}

// dmabufFormats lists ARGB8888/XRGB8888 and their modifiers, preferred first.
func (h *hostState) dmabufFormats() []dmabufFormat {
	d := h.dmabuf
	if d == nil {
		return nil
	}

	if d.feedback != nil {
		if f, ok := d.feedback.formats(); ok {
			return renderableDmabuf(f)
		}
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	return renderableDmabuf(d.formats)
}

// dmabufMainDevice is the compositor's main dev_t (v4 feedback only).
func (h *hostState) dmabufMainDevice() (uint64, bool) {
	if h.dmabuf == nil || h.dmabuf.feedback == nil {
		return 0, false
	}

	return h.dmabuf.feedback.mainDevice()
}

// dmabufCreate wraps dmabuf planes into a wl_buffer; the fds stay the caller's and the caller sets the release handler.
func (h *hostState) dmabufCreate(w, hgt int, fourcc uint32, modifier uint64, planes []dmabufPlane) (*wl.Buffer, error) {
	d := h.dmabuf
	switch {
	case d == nil:
		return nil, errors.New("wayland: no linux-dmabuf")
	case w <= 0 || hgt <= 0 || w > math.MaxInt32 || hgt > math.MaxInt32:
		return nil, fmt.Errorf("wayland: bad dmabuf size %dx%d", w, hgt)
	case len(planes) == 0 || len(planes) > dmabufMaxPlanes:
		return nil, fmt.Errorf("wayland: bad dmabuf plane count %d", len(planes))
	}

	ctx := d.Context()
	p := &dmabufParams{h: h}
	ctx.Register(p)

	defer func() {
		_ = writeIDs(p, 0) // destroy
		ctx.Unregister(p)
	}()

	if err := ctx.WriteMsg(encodeDmabufCreateParams(d.ID(), p.ID()), nil); err != nil {
		return nil, err
	}

	for i, pl := range planes {
		if err := ctx.WriteMsg(encodeDmabufAdd(p.ID(), uint32(i), pl, modifier), unix.UnixRights(pl.FD)); err != nil {
			return nil, err
		}
	}

	buf := wl.NewBuffer(ctx)
	if err := ctx.WriteMsg(encodeDmabufCreateImmed(p.ID(), buf.ID(), w, hgt, fourcc, 0), nil); err != nil {
		ctx.Unregister(buf)

		return nil, err
	}

	return buf, nil
}

// dmabufCreateAsync is the non-fatal create: done gets the wl_buffer on created, or false on failed. The fds stay the caller's.
func (h *hostState) dmabufCreateAsync(
	probe *dmabufSet,
	fourcc uint32,
	modifier uint64,
	planes []dmabufPlane,
	done func(*wl.Buffer, bool),
) error {
	w, hgt := probe.w, probe.h

	d := h.dmabuf
	switch {
	case d == nil:
		return errors.New("wayland: no linux-dmabuf")
	case w <= 0 || hgt <= 0 || w > math.MaxInt32 || hgt > math.MaxInt32:
		return fmt.Errorf("wayland: bad dmabuf size %dx%d", w, hgt)
	case len(planes) == 0 || len(planes) > dmabufMaxPlanes:
		return fmt.Errorf("wayland: bad dmabuf plane count %d", len(planes))
	}

	if h.srvBufs == nil {
		h.srvBufs = map[uint32]*wl.Buffer{}
	}

	ctx := d.Context()
	p := &dmabufParams{h: h, probe: probe, done: done}
	ctx.Register(p)

	fail := func(err error) error {
		_ = writeIDs(p, 0)
		ctx.Unregister(p)

		return err
	}
	if err := ctx.WriteMsg(encodeDmabufCreateParams(d.ID(), p.ID()), nil); err != nil {
		ctx.Unregister(p)

		return err
	}

	for i, pl := range planes {
		if err := ctx.WriteMsg(encodeDmabufAdd(p.ID(), uint32(i), pl, modifier), unix.UnixRights(pl.FD)); err != nil {
			return fail(err)
		}
	}

	if err := ctx.WriteMsg(encodeDmabufCreate(p.ID(), w, hgt, fourcc, 0), nil); err != nil {
		return fail(err)
	}

	return nil
}

// dmabufBufDestroy destroys a server-created buffer and forgets its id.
func (h *hostState) dmabufBufDestroy(b *wl.Buffer) {
	if b == nil {
		return
	}

	delete(h.srvBufs, b.ID())

	if b.Context() != nil {
		_ = b.Destroy()
	}
}

// dragPayload is what the source sends for a mime type.
func (h *hostState) dragPayload(mime string) string {
	h.dragMu.Lock()
	defer h.dragMu.Unlock()

	if mime == "text/uri-list" {
		list := strings.Join(h.dragURIs, "\r\n")
		if list != "" {
			list += "\r\n"
		}

		return list
	}

	return h.dragText
}

// setDragSource records the source and its window under dragMu.
func (h *hostState) setDragSource(src *wl.DataSource, win *Window) {
	h.dragMu.Lock()

	h.dragSource, h.dragWin = src, win
	h.dragMu.Unlock()
}

// dragOrigin returns the source and its window under dragMu.
func (h *hostState) dragOrigin() (*wl.DataSource, *Window) {
	h.dragMu.Lock()
	defer h.dragMu.Unlock()

	return h.dragSource, h.dragWin
}

// clearDragSource forgets src if it is still the current drag source.
func (h *hostState) clearDragSource(src *wl.DataSource) {
	h.dragMu.Lock()

	if h.dragSource == src {
		h.dragSource, h.dragWin = nil, nil
	}

	h.dragMu.Unlock()
}

func (h *hostState) offerDrag(src *wl.DataSource, text string, uris []string) {
	h.dragMu.Lock()

	h.dragText = text

	h.dragURIs = append([]string(nil), uris...)
	h.dragMu.Unlock()
	src.SetSendHandler(h.dragSendHandler)

	// data_source.set_actions: required for drag-and-drop, copy only
	if h.dataActions {
		_ = src.SetActions(uint32(wl.DataDeviceManagerDndActionCopy))
	}

	src.SetCancelledHandler(func(wl.DataSourceCancelledEvent) {
		h.post(func() {
			h.clearDragSource(src)

			_ = src.Destroy()
		})
	})
	src.SetDndFinishedHandler(func(wl.DataSourceDndFinishedEvent) {
		h.post(func() {
			h.clearDragSource(src)

			_ = src.Destroy()
		})
	})

	if len(uris) > 0 {
		_ = writeString(src, 0, "text/uri-list", -1) // offer
	}

	if text != "" {
		_ = writeString(src, 0, "text/plain;charset=utf-8", -1)
		_ = writeString(src, 0, "UTF8_STRING", -1)
		_ = writeString(src, 0, "text/plain", -1)
	}
}

// dragSendHandler answers a data_source.send without blocking dispatch.
func (h *hostState) dragSendHandler(e wl.DataSourceSendEvent) {
	sendAsync(e.Fd, h.dragPayload(e.MimeType))
}

// dragEnter sets win as the drag target.
func (h *hostState) dragEnter(win *Window, offer *wl.DataOffer, serial uint32, x, y float64) {
	if win == nil || offer == nil {
		return
	}

	if old := h.drag; old != nil && old.offer != offer {
		h.drag = nil
		h.finishDragOffer(old.offer) // a missed leave: drop the stale offer
	}

	mime := dragMime(h.offerMimes[offer.ID()])
	if mime == "" {
		return // nothing we can take
	}

	if offer.Context() != nil {
		_ = writeArgs(offer, serial, mime) // accept

		if h.dataActions {
			action := uint32(wl.DataDeviceManagerDndActionCopy)

			_ = offer.SetActions(action, action)
		}
	}

	h.drag = &dragState{win: win, offer: offer, mime: mime, x: x, y: y}
	if h.pendingOffer == offer {
		h.pendingOffer = nil // a drag offer is not a clipboard selection
	}

	win.dragEmit(DragEvent{Phase: DragEnter, X: x, Y: y, Mime: mime})
}

func (h *hostState) dragMotion(x, y float64) {
	d := h.drag
	if d == nil {
		return
	}

	d.x, d.y = x, y
	d.win.dragEmit(DragEvent{Phase: DragMotion, X: x, Y: y, Mime: d.mime})
}

// dragDrop reads the payload and finishes the transfer.
func (h *hostState) dragDrop() {
	d := h.drag
	if d == nil {
		return
	}

	h.drag = nil

	var (
		text string
		ok   bool
	)

	if src, _ := h.dragOrigin(); src != nil {
		text, ok = d.win.localOfferText(h.dragPayload(d.mime))
	} else {
		text, ok = d.win.readOfferText(d.offer, 1, d.mime) // data_offer.receive
	}

	e := DragEvent{Phase: DragDrop, X: d.x, Y: d.y, Mime: d.mime, Text: text}
	if d.mime == "text/uri-list" {
		e.URIs = parseURIList(text)
	}

	if ok && h.dataActions && d.offer.Context() != nil {
		_ = d.offer.Finish()
	}

	h.finishDragOffer(d.offer)
	d.win.dragEmit(e)
}

// dragLeave handles both pointer exit and cancellation.
func (h *hostState) dragLeave() {
	d := h.drag
	if d == nil {
		return
	}

	h.drag = nil
	h.finishDragOffer(d.offer)
	d.win.dragEmit(DragEvent{Phase: DragLeave, X: d.x, Y: d.y, Mime: d.mime})
}

// finishDragOffer destroys a drag offer and forgets its mime types.
func (h *hostState) finishDragOffer(offer *wl.DataOffer) {
	h.forgetOffer(offer)
}

func (h *hostState) bindPointerLock(w *Window, lock *constraints.LockedPointer, rel *relative.RelativePointer) {
	lock.SetLockedHandler(func(constraints.LockedPointerLockedEvent) {
		h.post(func() {
			if w.pointerLock == lock {
				w.locked = true
			}
		})
	})
	lock.SetUnlockedHandler(func(constraints.LockedPointerUnlockedEvent) {
		h.post(func() {
			if w.pointerLock == lock {
				h.buttons = 0

				w.ctx.Cancel(0)
			}
		})
	})
	rel.SetRelativeMotionHandler(func(e relative.RelativePointerRelativeMotionEvent) {
		h.post(func() {
			if w.pointerLock == lock && w.locked {
				w.relativeMotion(e.Dx, e.Dy)
			}
		})
	})
}

func (h *hostState) pointerEnter(e wl.PointerEnterEvent) {
	win := h.findWindow(e.Surface)

	h.pointerWin = win
	h.pointerSerial = e.Serial

	if win != nil {
		h.px = win.surfacePx(e.SurfaceX)
		h.py = win.surfacePx(e.SurfaceY)
		h.applyCursor(win)
		win.ctx.Motion(int(h.px), int(h.py), h.modsNow())
	}
}

func (h *hostState) pointerLeave(e wl.PointerLeaveEvent) {
	win := h.findWindow(e.Surface)
	if win != nil && win.pointerLock != nil {
		h.buttons = 0

		win.ctx.Cancel(0)
	}

	if win != nil && h.buttons == 0 {
		win.ctx.Motion(-100000, -100000, 0)
	}

	if h.pointerWin == win {
		h.pointerWin = nil
	}
}

func (h *hostState) pointerMotion(e wl.PointerMotionEvent) {
	win := h.pointerWin
	if win == nil || win.locked {
		return
	}

	h.px = win.surfacePx(e.SurfaceX)
	h.py = win.surfacePx(e.SurfaceY)
	win.ctx.Motion(int(h.px), int(h.py), h.modsNow())
}

func (h *hostState) pointerButton(e wl.PointerButtonEvent) {
	win := h.pointerWin
	h.setSerial(e.Serial)

	if win == nil {
		return
	}

	down := e.State == uint32(wl.PointerButtonStatePressed)
	x, y := int(h.px), int(h.py)

	switch e.Button {
	case evdevBtnLeft:
		if down {
			h.buttons = rasm.Button1
			win.ctx.Press(x, y, h.modsNow())
		} else {
			h.buttons = 0
			win.ctx.Release(x, y, h.modsNow())
		}
	case evdevBtnRight:
		if down {
			win.ctx.ContextMenu(x, y, h.modsNow())
		} else { // as the X11 host
			win.ctx.Button(x, y, 3, true, h.modsNow()&^rasm.Button1)
		}
	case evdevBtnMiddle:
		win.ctx.Button(x, y, 2, !down, h.modsNow()&^rasm.Button1)

		if down {
			h.primaryPaste(win, x, y)
		}
	}
}

func (h *hostState) pointerAxis(dx, dy float64, source wl.PointerAxisSource) {
	win := h.pointerWin
	if win == nil {
		return
	}

	x, y, mods := int(h.px), int(h.py), h.modsNow()&^rasm.Button1
	// The compositor applies natural scrolling; Rasm uses positive Y for scrolling up.
	if source == wl.PointerAxisSourceFinger || source == wl.PointerAxisSourceContinuous {
		scale := win.surfacePx(1)
		win.ctx.ScrollPx(x, y, float32(dx*scale), float32(-dy*scale), mods)

		return
	}

	win.ctx.Scroll(x, y, float32(dx/10), float32(-dy/10), mods)
}

func (h *hostState) pinchAttach() {
	if h.gestures != nil && h.pointer != nil && h.pinch == nil {
		ptr := &wl.Pointer{}
		ptr.SetContext(h.display.Context())
		ptr.SetID(h.pointer.ID())

		pinch, err := h.gestures.GetPinchGesture(ptr)
		if err != nil {
			return
		}

		h.pinch = pinch
		pinch.SetBeginHandler(func(e gestures.PointerGesturePinchBeginEvent) {
			h.post(func() { h.pinchScale = 1.0 })
		})
		pinch.SetUpdateHandler(func(e gestures.PointerGesturePinchUpdateEvent) {
			h.post(func() { h.pinchUpdate(e) })
		})
		pinch.SetEndHandler(func(gestures.PointerGesturePinchEndEvent) {
			h.post(func() { h.pinchScale = 0.0 })
		})
	}
}

func (h *hostState) pinchUpdate(e gestures.PointerGesturePinchUpdateEvent) {
	win := h.pointerWin
	if win == nil || h.pinchScale <= 0.0 {
		return
	}

	x, y := int(h.px), int(h.py)
	mods := h.modsNow() &^ rasm.Button1

	if e.Scale > 0.0 && e.Scale != h.pinchScale {
		win.ctx.Magnify(x, y, float32(e.Scale/h.pinchScale-1.0), mods)

		h.pinchScale = e.Scale
	}

	if e.Rotation != 0 {
		win.ctx.Rotate(x, y, float32(-e.Rotation), mods)
	}
}

func (h *hostState) contactFind(id int32) *Contact {
	for i := range h.contacts {
		if h.contacts[i].win != nil && h.contacts[i].id == id {
			return &h.contacts[i]
		}
	}

	return nil
}

// contactEnd handles both lifted and cancelled contacts.
func (h *hostState) contactEnd(c *Contact, phase int, t time.Duration) {
	win := c.win

	c.win = nil
	win.ctx.Touch(int(c.id), phase, float32(c.x), float32(c.y), t, h.modsNow())
}

func (h *hostState) contactsCancel(only *Window) {
	for i := range h.contacts {
		if h.contacts[i].win != nil && (only == nil || h.contacts[i].win == only) {
			h.contactEnd(&h.contacts[i], rasm.TouchCancel, 0)
		}
	}
}

func (h *hostState) touchDown(e wl.TouchDownEvent) {
	h.setSerial(e.Serial)

	win := h.findWindow(e.Surface)
	if win == nil {
		return
	}

	win.mu.Lock()

	open := win.open
	win.mu.Unlock()

	if !open {
		return
	}

	c := h.contactFind(e.Id) // its up was lost: the toolkit replaces it
	for i := 0; c == nil && i < len(h.contacts); i++ {
		if h.contacts[i].win == nil {
			c = &h.contacts[i]
		}
	}

	if c == nil {
		h.contacts = append(h.contacts, Contact{})
		c = &h.contacts[len(h.contacts)-1]
	}

	*c = Contact{win: win, id: e.Id, x: win.surfacePx(e.X), y: win.surfacePx(e.Y)}
	win.ctx.Touch(
		int(e.Id),
		rasm.TouchDown,
		float32(c.x),
		float32(c.y),
		time.Duration(e.Time)*time.Millisecond,
		h.modsNow(),
	)
}

func (h *hostState) touchUp(e wl.TouchUpEvent) {
	h.setSerial(e.Serial)

	if c := h.contactFind(e.Id); c != nil {
		h.contactEnd(c, rasm.TouchUp, time.Duration(e.Time)*time.Millisecond)
	}
}

func (h *hostState) touchMotion(e wl.TouchMotionEvent) {
	if c := h.contactFind(e.Id); c != nil {
		c.x = c.win.surfacePx(e.X)
		c.y = c.win.surfacePx(e.Y)
		c.win.ctx.Touch(
			int(e.Id),
			rasm.TouchMove,
			float32(c.x),
			float32(c.y),
			time.Duration(e.Time)*time.Millisecond,
			h.modsNow(),
		)
	}
}

func (h *hostState) installKeymap(fd, size int, format uint32) {
	if fd < 0 {
		debugLog("keymap without fd")

		return
	}

	defer func() { _ = unix.Close(fd) }()

	if format != uint32(wl.KeyboardKeymapFormatXkbV1) || size <= 0 {
		debugLog("keymap format %d size %d", format, size)

		return
	}

	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ, unix.MAP_PRIVATE)
	if err != nil {
		debugLog("keymap mmap fd %d size %d: %v", fd, size, err)

		return
	}

	defer func() { _ = unix.Munmap(data) }()

	if h.xkbContext == nil {
		h.xkbContext = xkb.NewContext(stdcontext.Background(), xkb.ContextNoFlags)
	}

	n := size
	if n > 0 && data[n-1] == 0 {
		n--
	}

	keymap, err := h.xkbContext.NewKeymapFromString(data[:n], xkb.KeymapFormatTextV1)
	if err != nil {
		debugLog("keymap parse (%d bytes): %v", n, err)

		return
	}

	h.keymap = keymap
	h.xkbState = keymap.NewState()
}

func (h *hostState) keyboardEnter(e wl.KeyboardEnterEvent) {
	h.keyboardWin = h.findWindow(e.Surface)
	h.setSerial(e.Serial)

	if h.keyboardWin != nil {
		h.focus(h.keyboardWin, true)
		h.imeKeyboardFocus(h.keyboardWin, true)
	}
}

func (h *hostState) keyboardLeave(e wl.KeyboardLeaveEvent) {
	win := h.findWindow(e.Surface)
	if win != nil {
		h.focus(win, false)
		h.imeKeyboardFocus(win, false)
	}

	if h.keyboardWin == win {
		h.keyboardWin = nil
	}

	h.repeatKey = 0
}

func (h *hostState) keyboardKey(e wl.KeyboardKeyEvent) {
	h.setSerial(e.Serial)

	win := h.keyboardWin
	if win == nil {
		return
	}

	win.mu.Lock()

	open := win.open
	win.mu.Unlock()

	if !open {
		return
	}

	press := e.State == uint32(wl.KeyboardKeyStatePressed)
	h.sendKey(win, e.Key, press)

	if press && h.keymap != nil && h.keymap.KeyRepeats(xkb.Keycode(e.Key+8)) && h.repeatRate > 0 {
		h.repeatKey = e.Key
		h.repeatDue = time.Now().Add(h.repeatDelay)
	} else if !press && h.repeatKey == e.Key {
		h.repeatKey = 0
	}
}

func (h *hostState) keyboardModifiers(e wl.KeyboardModifiersEvent) {
	if h.xkbState != nil && e.Group <= 255 {
		h.xkbState.UpdateMask(xkb.ModMask(e.ModsDepressed), xkb.ModMask(e.ModsLatched),
			xkb.ModMask(e.ModsLocked), 0, 0, xkb.Group(e.Group))
	}
}

func (h *hostState) keyboardRepeatInfo(e wl.KeyboardRepeatInfoEvent) {
	h.repeatRate = int(e.Rate)
	h.repeatDelay = time.Duration(e.Delay) * time.Millisecond
}

func (h *hostState) modsNow() int {
	m := h.buttons
	if h.xkbState != nil {
		eff := uint32(h.xkbState.SerializeMods(xkb.StateModEffective))
		if eff&xkbModShift != 0 {
			m |= rasm.Shift
		}

		if eff&xkbModCtrl != 0 {
			m |= rasm.Ctrl
		}

		if eff&xkbModAlt != 0 {
			m |= rasm.Alt
		}
	}

	return m
}

func (h *hostState) sendKey(win *Window, evdev uint32, press bool) {
	if h.xkbState == nil {
		return
	}

	code := xkb.Keycode(evdev + 8)
	sym := h.xkbState.KeyGetOneSym(code)
	name := xkb.KeysymGetName(sym)
	mods := h.modsNow()

	if !press {
		win.ctx.KeyRelease(name, mods)

		return
	}

	// control characters are not text
	text := ""
	if r := h.xkbState.KeyGetUTF32(code); r >= 0x20 && r != 0x7f && mods&rasm.Ctrl == 0 {
		text = string(r)
	}

	win.ctx.Key(text, name, mods)
}

func (h *hostState) focus(win *Window, active bool) {
	if !active {
		win.ctx.KeyHeld = ""
		win.ctx.CancelTouches()

		if len(win.ctx.Popups) > 0 && rasm.IsFullWindowPopup(win.ctx.Popups[len(win.ctx.Popups)-1]) {
			win.ctx.ClosePopups()
		}
	}

	win.mu.Lock()

	cb := win.cb
	win.mu.Unlock()

	if cb.OnFocus != nil {
		cb.OnFocus(cb.Data, win, active)
	}
}

func (h *hostState) setupSeat(version uint32) {
	h.seat.SetCapabilitiesHandler(func(e wl.SeatCapabilitiesEvent) {
		caps := e.Capabilities
		if caps&uint32(wl.SeatCapabilityPointer) != 0 && h.pointer == nil {
			h.pointer = h.newPointer()
			h.pointer.framed = version >= 5
			_ = writeIDs(h.seat, 0, h.pointer.ID()) // get_pointer
			h.pinchAttach()
		}

		if caps&uint32(wl.SeatCapabilityKeyboard) != 0 && h.keyboard == nil {
			h.keyboard = h.newKeyboard()
			_ = writeIDs(h.seat, 1, h.keyboard.ID()) // get_keyboard
		}

		if caps&uint32(wl.SeatCapabilityTouch) != 0 && h.touch == nil {
			h.touch = h.newTouch()
			_ = writeIDs(h.seat, 2, h.touch.ID()) // get_touch
		} else if caps&uint32(wl.SeatCapabilityTouch) == 0 && h.touch != nil {
			h.contactsCancel(nil)

			_ = h.touch.Release()
			h.touch = nil
		}
	})
}

// setSerial records the last input event's serial under serialMu.
func (h *hostState) setSerial(serial uint32) {
	h.serialMu.Lock()

	h.serial = serial
	h.serialMu.Unlock()
}

// lastSerial is the last input event's serial for requests off the loop.
func (h *hostState) lastSerial() uint32 {
	h.serialMu.Lock()
	defer h.serialMu.Unlock()

	return h.serial
}

func (h *hostState) acceptMime(offer *wl.DataOffer, mime string) {
	if offer == nil {
		return
	}

	if h.offerMimes == nil {
		h.offerMimes = map[uint32][]string{}
	}

	seen := slices.Contains(h.offerMimes[offer.ID()], mime)
	if !seen {
		h.offerMimes[offer.ID()] = append(h.offerMimes[offer.ID()], mime)
	}
}

func (h *hostState) attachOffer(offer *wl.DataOffer) {
	if h.pendingOffer != nil && h.pendingOffer != h.offer {
		h.forgetOffer(h.pendingOffer)
	}

	h.pendingOffer = offer
}

// forgetOffer drops an offer and its mime types from the maps, then destroys it.
func (h *hostState) forgetOffer(offer *wl.DataOffer) {
	if offer == nil {
		return
	}

	delete(h.offers, offer.ID())
	delete(h.offerMimes, offer.ID())

	if offer.Context() != nil {
		_ = offer.Destroy()
	}
}

// layerConfigure acknowledges the size and marks the surface configured.
func (h *hostState) layerConfigure(ls *layerSurface, serial, width, height uint32) {
	win := ls.win
	win.mu.Lock()

	current := win.open && win.layerSurf == ls
	win.mu.Unlock()

	if !current {
		return
	}

	_ = ls.ackConfigure(serial)

	win.configureSize(int32(min(width, math.MaxInt32)), int32(min(height, math.MaxInt32)))
	win.mu.Lock()

	win.configured = true
	win.renderPending = true
	win.mu.Unlock()
}

func (h *hostState) layerClosed(ls *layerSurface) {
	win := ls.win
	win.mu.Lock()

	current := win.open && win.layerSurf == ls
	win.mu.Unlock()

	if current {
		h.closeRequested(win)
	}
}

// setupPrimary creates the manager's per-seat device after the globals.
func (h *hostState) setupPrimary() {
	if h.primaryManager == nil || h.seat == nil || h.primaryDevice != nil {
		return
	}

	d := &primaryDevice{h: h}
	d.SetContext(h.display.Context())
	h.display.Context().Register(d)

	if err := writeIDs(h.primaryManager, 1, d.ID(), h.seat.ID()); err != nil { // get_device
		debugLog("primary selection: %v", err)

		return
	}

	h.primaryDevice = d
	if h.primaryOffers == nil {
		h.primaryOffers = map[uint32]*primaryOffer{}
	}
}

// primaryAttachOffer tracks a new offer until its selection event.
func (h *hostState) primaryAttachOffer(o *primaryOffer) {
	if h.primaryPending != nil && h.primaryPending != o {
		h.primaryPending.discard()
	}

	h.primaryPending = o
	h.primaryMime = ""
}

// primaryAcceptMime is the offer's offer event: the first text mime wins.
func (h *hostState) primaryAcceptMime(o *primaryOffer, mime string) {
	if o != h.primaryPending || h.primaryMime != "" {
		return
	}

	switch mime {
	case "text/plain;charset=utf-8", "UTF8_STRING", "text/plain":
		h.primaryMime = mime
	}
}

// primarySelectOffer is the device's selection event.
func (h *hostState) primarySelectOffer(o *primaryOffer) {
	if h.primaryOffer != nil && h.primaryOffer != o {
		h.primaryOffer.discard()
	}

	h.primaryOffer = o
	if o == nil {
		h.primaryPending = nil
		h.primaryMime = ""
	}
}

// primaryGet reads the current primary selection, or our own copy.
func (h *hostState) primaryGet(win *Window) (string, bool) {
	h.clipMu.Lock()

	own := h.primarySource != nil
	text := h.primaryText
	h.clipMu.Unlock()

	if own {
		return win.localOfferText(text)
	}

	return win.readOfferText(h.primaryOffer, 0, h.primaryMime)
}

// primarySet offers text as the primary selection; copying also sets it, as
// the toolkit reports selection changes only through its clipboard calls.
func (h *hostState) primarySet(text string) {
	if h.primaryManager == nil || h.primaryDevice == nil {
		return
	}

	h.clipMu.Lock()

	h.primaryText = text
	h.clipMu.Unlock()

	src, err := h.primaryManager.CreateSource()
	if err != nil {
		return
	}

	src.SetSendHandler(h.primarySendHandler)
	src.SetCancelledHandler(func(primary.PrimarySelectionSourceCancelledEvent) {
		h.post(func() {
			if h.primarySource == src {
				h.primarySource = nil
			}

			_ = src.Destroy()
		})
	})

	_ = writeArgs(src, "text/plain;charset=utf-8") // offer
	_ = writeArgs(src, "UTF8_STRING")              // offer
	_ = writeArgs(src, "text/plain")               // offer
	_ = h.primaryDevice.SetSelection(src, h.lastSerial())

	if h.primarySource != nil {
		_ = h.primarySource.Destroy()
	}

	h.primarySource = src
}

// primarySendHandler answers a primary-selection send without blocking dispatch.
func (h *hostState) primarySendHandler(e primary.PrimarySelectionSourceSendEvent) {
	h.clipMu.Lock()

	data := h.primaryText
	h.clipMu.Unlock()
	sendAsync(e.Fd, data)
}

// primaryPaste inserts the primary selection at the text focus on a middle
// click inside it. Wayland has no middle-click convention of its own, so
// this is the primary selection's only reader.
func (h *hostState) primaryPaste(win *Window, x, y int) {
	if win == nil {
		return
	}

	ctx := win.ctx
	f := ctx.Focus

	if f == nil || !ctx.ImeTextFocus() {
		return
	}

	if under := ctx.HitAt(x, y); under == nil || (under != f && !under.IsWithin(f)) {
		return
	}

	if text, ok := h.primaryGet(win); ok && text != "" {
		ctx.Key(text, "", h.modsNow()&^rasm.Button1)
	}
}

// surfaceByID finds the window with the given wl_surface ID.
func (h *hostState) surfaceByID(id uint32) *wl.Surface {
	if id == 0 {
		return nil
	}

	h.initMu.Lock()
	defer h.initMu.Unlock()

	for _, w := range h.windows {
		w.mu.Lock()

		s := w.surface
		w.mu.Unlock()

		if s != nil && s.ID() == id {
			return s
		}
	}

	return nil
}

// newPointer registers a proxy for the seat's pointer events.
func (h *hostState) newPointer() *pointerProxy {
	p := &pointerProxy{h: h}
	p.SetContext(h.display.Context())
	h.display.Context().Register(p)

	return p
}

func (h *hostState) newKeyboard() *keyboardProxy {
	k := &keyboardProxy{h: h}
	k.SetContext(h.display.Context())
	h.display.Context().Register(k)

	return k
}

func (h *hostState) newTouch() *touchProxy {
	t := &touchProxy{h: h}
	t.SetContext(h.display.Context())
	h.display.Context().Register(t)

	return t
}

// setupTextInput creates the seat's text input object after both globals
// are known. A missing manager leaves the host without an IME.
func (h *hostState) setupTextInput() {
	if h.textInputManager == nil || h.seat == nil || h.textInput != nil {
		return
	}

	ti := &textInputProxy{h: h}
	h.display.Context().Register(ti)

	// get_text_input(new_id, seat) is opcode 1 (0 is destroy)
	if err := writeIDs(h.textInputManager, 1, ti.ID(), h.seat.ID()); err != nil {
		debugLog("text input: %v", err)
		h.display.Context().Unregister(ti)

		return
	}

	h.textInput = &textInputDriver{ti: ti}
}

// imeSync is the host's after-render nudge for the entered surface.
func (h *hostState) imeSync(win *Window) {
	if h.textInput != nil {
		h.textInput.sync(win)
	}
}

// imeKeyboardFocus forwards keyboard focus changes.
func (h *hostState) imeKeyboardFocus(win *Window, active bool) {
	if h.textInput != nil {
		h.textInput.keyboardFocus(win, active)
	}
}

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
			win.mu.Lock()

			open := win.open
			win.mu.Unlock()

			if !open {
				break
			}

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

// nextWait returns the delay until the next timer, frame or key repeat.
func (h *hostState) nextWait() time.Duration {
	wait := time.Duration(-1)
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

		if win.frameReady() {
			hold := win.holdUntil.Sub(now)
			if hold <= 0 {
				win.mu.Unlock()

				return 0
			}

			wait = sooner(wait, hold)
		}

		for i := range win.timers {
			if win.timers[i].id == 0 {
				continue
			}

			wait = sooner(wait, max(0, win.timers[i].due.Sub(now)))
		}

		win.mu.Unlock()
	}

	if h.repeatKey != 0 {
		wait = sooner(wait, max(0, h.repeatDue.Sub(now)))
	}

	return wait
}

// runRepeat repeats the held key at the compositor's rate.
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
