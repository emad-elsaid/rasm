//go:build linux && !js

// Seat, input, cursor and clipboard half of the Wayland host.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	stdcontext "context"
	"os"
	"strconv"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/rajveermalviya/go-wayland/wayland/cursor"
	gestures "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-gestures-v1"
	"github.com/unxed/xkb-go"
	"golang.org/x/sys/unix"
)

const (
	evdevBtnLeft   = 0x110
	evdevBtnRight  = 0x111
	evdevBtnMiddle = 0x112
)

// -- seat: pointer --

// applyCursor is apply_cursor: xcursor names, as GHOST_SystemWayland's table.
func (h *hostState) applyCursor(win *Window) {
	if h.pointer == nil || h.pointerWin != win {
		return
	}
	win.mu.Lock()
	c := kit.ClampI(win.cursor, 0, 12)
	win.mu.Unlock()
	if h.ensureCursorShape() {
		if err := h.cursorShapeDev.SetShape(h.pointerSerial, cursorShapeFor(c)); err != nil {
			debugLog("cursor shape: %v", err)
		}
		return
	}
	if c == kit.CursorNone {
		_ = h.pointer.SetCursor(h.pointerSerial, nil, 0, 0)
		return
	}
	if !h.cursorThemeEnsure() {
		return
	}
	cur := h.cursorTheme.GetCursor(cursorNames[c])
	if cur == nil || len(cur.Images) == 0 {
		return
	}
	image := cur.Images[0]
	buf, err := image.GetBuffer()
	if err != nil {
		return
	}
	_ = h.cursorSurface.SetBufferScale(int32(h.cursorScale))
	_ = h.cursorSurface.Attach(buf, 0, 0)
	_ = h.cursorSurface.DamageBuffer(0, 0, int32(image.Width), int32(image.Height))
	_ = h.cursorSurface.Commit()
	_ = h.pointer.SetCursor(h.pointerSerial, h.cursorSurface,
		int32(image.HotspotX)/int32(h.cursorScale), int32(image.HotspotY)/int32(h.cursorScale))
}

// cursorThemeEnsure is cursor_theme_ensure.
func (h *hostState) cursorThemeEnsure() bool {
	if h.cursorTheme == nil {
		size := 24
		if v := os.Getenv("XCURSOR_SIZE"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				size = n
			}
		}
		theme, err := cursor.LoadTheme(os.Getenv("XCURSOR_THEME"), size*h.cursorScale, h.shm)
		if err != nil {
			debugLog("cursor theme: %v", err)
		}
		if err == nil {
			h.cursorTheme = theme
			s, err := h.compositor.CreateSurface()
			if err == nil {
				h.cursorSurface = s
			}
		}
	}
	return h.cursorTheme != nil && h.cursorSurface != nil
}

// surfacePx is surface_px: a surface-local coordinate in raster pixels.
func (w *Window) surfacePx(v float64) float64 {
	w.mu.Lock()
	s := float64(w.rscale)
	w.mu.Unlock()
	return v * s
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
	if win != nil && h.buttons == 0 {
		win.ctx.Motion(-100000, -100000, 0)
	}
	if h.pointerWin == win {
		h.pointerWin = nil
	}
}

func (h *hostState) pointerMotion(e wl.PointerMotionEvent) {
	win := h.pointerWin
	if win == nil {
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
			h.buttons = kit.Button1
			win.ctx.Press(x, y, h.modsNow())
		} else {
			h.buttons = 0
			win.ctx.Release(x, y, h.modsNow())
		}
	case evdevBtnRight:
		if down {
			win.ctx.ContextMenu(x, y, h.modsNow())
		} else { // as the X11 host
			win.ctx.Button(x, y, 3, true, h.modsNow()&^kit.Button1)
		}
	case evdevBtnMiddle:
		win.ctx.Button(x, y, 2, !down, h.modsNow()&^kit.Button1)
		if down {
			h.primaryPaste(win, x, y)
		}
	}
}

