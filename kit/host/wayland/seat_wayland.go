//go:build linux && !js

// Seat devices dispatched by hand; the client type-asserts event surfaces.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
)

type pointerProxy struct {
	wl.BaseProxy
	h *hostState
}

type keyboardProxy struct {
	wl.BaseProxy
	h *hostState
}

type touchProxy struct {
	wl.BaseProxy
	h *hostState
}

// surfaceByID is find_window by wl_surface id.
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

func (p *pointerProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // enter(serial, surface, surface_x, surface_y)
		serial := wl.Uint32(data[0:])
		s := p.h.surfaceByID(wl.Uint32(data[4:]))
		x, y := wl.Fixed(data[8:]), wl.Fixed(data[12:])
		p.h.post(func() { p.h.pointerEnter(wl.PointerEnterEvent{Serial: serial, Surface: s, SurfaceX: x, SurfaceY: y}) })
	case 1: // leave(serial, surface)
		serial := wl.Uint32(data[0:])
		s := p.h.surfaceByID(wl.Uint32(data[4:]))
		p.h.post(func() { p.h.pointerLeave(wl.PointerLeaveEvent{Serial: serial, Surface: s}) })
	case 2: // motion(time, surface_x, surface_y)
		t := wl.Uint32(data[0:])
		x, y := wl.Fixed(data[4:]), wl.Fixed(data[8:])
		p.h.post(func() { p.h.pointerMotion(wl.PointerMotionEvent{Time: t, SurfaceX: x, SurfaceY: y}) })
	case 3: // button(serial, time, button, state)
		e := wl.PointerButtonEvent{
			Serial: wl.Uint32(data[0:]), Time: wl.Uint32(data[4:]),
			Button: wl.Uint32(data[8:]), State: wl.Uint32(data[12:]),
		}
		p.h.post(func() { p.h.pointerButton(e) })
	case 4: // axis(time, axis, value)
		e := wl.PointerAxisEvent{Time: wl.Uint32(data[0:]), Axis: wl.Uint32(data[4:]), Value: wl.Fixed(data[8:])}
		p.h.post(func() { p.h.pointerAxis(e) })
	}
}

// encodeSetCursor is wl_pointer.set_cursor; hotspots are int32, not wl_fixed.
func encodeSetCursor(id, serial, surface uint32, hotspotX, hotspotY int32) []byte {
	const total = 8 + 4 + 4 + 4 + 4
	buf := make([]byte, total)
	wl.PutUint32(buf[0:], id)
	wl.PutUint32(buf[4:], uint32(total<<16)) // opcode 0
	wl.PutUint32(buf[8:], serial)
	wl.PutUint32(buf[12:], surface)
	wl.PutUint32(buf[16:], uint32(hotspotX))
	wl.PutUint32(buf[20:], uint32(hotspotY))
	return buf
}

// SetCursor is wl_pointer.set_cursor.
func (p *pointerProxy) SetCursor(serial uint32, surface *wl.Surface, hotspotX, hotspotY int32) error {
	surf := uint32(0)
	if surface != nil {
		surf = surface.ID()
	}
	return p.Context().WriteMsg(encodeSetCursor(p.ID(), serial, surf, hotspotX, hotspotY), nil)
}

// Release is wl_pointer.release.
func (p *pointerProxy) Release() error {
	return writeIDs(p, 1)
}

func (k *keyboardProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // keymap(format, fd, size)
		format, size := wl.Uint32(data[0:]), wl.Uint32(data[4:])
		if fd < 0 {
			fd = k.h.pendingFD
		}
		k.h.pendingFD = -1
		k.h.post(func() { k.h.installKeymap(fd, int(size), format) })
	case 1: // enter(serial, surface, keys)
		serial := wl.Uint32(data[0:])
		s := k.h.surfaceByID(wl.Uint32(data[4:]))
		k.h.post(func() { k.h.keyboardEnter(wl.KeyboardEnterEvent{Serial: serial, Surface: s}) })
	case 2: // leave(serial, surface)
		serial := wl.Uint32(data[0:])
		s := k.h.surfaceByID(wl.Uint32(data[4:]))
		k.h.post(func() { k.h.keyboardLeave(wl.KeyboardLeaveEvent{Serial: serial, Surface: s}) })
	case 3: // key(serial, time, key, state)
		e := wl.KeyboardKeyEvent{
			Serial: wl.Uint32(data[0:]), Time: wl.Uint32(data[4:]),
			Key: wl.Uint32(data[8:]), State: wl.Uint32(data[12:]),
		}
		k.h.post(func() { k.h.keyboardKey(e) })
	case 4: // modifiers(serial, depressed, latched, locked, group)
		e := wl.KeyboardModifiersEvent{
			Serial: wl.Uint32(data[0:]), ModsDepressed: wl.Uint32(data[4:]),
			ModsLatched: wl.Uint32(data[8:]), ModsLocked: wl.Uint32(data[12:]),
			Group: wl.Uint32(data[16:]),
		}
		k.h.post(func() { k.h.keyboardModifiers(e) })
	case 5: // repeat_info(rate, delay)
		rate, delay := int32(wl.Uint32(data[0:])), int32(wl.Uint32(data[4:]))
		k.h.post(func() { k.h.keyboardRepeatInfo(wl.KeyboardRepeatInfoEvent{Rate: rate, Delay: delay}) })
	}
}

// Release is wl_keyboard.release.
func (k *keyboardProxy) Release() error {
	return writeIDs(k, 1)
}

func (t *touchProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // down(serial, time, surface, id, x, y)
		e := wl.TouchDownEvent{
			Serial: wl.Uint32(data[0:]), Time: wl.Uint32(data[4:]),
			Surface: t.h.surfaceByID(wl.Uint32(data[8:])), Id: int32(wl.Uint32(data[12:])),
			X: wl.Fixed(data[16:]), Y: wl.Fixed(data[20:]),
		}
		t.h.post(func() { t.h.touchDown(e) })
	case 1: // up(serial, time, id)
		e := wl.TouchUpEvent{Serial: wl.Uint32(data[0:]), Time: wl.Uint32(data[4:]), Id: int32(wl.Uint32(data[8:]))}
		t.h.post(func() { t.h.touchUp(e) })
	case 2: // motion(time, id, x, y)
		e := wl.TouchMotionEvent{
			Time: wl.Uint32(data[0:]), Id: int32(wl.Uint32(data[4:])),
			X: wl.Fixed(data[8:]), Y: wl.Fixed(data[12:]),
		}
		t.h.post(func() { t.h.touchMotion(e) })
	case 4: // cancel
		t.h.post(func() { t.h.contactsCancel(nil) })
	}
}

// Release is wl_touch.release.
func (t *touchProxy) Release() error {
	return writeIDs(t, 1)
}

// newSeatDevice creates and registers one hand-dispatched seat object.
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
