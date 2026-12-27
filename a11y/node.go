// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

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
	Widget      Source // a widget shown in this subtree, named as given
}

// Items describes visible slots; set Node.ID with ItemID when a slot can change targets.
type Items interface {
	A11yItem(i int, r *Node) bool
}

// Actions receives the current slot for a matched item, or -1 for the widget.
type Actions interface {
	A11yDo(item, action int) int
}
