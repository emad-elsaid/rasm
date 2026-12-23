// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// keyBinding associates a key and its modifiers with a callback reference.
type keyBinding struct {
	Mods   int
	Keysym string
	Ref    any
}
