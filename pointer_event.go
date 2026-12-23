// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// PointerEvent reports a pointer action; context clicks use window coordinates.
type PointerEvent struct {
	N      *Base
	Kind   int
	Mods   int
	Button int
	X, Y   int
}

// EventKind returns the pointer action.
func (e PointerEvent) EventKind() EventKind {
	return BuiltinKind(e.Kind)
}
