// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// Region stores the layout and visibility of a screen area's child.
type Region struct {
	Type             int
	Alignment        int
	Flag             int
	FlagFullscreen   int
	SizeX, SizeY     int // unscaled; 1 or less: the type's preferred size
	MaxSize          int // unscaled; 0: none
	Overlap          bool
	OverlapOff       bool // the "overlap" property turned it off
	Visible          bool
	WinRct           image.Rectangle
	WinX, WinY       int
	OffsetX, OffsetY int    // floating regions: moved by the user
	Key              string // toggle hotkey ("n", "t", "ctrl+]"), "" none
}
