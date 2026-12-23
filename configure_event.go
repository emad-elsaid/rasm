// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ConfigureEvent is EvConfigure: the node's geometry changed.
type ConfigureEvent struct {
	N    *Base
	W, H int
}

// EventKind returns EvConfigure.
func (ConfigureEvent) EventKind() EventKind {
	return BuiltinKind(EvConfigure)
}
