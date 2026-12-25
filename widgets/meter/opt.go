// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures Meter.
type Opt struct {
	rasm.Opt
	Tooltip            rasm.Widget
	Min, Max           *float64
	Low, High, Optimum *float64
}
