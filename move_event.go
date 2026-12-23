// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// MoveEvent is EvMove: a row moved from one index to another.
type MoveEvent struct {
	N        *Base
	From, To int
}

// EventKind returns EvMove.
func (MoveEvent) EventKind() EventKind {
	return BuiltinKind(EvMove)
}
