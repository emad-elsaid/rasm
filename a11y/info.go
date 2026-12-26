// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// Info describes the role, window bounds and interaction capabilities of a widget.
type Info struct {
	Role                            int
	X, Y, W, H                      int
	Interactive, Value, Collapsible bool
	Popup, Multiline                bool
}
