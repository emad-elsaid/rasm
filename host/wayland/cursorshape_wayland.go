//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// wp_cursor_shape_manager_v1: the compositor draws the pointer.

package wayland

import (
	"github.com/emad-elsaid/rasm/input"
	"github.com/rajveermalviya/go-wayland/wayland/client"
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

func lookupCursorShape(c int) (cursorShape, bool) {
	switch c {
	case input.CursorDefault:
		return shapeDefault, true
	case input.CursorEW:
		return shapeEWResize, true
	case input.CursorNS:
		return shapeNSResize, true
	case input.CursorText:
		return shapeText, true
	case input.CursorCrosshair:
		return shapeCrosshair, true
	case input.CursorHand:
		return shapePointer, true
	case input.CursorMove:
		return shapeMove, true
	case input.CursorNESW:
		return shapeNESWResize, true
	case input.CursorNWSE:
		return shapeNWSEResize, true
	case input.CursorNotAllowed:
		return shapeNotAllowed, true
	case input.CursorWait:
		return shapeWait, true
	case input.CursorProgress:
		return shapeProgress, true
	}

	return shapeDefault, false
}

// cursorShapeFor maps a Rasm cursor to the protocol shape.
func cursorShapeFor(c int) uint32 {
	shape, _ := lookupCursorShape(c)

	return uint32(shape)
}

// cursorShapeManager is wp_cursor_shape_manager_v1; it has no events.
type cursorShapeManager struct {
	client.BaseProxy
}

func (m *cursorShapeManager) Dispatch(uint32, int, []byte) {}

// cursorShapeDevice is wp_cursor_shape_device_v1; it has no events.
type cursorShapeDevice struct {
	client.BaseProxy
}

func (d *cursorShapeDevice) Dispatch(uint32, int, []byte) {}

// SetShape is wp_cursor_shape_device_v1.set_shape.
func (d *cursorShapeDevice) SetShape(serial uint32, shape uint32) error {
	return writeIDs(d, 1, serial, shape)
}
