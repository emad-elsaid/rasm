// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ClickEvent is EvClick: a button or row was clicked.
type ClickEvent struct {
	N     *Base
	Index float64
}

// EventKind returns EvClick.
func (ClickEvent) EventKind() EventKind {
	return BuiltinKind(EvClick)
}
