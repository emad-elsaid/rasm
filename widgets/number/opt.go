// SPDX-License-Identifier: GPL-3.0-or-later

package number

import "github.com/emad-elsaid/rasm"

// Opt configures bounds, formatting and change notifications for a number field.
type Opt struct {
	rasm.Opt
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
