//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Seat devices dispatched by hand; the client type-asserts event surfaces.

package wayland

import (
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

type pointerProxy struct {
	client.BaseProxy

	h      *hostState
	framed bool
	source client.PointerAxisSource
	dx, dy float64
}

type keyboardProxy struct {
	client.BaseProxy

	h *hostState
}

type touchProxy struct {
	client.BaseProxy

	h *hostState
}

func (p *pointerProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // enter(serial, surface, surface_x, surface_y)
		serial := client.Uint32(data[0:])
		s := p.h.surfaceByID(client.Uint32(data[4:]))
		x, y := client.Fixed(data[8:]), client.Fixed(data[12:])

		p.h.post(
			func() {
				p.h.pointerEnter(client.PointerEnterEvent{Serial: serial, Surface: s, SurfaceX: x, SurfaceY: y})
			},
		)

	case 1: // leave(serial, surface)
		serial := client.Uint32(data[0:])
		s := p.h.surfaceByID(client.Uint32(data[4:]))
		p.h.post(func() { p.h.pointerLeave(client.PointerLeaveEvent{Serial: serial, Surface: s}) })

	case 2: // motion(time, surface_x, surface_y)
		t := client.Uint32(data[0:])
		x, y := client.Fixed(data[4:]), client.Fixed(data[8:])

		p.h.post(func() { p.h.pointerMotion(client.PointerMotionEvent{Time: t, SurfaceX: x, SurfaceY: y}) })

	case 3: // button(serial, time, button, state)
		e := client.PointerButtonEvent{
			Serial: client.Uint32(data[0:]), Time: client.Uint32(data[4:]),
			Button: client.Uint32(data[8:]), State: client.Uint32(data[12:]),
		}

		p.h.post(func() { p.h.pointerButton(e) })

	case 4: // axis(time, axis, value)
		switch client.PointerAxis(client.Uint32(data[4:])) {
		case client.PointerAxisVerticalScroll:
			p.dy += client.Fixed(data[8:])
		case client.PointerAxisHorizontalScroll:
			p.dx += client.Fixed(data[8:])
		}

		if !p.framed {
			p.flushAxis()
		}

	case 5: // frame
		p.flushAxis()

	case 6: // axis_source
		p.source = client.PointerAxisSource(client.Uint32(data))
	}
}

// encodeSetCursor is wl_pointer.set_cursor; hotspots are int32, not wl_fixed.
func encodeSetCursor(id, serial, surface uint32, hotspotX, hotspotY int32) []byte {
	return encode(id, 0, serial, surface, hotspotX, hotspotY)
}

// SetCursor is wl_pointer.set_cursor.
func (p *pointerProxy) SetCursor(serial uint32, surface *client.Surface, hotspotX, hotspotY int32) error {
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

func (p *pointerProxy) flushAxis() {
	dx, dy, source := p.dx, p.dy, p.source

	p.dx, p.dy, p.source = 0, 0, client.PointerAxisSourceWheel

	if dx != 0 || dy != 0 {
		p.h.post(func() { p.h.pointerAxis(dx, dy, source) })
	}
}

func (k *keyboardProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // keymap(format, fd, size)
		if fd < 0 {
			fd = k.h.pendingFD
		}

		k.h.pendingFD = -1

		if len(data) < 8 {
			if fd >= 0 {
				_ = unix.Close(fd)
			}

			return
		}

		format, size := client.Uint32(data[0:]), client.Uint32(data[4:])

		if fd < 0 {
			return
		}

		k.h.postFD(fd, func() { k.h.installKeymap(fd, int(size), format) })

	case 1: // enter(serial, surface, keys)
		serial := client.Uint32(data[0:])
		s := k.h.surfaceByID(client.Uint32(data[4:]))
		k.h.post(func() { k.h.keyboardEnter(client.KeyboardEnterEvent{Serial: serial, Surface: s}) })

	case 2: // leave(serial, surface)
		serial := client.Uint32(data[0:])
		s := k.h.surfaceByID(client.Uint32(data[4:]))
		k.h.post(func() { k.h.keyboardLeave(client.KeyboardLeaveEvent{Serial: serial, Surface: s}) })

	case 3: // key(serial, time, key, state)
		e := client.KeyboardKeyEvent{
			Serial: client.Uint32(data[0:]), Time: client.Uint32(data[4:]),
			Key: client.Uint32(data[8:]), State: client.Uint32(data[12:]),
		}

		k.h.post(func() { k.h.keyboardKey(e) })

	case 4: // modifiers(serial, depressed, latched, locked, group)
		e := client.KeyboardModifiersEvent{
			Serial: client.Uint32(data[0:]), ModsDepressed: client.Uint32(data[4:]),
			ModsLatched: client.Uint32(data[8:]), ModsLocked: client.Uint32(data[12:]),
			Group: client.Uint32(data[16:]),
		}

		k.h.post(func() { k.h.keyboardModifiers(e) })

	case 5: // repeat_info(rate, delay)
		rate, delay := signedWord(data), signedWord(data[4:])

		k.h.post(func() { k.h.keyboardRepeatInfo(client.KeyboardRepeatInfoEvent{Rate: rate, Delay: delay}) })
	}
}

// Release is wl_keyboard.release.
func (k *keyboardProxy) Release() error {
	return writeIDs(k, 1)
}

func (t *touchProxy) Dispatch(opcode uint32, fd int, data []byte) {
	switch opcode {
	case 0: // down(serial, time, surface, id, x, y)
		e := client.TouchDownEvent{
			Serial: client.Uint32(data[0:]), Time: client.Uint32(data[4:]),
			Surface: t.h.surfaceByID(client.Uint32(data[8:])), Id: signedWord(data[12:]),
			X: client.Fixed(data[16:]), Y: client.Fixed(data[20:]),
		}
		t.h.post(func() { t.h.touchDown(e) })

	case 1: // up(serial, time, id)
		e := client.TouchUpEvent{
			Serial: client.Uint32(data[0:]),
			Time:   client.Uint32(data[4:]),
			Id:     signedWord(data[8:]),
		}

		t.h.post(func() { t.h.touchUp(e) })

	case 2: // motion(time, id, x, y)
		e := client.TouchMotionEvent{
			Time: client.Uint32(data[0:]), Id: signedWord(data[4:]),
			X: client.Fixed(data[8:]), Y: client.Fixed(data[12:]),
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
