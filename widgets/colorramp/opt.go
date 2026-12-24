// SPDX-License-Identifier: GPL-3.0-or-later

package colorramp

import (
	"github.com/emad-elsaid/rasm"
)

// Opt selects the initial interpolation and receives sorted stops on change.
type Opt struct {
	rasm.Opt
	Align         bool
	Spacing       *int
	Padding       int
	Interpolation string // "Linear" (default), "Ease", "B-Spline", "Constant"
	OnChange      func(stops []ColorStop)
}
