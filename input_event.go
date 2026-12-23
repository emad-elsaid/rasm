// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// InputEvent describes input at a node in window and node-relative coordinates.
type InputEvent struct {
	X, Y           int // window
	Lx, Ly         int // relative to the node
	Dx, Dy         int // since press
	Mods           int
	Button         int // pressed or released button; zero for other events
	Delta          int
	Inside         bool
	Dragged        bool
	Text           string
	Keysym         string
	WheelX, WheelY float32 // precise scroll deltas
	Phase          int     // how a scroll came
}
