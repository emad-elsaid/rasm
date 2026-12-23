// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// RawEvent carries a kind with no typed payload yet (accessibility).
type RawEvent struct {
	N    *Base
	Kind int
	Ref  any
	A, B float64
}

// EventKind returns the original event kind.
func (e RawEvent) EventKind() EventKind {
	return BuiltinKind(e.Kind)
}