func (h *hostState) pointerAxis(e wl.PointerAxisEvent) {
	win := h.pointerWin
	if win == nil {
		return
	}
	// a wheel notch is 10 units; touchpads send smaller steps
	v := float32(e.Value / 10.0)
	if e.Axis == uint32(wl.PointerAxisVerticalScroll) {
		win.ctx.Scroll(int(h.px), int(h.py), 0, -v, h.modsNow()&^kit.Button1)
	} else {
		win.ctx.Scroll(int(h.px), int(h.py), v, 0, h.modsNow()&^kit.Button1)
	}
}

// -- seat: touchpad pinches --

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
	mods := h.modsNow() &^ kit.Button1
	if e.Scale > 0.0 && e.Scale != h.pinchScale {
		win.ctx.Magnify(x, y, float32(e.Scale/h.pinchScale-1.0), mods)
		h.pinchScale = e.Scale
	}
	if e.Rotation != 0 {
		win.ctx.Rotate(x, y, float32(-e.Rotation), mods)
	}
}

// -- seat: touch screen --

func (h *hostState) contactFind(id int32) *Contact {
	for i := range h.contacts {
		if h.contacts[i].win != nil && h.contacts[i].id == id {
			return &h.contacts[i]
		}
	}
	return nil
}

// contactEnd is contact_end: the contact lifts or is taken back.
func (h *hostState) contactEnd(c *Contact, phase int, t uint32) {
	win := c.win
	c.win = nil
	win.ctx.Touch(int(c.id), phase, float32(c.x), float32(c.y), float64(t), h.modsNow())
}

// contactsCancel is contacts_cancel.
func (h *hostState) contactsCancel(only *Window) {
	for i := range h.contacts {
		if h.contacts[i].win != nil && (only == nil || h.contacts[i].win == only) {
			h.contactEnd(&h.contacts[i], kit.TouchCancel, 0)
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
	c := h.contactFind(e.Id) // its up was lost: the kit replaces it
	for i := 0; c == nil && i < maxContacts; i++ {
		if h.contacts[i].win == nil {
			c = &h.contacts[i]
		}
	}
	if c == nil {
		return
	}
	*c = Contact{win: win, id: e.Id, x: win.surfacePx(e.X), y: win.surfacePx(e.Y)}
	win.ctx.Touch(int(e.Id), kit.TouchDown, float32(c.x), float32(c.y), float64(e.Time), h.modsNow())
}

func (h *hostState) touchUp(e wl.TouchUpEvent) {
	h.setSerial(e.Serial)
	if c := h.contactFind(e.Id); c != nil {
		h.contactEnd(c, kit.TouchUp, e.Time)
	}
}

func (h *hostState) touchMotion(e wl.TouchMotionEvent) {
	if c := h.contactFind(e.Id); c != nil {
		c.x = c.win.surfacePx(e.X)
		c.y = c.win.surfacePx(e.Y)
		c.win.ctx.Touch(int(e.Id), kit.TouchMove, float32(c.x), float32(c.y), float64(e.Time), h.modsNow())
	}
}

// -- seat: keyboard --

func (h *hostState) keyboardKeymap(e wl.KeyboardKeymapEvent) {
	h.post(func() { h.installKeymap(e.Fd, int(e.Size), e.Format) })
}

// installKeymap is keyboard_keymap.
func (h *hostState) installKeymap(fd, size int, format uint32) {
	if fd < 0 {
		debugLog("keymap without fd")
		return
	}
	defer unix.Close(fd)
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
		h.repeatDue = time.Now().Add(time.Duration(h.repeatDelay) * time.Millisecond)
	} else if !press && h.repeatKey == e.Key {
		h.repeatKey = 0
	}
}

func (h *hostState) keyboardModifiers(e wl.KeyboardModifiersEvent) {
	if h.xkbState != nil {
		h.xkbState.UpdateMask(xkb.ModMask(e.ModsDepressed), xkb.ModMask(e.ModsLatched),
			xkb.ModMask(e.ModsLocked), 0, 0, xkb.Group(e.Group))
	}
}

func (h *hostState) keyboardRepeatInfo(e wl.KeyboardRepeatInfoEvent) {
	h.repeatRate = int(e.Rate)
	h.repeatDelay = int(e.Delay)
}

// XKB_MOD_NAME_* indices: Shift, Control and Mod1 (Alt) are fixed in XKB.
const (
	xkbModShift = 1 << 0
	xkbModCtrl  = 1 << 2
	xkbModAlt   = 1 << 3
)

// modsNow is mods_now.
func (h *hostState) modsNow() int {
	m := h.buttons
	if h.xkbState != nil {
		eff := uint32(h.xkbState.SerializeMods(xkb.StateModEffective))
		if eff&xkbModShift != 0 {
			m |= kit.Shift
		}
		if eff&xkbModCtrl != 0 {
			m |= kit.Ctrl
		}
		if eff&xkbModAlt != 0 {
			m |= kit.Alt
		}
	}
	return m
}

// sendKey is send_key.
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
	if r := h.xkbState.KeyGetUTF32(code); r >= 0x20 && r != 0x7f && mods&kit.Ctrl == 0 {
		text = string(r)
	}
	win.ctx.Key(text, name, mods)
}

