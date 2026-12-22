//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// wp_cursor_shape_manager_v1: the compositor draws the pointer.

package wayland

import (
	"github.com/emad-elsaid/rasm"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
)

// cursorShape is wp_cursor_shape_device_v1.shape.
type cursorShape uint32

const (
	shapeDefault    cursorShape = 1
	shapePointer    cursorShape = 4
	shapeProgress   cursorShape = 5
	shapeWait       cursorShape = 6
	shapeCrosshair  cursorShape = 8
	shapeText       cursorShape = 9
	shapeMove       cursorShape = 13
	shapeNotAllowed cursorShape = 15
	shapeEWResize   cursorShape = 26
	shapeNSResize   cursorShape = 27
	shapeNESWResize cursorShape = 28
	shapeNWSEResize cursorShape = 29
	shapeAllScroll  cursorShape = 32
)

// shared: the cursor-shape protocol assigns fixed IDs across compositors.
var cursorShapes = map[int]cursorShape{
	rasm.CursorDefault:    shapeDefault,
	rasm.CursorEW:         shapeEWResize,
	rasm.CursorNS:         shapeNSResize,
	rasm.CursorText:       shapeText,
	rasm.CursorCrosshair:  shapeCrosshair,
	rasm.CursorHand:       shapePointer,
	rasm.CursorMove:       shapeMove,
	rasm.CursorNESW:       shapeNESWResize,
	rasm.CursorNWSE:       shapeNWSEResize,
	rasm.CursorNotAllowed: shapeNotAllowed,
	rasm.CursorWait:       shapeWait,
	rasm.CursorProgress:   shapeProgress,
}

// cursorShapeFor maps a Rasm cursor to the protocol shape.
func cursorShapeFor(c int) uint32 {
	if s, ok := cursorShapes[c]; ok {
		return uint32(s)
	}

	return uint32(shapeDefault)
}

// cursorShapeManager is wp_cursor_shape_manager_v1; it has no events.
type cursorShapeManager struct {
	wl.BaseProxy
}

func (m *cursorShapeManager) Dispatch(uint32, int, []byte) {}

// cursorShapeDevice is wp_cursor_shape_device_v1; it has no events.
type cursorShapeDevice struct {
	wl.BaseProxy
}

func (d *cursorShapeDevice) Dispatch(uint32, int, []byte) {}

// SetShape is wp_cursor_shape_device_v1.set_shape.
func (d *cursorShapeDevice) SetShape(serial uint32, shape uint32) error {
	return writeIDs(d, 1, serial, shape)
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
