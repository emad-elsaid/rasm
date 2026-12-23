// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// WindowCallbacks receives window events with Data passed through to each handler.
type WindowCallbacks struct {
	Data    any
	OnTimer func(data any, win HostWindow, id int)
	OnClose func(data any, win HostWindow) bool
	OnFrame func(data any, win HostWindow)
	OnFocus func(data any, win HostWindow, active bool)
	HitTest func(data any, win HostWindow, x, y int)
}
