// SPDX-License-Identifier: GPL-3.0-or-later
// Cursor shapes shared by the hosts, one row per kit.Cursor* constant.

package hostutil

import "github.com/emad-elsaid/bui-go/kit"

// CursorShape is one kit cursor in each host's vocabulary.
type CursorShape struct {
	X11Glyph uint16
	Wayland  string
	CSS      string
}

// Cursors is indexed by kit.Cursor*.
var Cursors = [kit.CursorProgress + 1]CursorShape{
	kit.CursorDefault:    {68, "left_ptr", "default"},
	kit.CursorEW:         {108, "sb_h_double_arrow", "ew-resize"},
	kit.CursorNS:         {116, "sb_v_double_arrow", "ns-resize"},
	kit.CursorText:       {152, "xterm", "text"},
	kit.CursorCrosshair:  {34, "crosshair", "crosshair"},
	kit.CursorHand:       {60, "hand2", "pointer"},
	kit.CursorMove:       {52, "fleur", "move"},
	kit.CursorNone:       {68, "left_ptr", "none"},
	kit.CursorNESW:       {12, "bottom_left_corner", "nesw-resize"},
	kit.CursorNWSE:       {14, "bottom_right_corner", "nwse-resize"},
	kit.CursorNotAllowed: {24, "crossed_circle", "not-allowed"},
	kit.CursorWait:       {150, "watch", "wait"},
	kit.CursorProgress:   {150, "watch", "progress"},
}

// CursorFor clamps unknown cursors to the default shape.
func CursorFor(c int) CursorShape {
	if c < 0 || c >= len(Cursors) {
		return Cursors[kit.CursorDefault]
	}

	return Cursors[c]
}
