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
	kit.CursorDefault:    CursorShape{68, "left_ptr", "default"},
	kit.CursorEW:         CursorShape{108, "sb_h_double_arrow", "ew-resize"},
	kit.CursorNS:         CursorShape{116, "sb_v_double_arrow", "ns-resize"},
	kit.CursorText:       CursorShape{152, "xterm", "text"},
	kit.CursorCrosshair:  CursorShape{34, "crosshair", "crosshair"},
	kit.CursorHand:       CursorShape{60, "hand2", "pointer"},
	kit.CursorMove:       CursorShape{52, "fleur", "move"},
	kit.CursorNone:       CursorShape{68, "left_ptr", "none"},
	kit.CursorNESW:       CursorShape{12, "bottom_left_corner", "nesw-resize"},
	kit.CursorNWSE:       CursorShape{14, "bottom_right_corner", "nwse-resize"},
	kit.CursorNotAllowed: CursorShape{24, "crossed_circle", "not-allowed"},
	kit.CursorWait:       CursorShape{150, "watch", "wait"},
	kit.CursorProgress:   CursorShape{150, "watch", "progress"},
}

// CursorFor clamps unknown cursors to the default shape.
func CursorFor(c int) CursorShape {
	if c < 0 || c >= len(Cursors) {
		return Cursors[kit.CursorDefault]
	}
	return Cursors[c]
}
