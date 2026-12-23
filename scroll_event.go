// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ScrollEvent is EvScroll: a scrollbar request. Mode 0 moveto (Amount is
// the fraction), 1 units, 2 pages.
type ScrollEvent struct {
	N      *Base
	Mode   int
	Amount float64
}

// EventKind returns EvScroll.
func (ScrollEvent) EventKind() EventKind {
	return BuiltinKind(EvScroll)
}
