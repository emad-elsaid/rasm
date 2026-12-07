// X11 window host over xgb; port of upstream kit_window_x11.c.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// Window callbacks (BKWindowCallbacks); Data is the C's data pointer.
type WindowCallbacks struct {
	Data    any
	OnTimer func(data any, win *Window, id int)
	OnClose func(data any, win *Window) bool
	OnFrame func(data any, win *Window)
	OnFocus func(data any, win *Window, active bool)
	HitTest func(data any, win *Window, x, y int) int
}

// Window areas returned by HitTest (BK_WINDOW_AREA_*).
const (
	WindowAreaClient = iota
	WindowAreaDrag
	WindowAreaMin
	WindowAreaMax
	WindowAreaClose
)

type windowAtoms struct {
	delete, clipboard, utf8, targets, buiSel xproto.Atom
	wmProtocols, netWmName                   xproto.Atom
}

type windowTimer struct {
	id   int
	due  time.Time
	user bool
}

// Window is BKWindow: one X11 toplevel and its frame loop.
type Window struct {
	conn   *xgb.Conn
	setup  *xproto.SetupInfo
	screen *xproto.ScreenInfo
	atoms  windowAtoms
	ctx    *Context

	mu       sync.Mutex
	xid      xproto.Window
	gc       xproto.Gcontext
	title    string
	w, h     int
	scale    float32
	raster   *gpu.Raster
	cb       WindowCallbacks
	prevHost Host
	gpu      bool
	frames   int
	closed   bool

	renderPending bool
	full          bool
	wantFrame     bool
	frameVsync    bool
	animPending   bool
	frameDue      time.Time
	nextTimer     int
	timers        map[int64]*windowTimer
	clipText      string
	ownsClip      bool

	cursorFont     xproto.Font
	cursors        map[int]xproto.Cursor
	keysymsPer     byte
	minKeycode     xproto.Keycode
	keymap         []xproto.Keysym
	presentBuf     []byte
	readerStop     chan struct{}
	readerStopOnce sync.Once

	events  chan xgb.Event
	wake    chan struct{}
	quit    chan struct{}
	quitOne sync.Once
	running bool
	queued  xgb.Event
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

func displayScale() float32 {
	if env := os.Getenv("BUI_UI_SCALE"); env != "" {
		if v, err := strconv.ParseFloat(env, 32); err == nil && v > 0 {
			return float32(v)
		}
	}
	// Xft.dpi through the resource manager is deferred; 96 dpi is 1x.
	return 1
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
	} {
		*item.dst, err = internAtom(conn, item.name)
		if err != nil {
			return a, err
		}
	}
	return a, nil
}

// NewWindow is BK_window_new: connect, create the toplevel, install the host.
func NewWindow(ctx *Context, title string, width, height int) *Window {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil
	}
	setup := xproto.Setup(conn)
	if setup == nil {
		conn.Close()
		return nil
	}
	screen := setup.DefaultScreen(conn)
	if screen == nil {
		conn.Close()
		return nil
	}
	atoms, err := internAtoms(conn)
	if err != nil {
		conn.Close()
		return nil
	}

	scale := displayScale()
	SetScale(scale)
	w, h := int(float32(width)*scale), int(float32(height)*scale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	win := &Window{
		conn:       conn,
		setup:      setup,
		screen:     screen,
		atoms:      atoms,
		ctx:        ctx,
		scale:      scale,
		w:          w,
		h:          h,
		title:      title,
		raster:     gpu.NewRaster(w, h),
		nextTimer:  1,
		timers:     make(map[int64]*windowTimer),
		cursors:    make(map[int]xproto.Cursor),
		events:     make(chan xgb.Event, 256),
		wake:       make(chan struct{}, 1),
		quit:       make(chan struct{}),
		readerStop: make(chan struct{}),
	}

	xid, err := xproto.NewWindowId(conn)
	if err != nil {
		conn.Close()
		return nil
	}
	win.xid = xid
	eventMask := uint32(xproto.EventMaskExposure | xproto.EventMaskStructureNotify |
		xproto.EventMaskPointerMotion | xproto.EventMaskButtonPress |
		xproto.EventMaskButtonRelease | xproto.EventMaskKeyPress |
		xproto.EventMaskKeyRelease | xproto.EventMaskLeaveWindow |
		xproto.EventMaskFocusChange)
	// depth/class/visual 0 and CopyFromParent: the root's visual and depth.
	xproto.CreateWindow(conn, 0, xid, screen.Root, 0, 0, uint16(w), uint16(h), 0,
		xproto.WindowClassInputOutput, 0,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{screen.BlackPixel, eventMask})

	gc, err := xproto.NewGcontextId(conn)
	if err != nil {
		conn.Close()
		return nil
	}
	win.gc = gc
	xproto.CreateGC(conn, gc, xproto.Drawable(xid), 0, nil)
	win.setWMProtocols()
	win.setTitleAt(xid, title)
	win.loadKeymap()
	win.installHost()
	win.sync()

	go win.readEvents()
	return win
}

