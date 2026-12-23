// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// A11yNode represents a flat tree entry with parents before children and siblings in reading order.
type A11yNode struct {
	ID          A11yID
	Parent      int32  // index of the parent; -1: a child of the subtree's holder
	Role        uint16 // Role*
	Level       uint16 // headings 1..6, tree items' depth; 0: none
	Flags       uint32 // A11y* flags
	Name        string
	Description string
	Value       string
	X, Y, W, H  float32 // bounds in window pixels
	Num         float64
	Min, Max    float64 // NaN: unbounded
	Step        float64
	Widget      *Base // a subtree: a Rasm node shown here, named as given
}
