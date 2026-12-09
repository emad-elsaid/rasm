// Package core is Blender's blenlib: the subset the kit uses.
// Rctf is the one float rectangle the screen drawing needs.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package core

// Rctf is Blender's rctf: Xmin, Xmax, Ymin, Ymax (max exclusive in the
// kit's use).
type Rctf struct {
	Xmin, Xmax, Ymin, Ymax float32
}
