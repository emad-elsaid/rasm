// SPDX-License-Identifier: GPL-3.0-or-later
// Cursor shapes shared by the hosts, one row per rasm.Cursor* constant.

package hostutil

import "github.com/emad-elsaid/rasm"

// CursorShape is one Rasm cursor in each host's vocabulary.
type CursorShape struct {
	X11Glyph uint16
	Wayland  string
	CSS      string
}

// Cursors is indexed by rasm.Cursor*.
var Cursors = [rasm.CursorProgress + 1]CursorShape{
	rasm.CursorDefault:    {68, "left_ptr", "default"},
	rasm.CursorEW:         {108, "sb_h_double_arrow", "ew-resize"},
	rasm.CursorNS:         {116, "sb_v_double_arrow", "ns-resize"},
	rasm.CursorText:       {152, "xterm", "text"},
	rasm.CursorCrosshair:  {34, "crosshair", "crosshair"},
	rasm.CursorHand:       {60, "hand2", "pointer"},
	rasm.CursorMove:       {52, "fleur", "move"},
	rasm.CursorNone:       {68, "left_ptr", "none"},
	rasm.CursorNESW:       {12, "bottom_left_corner", "nesw-resize"},
	rasm.CursorNWSE:       {14, "bottom_right_corner", "nwse-resize"},
	rasm.CursorNotAllowed: {24, "crossed_circle", "not-allowed"},
	rasm.CursorWait:       {150, "watch", "wait"},
	rasm.CursorProgress:   {150, "watch", "progress"},
} // shared: X11, Wayland and CSS names must agree for each cursor ID.

// CursorFor clamps unknown cursors to the default shape.
func CursorFor(c int) CursorShape {
	if c < 0 || c >= len(Cursors) {
		return Cursors[rasm.CursorDefault]
	}

	return Cursors[c]
}
