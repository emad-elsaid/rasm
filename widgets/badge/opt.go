// SPDX-License-Identifier: GPL-3.0-or-later

package badge

import (
	"github.com/emad-elsaid/rasm"
)

// Opt is Badge's option set.
type Opt struct {
	rasm.Opt
	Tooltip   rasm.Widget
	Color     *rasm.Color // nil keeps the theme accent
	TextColor *rasm.Color // nil keeps the theme text color
}
