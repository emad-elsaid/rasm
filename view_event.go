// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ViewEvent is EvView: a scrolled view moved.
type ViewEvent struct{ N *Base }

// EventKind returns EvView.
func (ViewEvent) EventKind() EventKind {
	return BuiltinKind(EvView)
}
