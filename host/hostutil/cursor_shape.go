// SPDX-License-Identifier: GPL-3.0-or-later

package hostutil

// CursorShape is one Rasm cursor in each host's vocabulary.
type CursorShape struct {
	X11Glyph uint16
	Wayland  string
	CSS      string
}
