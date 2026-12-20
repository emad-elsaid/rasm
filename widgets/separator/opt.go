// SPDX-License-Identifier: GPL-3.0-or-later

package separator

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Separator.
type Opt struct {
	rasm.Opt
	Factor *float64 // widget units; nil keeps 0.5
	Line   bool
}
