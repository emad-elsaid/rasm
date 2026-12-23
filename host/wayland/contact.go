//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

// Contact tracks an active wl_touch point in its target window.
type Contact struct {
	win *Window
	id  int32
	x   float64
	y   float64
}
