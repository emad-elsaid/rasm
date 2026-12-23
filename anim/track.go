// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Track holds the keyframes and interpolation settings for one property.
type Track struct {
	Prop    int // Prop
	N       int // numbers per value: 1, or 4 for colors
	NKeys   int // values: 1 (to), 2 (from, to) or more (keyframes)
	Values  []float32
	Current []uint8 // per key: 1 = the value it has when the tween starts (nil: none)
	Rel     []int8  // per key: +1 / -1 relative to the start value (nil: none)
	Times   []float32
	Eases   []Ease // per segment (nkeys - 1) (nil: the tween's ease)
	Unit    int    // Unit* of the values
	From    bool   // values[0..] are where it starts; it goes to the current value
}
