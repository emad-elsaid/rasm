// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// KeyBinding associates a key and its modifiers with a callback reference.
type KeyBinding struct {
	Mods   int
	Keysym string
	Ref    any
}
