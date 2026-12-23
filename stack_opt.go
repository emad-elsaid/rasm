// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// StackOpt configures the spacing, padding and alignment of a stack.
type StackOpt struct {
	Opt
	Align   bool // join the children into one block
	Spacing *int // gap in px; nil keeps the theme gap
	Padding int  // inside padding in px
}
