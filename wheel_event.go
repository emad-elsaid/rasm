// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// WheelEvent is EvWheel: Delta is the discrete steps, Precise the
// fractional distance; Lx, Ly are relative to the node.
type WheelEvent struct {
	N       *Base
	Delta   float64
	Precise float64
	Mods    int
	Button  int
	Phase   int
	Lx, Ly  int
}

// EventKind returns EvWheel.
func (WheelEvent) EventKind() EventKind {
	return BuiltinKind(EvWheel)
}
