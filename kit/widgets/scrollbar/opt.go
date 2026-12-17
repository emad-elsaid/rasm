// SPDX-License-Identifier: GPL-3.0-or-later

package scrollbar

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures Scrollbar.
type Opt struct {
	kit.Opt
	Horizontal  bool
	First, Last float64 // Tk's first/last fractions, 0 leaves the kit default
}
