// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ChangeEvent is EvChange: the node's value changed. A is the new value,
// a row index, or a node-editor opcode, by class; B is its payload.
type ChangeEvent struct {
	N    *Base
	A, B float64
	Item any // the host item, for tree/list changes
}

// EventKind returns EvChange.
func (ChangeEvent) EventKind() EventKind {
	return BuiltinKind(EvChange)
}
