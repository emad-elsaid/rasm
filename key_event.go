// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// KeyEvent is EvKey: a key press. Releases arrive as KeyReleaseEvent.
type KeyEvent struct {
	N      *Base
	Text   string
	Keysym string
	Mods   int
	Down   bool
}

// EventKind returns EvKey.
func (KeyEvent) EventKind() EventKind {
	return BuiltinKind(EvKey)
}
