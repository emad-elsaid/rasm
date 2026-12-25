// SPDX-License-Identifier: GPL-3.0-or-later

package scrollbar

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Scrollbar.
type Opt struct {
	rasm.Opt
	Tooltip     rasm.Widget
	Horizontal  bool
	First, Last float64 // first and last visible fractions; 0 keeps the default
}