func (w *Window) setWMProtocols() {
	data := make([]byte, 4)
	binary.LittleEndian.PutUint32(data, uint32(w.atoms.delete))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, w.xid, w.atoms.wmProtocols,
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
	w.ctx.SetHost(Host{
		Request:   w.request,
		SetCursor: w.applyCursor,
		Warp:      w.warp,
		ClipGet:   w.clipGet,
		ClipSet:   w.clipSet,
		Schedule:  w.schedule,
		Emit: func(n *Node, kind int, ref any, a, b float64) {
			if w.prevHost.Emit != nil {
				w.prevHost.Emit(n, kind, ref, a, b)
			}
		},
	})
}

// SetCallbacks is BK_window_set_callbacks.
func (w *Window) SetCallbacks(cb WindowCallbacks) {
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
	if xid != 0 {
		xproto.DestroyWindow(w.conn, xid)
		w.sync()
	}
	w.quitOne.Do(func() { close(w.quit) })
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
	w.readerStopOnce.Do(func() { close(w.readerStop) })
	if w.conn != nil {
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
	w.w = maxi(1, int(float32(width)*w.scale))
	w.h = maxi(1, int(float32(height)*w.scale))
	nw, nh := w.w, w.h
	w.renderPending = true
	w.mu.Unlock()
	if xid == 0 {
		return
	}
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

// SetGPU is BK_window_set_gpu. GLX is deferred: only the request is kept.
func (w *Window) SetGPU(on bool) {
	w.mu.Lock()
	w.gpu = on
	w.mu.Unlock()
}

// GPU is BK_window_gpu. The software raster is always the presenter here.
func (w *Window) GPU() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gpu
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

// RenderNow is BK_window_render_now.
func (w *Window) RenderNow() {
	w.mu.Lock()
	xid := w.xid
	running := w.running
	w.full = true
	w.renderPending = true
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	if running {
		w.wakeLoop()
		return
	}
	w.render(true)
	w.sync()
}

// Timer is BK_window_timer: a one-shot user timer, id > 0.
func (w *Window) Timer(ms int) int {
	w.mu.Lock()
	id := w.nextTimer
	w.nextTimer++
	w.timers[int64(id)] = &windowTimer{id: id, due: time.Now().Add(time.Duration(maxi(0, ms)) * time.Millisecond), user: true}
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
	w.frameVsync = vsync
	w.mu.Unlock()
	w.wakeLoop()
}

// Run is BK_window_run: one loop until the window closes or Quit.
func (w *Window) Run() {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return
	}
	w.running = true
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		w.running = false
		w.mu.Unlock()
	}()

	for {
		if !w.IsOpen() {
			return
		}
		select {
		case <-w.quit:
			return
		default:
		}
		w.drainEvents()
		w.runDueTimers()
		w.promoteAnimation()
		w.renderIfPending()
		wait := w.waitDuration()
		var timeout <-chan time.Time
		var timer *time.Timer
		if wait >= 0 {
			timer = time.NewTimer(wait)
			timeout = timer.C
		}
		select {
		case <-w.quit:
		case <-w.wake:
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
	w.drainEvents()
	w.runDueTimers()
	w.renderIfPending()
	if w.IsOpen() {
		return 1
	}
	return 0
}

// Quit is BK_window_quit.
func (w *Window) Quit() { w.quitOne.Do(func() { close(w.quit) }) }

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

func (w *Window) promoteAnimation() {
	w.mu.Lock()
	if w.animPending && !time.Now().Before(w.frameDue) {
		w.renderPending = true
		w.animPending = false
	}
	w.mu.Unlock()
}

func (w *Window) renderIfPending() {
	w.mu.Lock()
	pending, full := w.renderPending, w.full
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
	wait := time.Duration(-1)
	if w.renderPending {
		wait = 0
	} else if w.animPending {
		d := time.Until(w.frameDue)
		if d < 0 {
			d = 0
		}
		wait = d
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

func (w *Window) schedule(ms, id int) {
	key := int64(-1)
	if id == -1 { // BK_TIMER_CUSTOM: custom nodes' frames
		key = -2
	}
	w.mu.Lock()
	t := w.timers[key]
	if t == nil {
		t = &windowTimer{}
		w.timers[key] = t
	}
	t.id = id
	t.due = time.Now().Add(time.Duration(maxi(0, ms)) * time.Millisecond)
	t.user = false
	w.mu.Unlock()
	w.wakeLoop()
}

func (w *Window) runDueTimers() {
	now := time.Now()
	var due []windowTimer
	w.mu.Lock()
	for key, t := range w.timers {
		if !t.due.After(now) {
			due = append(due, *t)
			delete(w.timers, key)
		}
	}
	cb := w.cb
	w.mu.Unlock()
	for _, t := range due {
		if t.user {
			if cb.OnTimer != nil {
				cb.OnTimer(cb.Data, w, t.id)
			}
			continue
		}
		w.ctx.Timer(t.id)
	}
}

func (w *Window) render(full bool) {
	w.mu.Lock()
	xid := w.xid
	ww, hh := w.w, w.h
	wantFrame := w.wantFrame
	w.wantFrame = false
	cb := w.cb
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	if wantFrame && cb.OnFrame != nil {
		cb.OnFrame(cb.Data, w)
		w.mu.Lock()
		xid = w.xid
		w.mu.Unlock()
		if xid == 0 {
			return
		}
	}
	ww, hh = maxi(1, ww), maxi(1, hh)
	if w.raster.Width() != ww || w.raster.Height() != hh {
		full = true
	}
	regions := w.ctx.Render(w.raster, ww, hh, full)
	if regions == 0 && !full {
		return
	}
	w.present()
	w.mu.Lock()
	w.frames++
	if w.ctx.Animating() {
		w.animPending = true
		w.frameDue = time.Now().Add(16 * time.Millisecond)
	}
	w.mu.Unlock()
}

func (w *Window) present() {
	pixels := w.raster.Pixels()
	need := len(pixels) * 4
	w.mu.Lock()
	xid, gc := w.xid, w.gc
	if cap(w.presentBuf) < need {
		w.presentBuf = make([]byte, need)
	}
	buf := w.presentBuf[:need]
	w.mu.Unlock()
	if xid == 0 {
		return
	}
	// BGRX bytes: xgb connects LSB-first, matching the 24-bit TrueColor layout.
	for i, v := range pixels {
		buf[4*i+0] = byte(v)
		buf[4*i+1] = byte(v >> 8)
		buf[4*i+2] = byte(v >> 16)
		buf[4*i+3] = 0
	}
	// Partial damage PutImage is deferred; every present is full-frame.
	// One request must stay under X's 256 KiB limit: present in row bands.
	const maxRequest = 240000
	rw, rh := w.raster.Width(), w.raster.Height()
	rows := maxRequest / (rw * 4)
	if rows < 1 {
		rows = 1
	}
	for y := 0; y < rh; y += rows {
		n := mini(rows, rh-y)
		start := y * rw * 4
		xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(xid), gc,
			uint16(rw), uint16(n), 0, int16(y), 0, 24, buf[start:start+n*rw*4])
	}
}

// -- input mapping (GHOST_SystemX11::processEvent) --

func modsOf(state uint16) int {
	m := 0
	if state&xproto.KeyButMaskShift != 0 {
		m |= Shift
	}
	if state&xproto.KeyButMaskControl != 0 {
		m |= Ctrl
	}
	if state&xproto.KeyButMaskMod1 != 0 {
		m |= Alt
	}
	if state&xproto.KeyButMaskButton1 != 0 {
		m |= Button1
	}
	return m
}

func (w *Window) keysymFor(keycode xproto.Keycode, state uint16) xproto.Keysym {
	per := int(w.keysymsPer)
	if per == 0 {
		return 0
	}
	base := (int(keycode) - int(w.minKeycode)) * per
	if base < 0 || base+per > len(w.keymap) {
		return 0
	}
	idx := 0
	if state&xproto.KeyButMaskShift != 0 && per > 1 {
		idx = 1
	}
	ks := w.keymap[base+idx]
	if per > 1 && state&xproto.KeyButMaskLock != 0 && isLetterKeysym(ks) {
		if idx == 1 {
			idx = 0
		} else {
			idx = 1
		}
		ks = w.keymap[base+idx]
	}
	return ks
}

func isLetterKeysym(ks xproto.Keysym) bool {
	return (ks >= 'a' && ks <= 'z') || (ks >= 'A' && ks <= 'Z')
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
			w.w = maxi(1, int(e.Width))
			w.h = maxi(1, int(e.Height))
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
		w.handleKey(e, true)
	case xproto.KeyReleaseEvent:
		// autorepeat: a release followed by a press at the same time
		if next, ok := w.takeEvent(); ok {
			if kp, isPress := next.(xproto.KeyPressEvent); isPress &&
				kp.Time == e.Time && kp.Detail == e.Detail {
				w.handleKey(kp, true)
				return
			}
			w.queued = next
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
		w.mu.Unlock()
		if xid != 0 {
			xproto.SetInputFocus(w.conn, revertToParent, xid, xproto.TimeCurrentTime)
		}
		w.ctx.Press(int(e.EventX), int(e.EventY), mods|Button1)
	case 2:
		w.ctx.Button(int(e.EventX), int(e.EventY), 2, false, mods)
	case 3:
		w.ctx.ContextMenu(int(e.EventX), int(e.EventY), mods)
	case 4, 5:
		dy := float32(1)
		if e.Detail == 5 {
			dy = -1
		}
		w.ctx.Scroll(int(e.EventX), int(e.EventY), 0, dy, mods&^Button1)
	case 6, 7:
		dx := float32(-1)
		if e.Detail == 7 {
			dx = 1
		}
		w.ctx.Scroll(int(e.EventX), int(e.EventY), dx, 0, mods&^Button1)
	}
}

func (w *Window) handleButtonRelease(e *xproto.ButtonReleaseEvent) {
	mods := modsOf(e.State) &^ Button1
	switch e.Detail {
	case 1:
		w.ctx.Release(int(e.EventX), int(e.EventY), mods)
	case 2, 3:
		w.ctx.Button(int(e.EventX), int(e.EventY), int(e.Detail), true, mods)
	}
}

func (w *Window) focus(active bool) {
	if !active {
		w.ctx.KeyHeld = ""
		// cancelling an open pie popup is deferred with the pie class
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
	cursor = clampi(cursor, 0, 12)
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
	68, 108, 116, 152, 34, 60, 52, 0, 12, 14, 0, 150, 150,
}

func (w *Window) createCursor(shape int) (xproto.Cursor, error) {
	if shape == CursorNone {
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
	pix, err := xproto.NewPixmapId(w.conn)
	if err != nil {
		return 0, err
	}
	xproto.CreatePixmap(w.conn, 1, pix, xproto.Drawable(w.xid), 1, 1)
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
	defer w.mu.Unlock()
	if w.ownsClip {
		return w.clipText, true
	}
	// Async XConvertSelection is deferred; the kit keeps its internal fallback.
	return "", false
}

func (w *Window) clipSet(text string) {
	w.mu.Lock()
	w.clipText = text
	w.ownsClip = true
	xid := w.xid
	w.mu.Unlock()
	if xid != 0 {
		xproto.SetSelectionOwner(w.conn, xid, w.atoms.clipboard, xproto.TimeCurrentTime)
	}
}

func (w *Window) serveSelection(rq *xproto.SelectionRequestEvent) {
	property := rq.Property
	if property == xproto.AtomNone {
		property = rq.Target
	}
	notify := xproto.SelectionNotifyEvent{
		Time: rq.Time, Requestor: rq.Requestor, Selection: rq.Selection,
		Target: rq.Target, Property: property,
	}
	switch {
	case rq.Target == w.atoms.targets:
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data[0:], uint32(w.atoms.targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(w.atoms.utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, property,
			xproto.AtomAtom, 32, 3, data)
	case rq.Target == w.atoms.utf8 || rq.Target == xproto.AtomString:
		w.mu.Lock()
		text := w.clipText
		w.mu.Unlock()
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, property,
			rq.Target, 8, uint32(len(text)), []byte(text))
	default:
		notify.Property = xproto.AtomNone
	}
	xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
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
	if ks >= 0xffbe && ks <= 0xffe0 {
		return "F" + strconv.Itoa(int(ks-0xffbe)+1)
	}
	if name, ok := asciiKeysymNames[ks]; ok {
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
	if ks&0xff000000 == 0x01000000 {
		return string(rune(ks & 0x00ffffff))
	}
	return ""
}

func keysymRune(ks xproto.Keysym) rune {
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
	if mods&Ctrl != 0 {
		return ""
	}
	r := keysymRune(ks)
	if r < 0x20 || r == 0x7f {
		return ""
	}
	return string(r)
}
