// SPDX-License-Identifier: GPL-3.0-or-later

package xypad

import "github.com/emad-elsaid/rasm"

// Axis defines one coordinate range and an optional pointer snap interval.
type Axis struct {
	Min, Max, Step float64
}

// Opt gives each axis independent bounds, defaulting to zero through one.
type Opt struct {
	rasm.Opt
	X, Y     Axis
	OnChange func(x, y float64)
}
