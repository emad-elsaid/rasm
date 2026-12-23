// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ActivateEvent is EvActivate: a row was activated (double-click/Return).
type ActivateEvent struct {
	N     *Base
	Index int
}

// EventKind returns EvActivate.
func (ActivateEvent) EventKind() EventKind {
	return BuiltinKind(EvActivate)
}
