// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// DragEvent is one destination event; Text and URIs are empty before a drop.
type DragEvent struct {
	Phase DragPhase
	X, Y  float64
	Mime  string
	Text  string
	URIs  []string
}
