//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Seat, input, cursor and clipboard half of the Wayland host.

package wayland

import (
	stdcontext "context"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	constraints "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-constraints-v1"
	gestures "github.com/rajveermalviya/go-wayland/wayland/unstable/pointer-gestures-v1"
	relative "github.com/rajveermalviya/go-wayland/wayland/unstable/relative-pointer-v1"
	"github.com/unxed/xkb-go"
	"golang.org/x/sys/unix"
)

const (
	evdevBtnLeft   = 0x110
	evdevBtnRight  = 0x111
	evdevBtnMiddle = 0x112
)

// -- seat: pointer --

// surfacePx converts a surface-local coordinate to raster pixels.
func (w *Window) surfacePx(v float64) float64 {
	w.mu.Lock()

	s := float64(w.rscale)
	w.mu.Unlock()

	return v * s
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

func (w *Window) relativeMotion(dx, dy float64) {
	h := w.host
	scale := w.surfacePx(1)

	h.px += dx * scale
	h.py += dy * scale
	w.ctx.Motion(int(h.px), int(h.py), h.modsNow())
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
	mods := h.modsNow() &^ rasm.Button1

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

// -- seat: keyboard --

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

// XKB_MOD_NAME_* indices: Shift, Control and Mod1 (Alt) are fixed in XKB.
const (
	xkbModShift = 1 << 0
	xkbModCtrl  = 1 << 2
	xkbModAlt   = 1 << 3
)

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

// -- clipboard --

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
