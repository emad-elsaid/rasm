// SPDX-License-Identifier: GPL-3.0-or-later

package badge

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
)

// Opt is Badge's option set.
type Opt struct {
	rasm.Opt
	Tooltip   rasm.Widget
	Color     *colors.Color // nil keeps the theme accent
	TextColor *colors.Color // nil keeps the theme text color
}
