// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import "github.com/emad-elsaid/rasm"

// Node represents a flat tree entry with parents before children and siblings in reading order.
type Node struct {
	ID          ID
	Parent      int32  // index of the parent; -1: a child of the subtree's holder
	Role        uint16 // Role*
	Level       uint16 // headings 1..6, tree items' depth; 0: none
	Flags       uint32 // state and capability flags
	Name        string
	Description string
	Value       string
	X, Y, W, H  float32 // bounds in window pixels
	Num         float64
	Min, Max    float64 // NaN: unbounded
	Step        float64
	Widget      *rasm.Base // a subtree: a Rasm node shown here, named as given
}

// Items fills in accessibility data for individual items within a widget.
type Items interface {
	A11yItem(i int, r *Node) bool
}

// Actions performs accessibility actions on widget items.
type Actions interface {
	A11yDo(item, action int) int
}
