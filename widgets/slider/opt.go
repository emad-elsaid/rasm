// SPDX-License-Identifier: GPL-3.0-or-later

package slider

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures numeric editing with a default range of 0 to 1.
type Opt struct {
	rasm.Opt
	Tooltip      rasm.Widget
	Min, Max     *float64
	Step         *float64
	Precision    *int
	Integer      bool
	Default      *float64
	Suffix       string
	Units        map[string]float64 // Input suffixes mapped to multipliers in the displayed unit.
	OnChange     func(value float64)
	OnScrubStart func() func() // Returns an optional rollback for state outside the numeric field.
}
