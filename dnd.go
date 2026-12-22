// SPDX-License-Identifier: GPL-3.0-or-later

// Drag and drop destination events a window host can deliver.

package rasm

// DragPhase is the destination side of a drag.
type DragPhase int

const (
	// DragEnter arrives when a drag enters the window.
	DragEnter DragPhase = iota
	// DragMotion reports the pointer inside the window.
	DragMotion
	// DragLeave means the drag left or was cancelled.
	DragLeave
	// DragDrop carries the payload.
	DragDrop
)

// DragEvent is one destination event; Text and URIs are empty before a drop.
type DragEvent struct {
	Phase DragPhase
	X, Y  float64
	Mime  string
	Text  string
	URIs  []string
}
