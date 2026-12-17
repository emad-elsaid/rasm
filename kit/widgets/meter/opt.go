// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures Meter.
type Opt struct {
	kit.Opt
	Min, Max           *float64
	Low, High, Optimum *float64
}
