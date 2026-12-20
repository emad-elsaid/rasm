// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import "github.com/emad-elsaid/rasm"

// Opt configures the track, defaulting to continuous input from zero to one.
type Opt struct {
	rasm.Opt
	Min, Max float64
	Step     float64
	OnChange func(low, high float64)
}
