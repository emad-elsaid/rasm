// SPDX-License-Identifier: GPL-3.0-or-later

package column

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Opt configures the column layout.
type Opt struct {
	rasm.Opt
	Tooltip string
	Items   []flex.Item // Initial layout rules in child order.
	Align   bool        // join the children into one block
	Spacing *int        // gap in px; nil keeps the theme gap
	Padding int         // inside padding in px
}
