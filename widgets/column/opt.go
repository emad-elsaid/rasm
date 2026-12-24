// SPDX-License-Identifier: GPL-3.0-or-later

package column

import "github.com/emad-elsaid/rasm"

// Opt configures the column layout.
type Opt struct {
	rasm.Opt
	Align   bool // join the children into one block
	Spacing *int // gap in px; nil keeps the theme gap
	Padding int  // inside padding in px
}
