// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// CallEvent is EvCall: a menu item or hotkey invoked a callable.
type CallEvent struct {
	N  *Base
	Fn any
}

// EventKind returns EvCall.
func (CallEvent) EventKind() EventKind {
	return BuiltinKind(EvCall)
}
