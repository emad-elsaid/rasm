// SPDX-License-Identifier: GPL-3.0-or-later

// Cursor shapes shared by the hosts, one row per input cursor.

package hostutil

import "github.com/emad-elsaid/rasm/input"

// CursorFor clamps unknown cursors to the default shape.
func CursorFor(c int) CursorShape {
	if c < 0 || c > input.CursorProgress {
		c = input.CursorDefault
	}

	return [...]CursorShape{
		input.CursorDefault:    {68, "left_ptr", "default"},
		input.CursorEW:         {108, "sb_h_double_arrow", "ew-resize"},
		input.CursorNS:         {116, "sb_v_double_arrow", "ns-resize"},
		input.CursorText:       {152, "xterm", "text"},
		input.CursorCrosshair:  {34, "crosshair", "crosshair"},
		input.CursorHand:       {60, "hand2", "pointer"},
		input.CursorMove:       {52, "fleur", "move"},
		input.CursorNone:       {68, "left_ptr", "none"},
		input.CursorNESW:       {12, "bottom_left_corner", "nesw-resize"},
		input.CursorNWSE:       {14, "bottom_right_corner", "nwse-resize"},
		input.CursorNotAllowed: {24, "crossed_circle", "not-allowed"},
		input.CursorWait:       {150, "watch", "wait"},
		input.CursorProgress:   {150, "watch", "progress"},
	}[c]
}
