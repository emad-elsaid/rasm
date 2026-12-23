// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ResizeEvent is EvResize: an area's region was resized.
type ResizeEvent struct {
	N      *Base
	Side   int
	Active bool
}

// EventKind returns EvResize.
func (ResizeEvent) EventKind() EventKind {
	return BuiltinKind(EvResize)
}
