// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// AreaEvent is EvArea: a screen area notice.
type AreaEvent struct {
	N    *Base
	A, B int
}

// EventKind returns EvArea.
func (AreaEvent) EventKind() EventKind {
	return BuiltinKind(EvArea)
}
