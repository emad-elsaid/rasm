// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the track, defaulting to continuous input from zero to one.
type Opt struct {
	kit.Opt
	Min, Max float64
	Step     float64
	OnChange func(low, high float64)
}
