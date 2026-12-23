// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// GestureEvent is EvGesture.
type GestureEvent struct {
	N      *Base
	Kind   int
	Amount float32
	Mods   int
	X, Y   int
}

// EventKind returns EvGesture.
func (GestureEvent) EventKind() EventKind {
	return BuiltinKind(EvGesture)
}
