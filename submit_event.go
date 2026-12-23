// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// SubmitEvent is EvSubmit: a text field was confirmed.
type SubmitEvent struct {
	N    *Base
	A, B float64
}

// EventKind returns EvSubmit.
func (SubmitEvent) EventKind() EventKind {
	return BuiltinKind(EvSubmit)
}
