// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// RenameEvent is EvRename: a row's new text.
type RenameEvent struct {
	N    *Base
	Row  int
	Text string
}

// EventKind returns EvRename.
func (RenameEvent) EventKind() EventKind {
	return BuiltinKind(EvRename)
}