// focus is bk_window_focus.
func (h *hostState) focus(win *Window, active bool) {
	if !active {
		win.ctx.KeyHeld = ""
		win.ctx.CancelTouches()
		if len(win.ctx.Popups) > 0 && kit.PieDataOf(win.ctx.Popups[len(win.ctx.Popups)-1]) != nil {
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

// setupSeat is seat_capabilities.
func (h *hostState) setupSeat() {
	h.seat.SetCapabilitiesHandler(func(e wl.SeatCapabilitiesEvent) {
		caps := e.Capabilities
		if caps&uint32(wl.SeatCapabilityPointer) != 0 && h.pointer == nil {
			h.pointer = h.newPointer()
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

// -- clipboard --

func (h *hostState) acceptMime(offer *wl.DataOffer, mime string) {
	if offer == nil {
		return
	}
	if h.offerMimes == nil {
		h.offerMimes = map[uint32][]string{}
	}
	seen := false
	for _, m := range h.offerMimes[offer.ID()] {
		if m == mime {
			seen = true
			break
		}
	}
	if !seen {
		h.offerMimes[offer.ID()] = append(h.offerMimes[offer.ID()], mime)
	}
	if offer != h.pendingOffer || h.offerMime != "" {
		return
	}
	switch mime {
	case "text/plain;charset=utf-8", "UTF8_STRING", "text/plain":
		h.offerMime = mime
	}
}

// dataDevice is wl_data_device with server-created offers handled by id.
type dataDevice struct {
	wl.BaseProxy
	h *hostState
}

func (d *dataDevice) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // data_offer(new_id)
		id := wl.Uint32(data[0:])
		offer := &wl.DataOffer{}
		offer.SetContext(d.Context())
		offer.SetID(id)
		d.h.offers[id] = offer
		offer.SetOfferHandler(func(e wl.DataOfferOfferEvent) {
			d.h.post(func() { d.h.acceptMime(offer, e.MimeType) })
		})
		d.h.post(func() { d.h.attachOffer(offer) })
	case 1: // enter(serial, surface, x, y, id)
		serial := wl.Uint32(data[0:])
		s := d.h.surfaceByID(wl.Uint32(data[4:]))
		x, y := wl.Fixed(data[8:]), wl.Fixed(data[12:])
		offer := d.h.offers[wl.Uint32(data[16:])]
		d.h.post(func() { d.h.dragEnter(d.h.findWindow(s), offer, serial, x, y) })
	case 2: // leave
		d.h.post(func() { d.h.dragLeave() })
	case 3: // motion(time, x, y)
		x, y := wl.Fixed(data[4:]), wl.Fixed(data[8:])
		d.h.post(func() { d.h.dragMotion(x, y) })
	case 4: // drop
		d.h.post(func() { d.h.dragDrop() })
	case 5: // selection(offer)
		id := wl.Uint32(data[0:])
		var offer *wl.DataOffer
		if id != 0 {
			offer = d.h.offers[id]
		}
		d.h.post(func() { d.h.selectOffer(offer) })
	}
}

// StartDrag is wl_data_device.start_drag.
func (d *dataDevice) StartDrag(source *wl.DataSource, origin, icon *wl.Surface, serial uint32) error {
	var src, ori, ic uint32
	if source != nil {
		src = source.ID()
	}
	if origin != nil {
		ori = origin.ID()
	}
	if icon != nil {
		ic = icon.ID()
	}
	return writeIDs(d, 0, src, ori, ic, serial)
}

// SetSelection is wl_data_device.set_selection.
func (d *dataDevice) SetSelection(source *wl.DataSource, serial uint32) error {
	id := uint32(0)
	if source != nil {
		id = source.ID()
	}
	return writeIDs(d, 1, id, serial)
}

// attachOffer is device_data_offer.
func (h *hostState) attachOffer(offer *wl.DataOffer) {
	if h.pendingOffer != nil && h.pendingOffer != h.offer {
		h.forgetOffer(h.pendingOffer)
	}
	h.pendingOffer = offer
	h.offerMime = ""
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

// selectOffer is device_selection.
func (h *hostState) selectOffer(offer *wl.DataOffer) {
	if h.offer != nil && h.offer != offer {
		h.forgetOffer(h.offer)
	}
	h.offer = offer
	if offer == nil {
		h.pendingOffer = nil
		h.offerMime = ""
	}
}

// readOfferText receives one mime type from an offer into a pipe.
func readOfferText(offer wl.Proxy, opcode uint32, mime string) (string, bool) {
	if offer == nil || mime == "" {
		return "", false
	}
	var fds [2]int
	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		return "", false
	}
	_ = writeString(offer, opcode, mime, fds[1])
	_ = unix.Close(fds[1])
	var out []byte
	deadline := time.Now().Add(300 * time.Millisecond)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		pfd := []unix.PollFd{{Fd: int32(fds[0]), Events: unix.POLLIN}}
		n, err := unix.Poll(pfd, int(left/time.Millisecond))
		if err != nil || n <= 0 {
			break
		}
		buf := make([]byte, 4096)
		nr, err := unix.Read(fds[0], buf)
		if nr <= 0 || err != nil {
			break
		}
		out = append(out, buf[:nr]...)
	}
	_ = unix.Close(fds[0])
	if out == nil {
		return "", false
	}
	return string(out), true
}

// writeAll is a data source's send: the whole buffer, then close.
func writeAll(fd int, data string) {
	for len(data) > 0 {
		n, err := unix.Write(fd, []byte(data))
		if n <= 0 || err != nil {
			break
		}
		data = data[n:]
	}
	_ = unix.Close(fd)
}

// clipboardGet is host_clipboard_get.
func (h *hostState) clipboardGet() (string, bool) {
	h.clipMu.Lock()
	own := h.source != nil
	text := h.clipText
	h.clipMu.Unlock()
	if own {
		return text, true // ours
	}
	return readOfferText(h.offer, 1, h.offerMime)
}

// clipboardSet is host_clipboard_set.
func (h *hostState) clipboardSet(text string) {
	if h.dataManager == nil || h.dataDevice == nil {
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
		writeAll(e.Fd, data)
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

// -- cursor name helpers --

// cursorNames is GHOST_SystemWayland's cursor table (X11's shapes).
var cursorNames = map[int]string{
	kit.CursorDefault:    cursor.LeftPtr,
	kit.CursorEW:         "sb_h_double_arrow",
	kit.CursorNS:         "sb_v_double_arrow",
	kit.CursorText:       cursor.Xterm,
	kit.CursorCrosshair:  "crosshair",
	kit.CursorHand:       "hand2",
	kit.CursorMove:       "fleur",
	kit.CursorNone:       cursor.LeftPtr,
	kit.CursorNESW:       "bottom_left_corner",
	kit.CursorNWSE:       "bottom_right_corner",
	kit.CursorNotAllowed: "X_cursor",
	kit.CursorWait:       cursor.Watch,
	kit.CursorProgress:   cursor.Watch,
}
