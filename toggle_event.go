// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ToggleEvent is EvToggle. Column >= 0 is a tree toggle column; Column
// -1 is a panel pin or a tree expand/collapse, by class.
type ToggleEvent struct {
	N      *Base
	Column int
	On     bool
	Item   any
}

// EventKind returns EvToggle.
func (ToggleEvent) EventKind() EventKind {
	return BuiltinKind(EvToggle)
}
