// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// KeyReleaseEvent is EvKeyRelease.
type KeyReleaseEvent struct {
	N      *Base
	Keysym string
	Mods   int
}

// EventKind returns EvKeyRelease.
func (KeyReleaseEvent) EventKind() EventKind {
	return BuiltinKind(EvKeyRelease)
}
