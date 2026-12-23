// SPDX-License-Identifier: GPL-3.0-or-later

package xypad

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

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

func (a Axis) normalized() Axis {
	if span := a.Max - a.Min; !(span > 0 && span <= math.MaxFloat64) {
		a.Min, a.Max = 0, 1
	}

	if !(a.Step > 0 && a.Step <= a.Max-a.Min) {
		a.Step = 0
	}

	return a
}

func (a Axis) at(t float64) float64 {
	if t <= 0 {
		return a.Min
	}

	if t >= 1 {
		return a.Max
	}

	v := t * (a.Max - a.Min)
	if a.Step > 0 {
		v = scalar.SnapStep(v, 0, a.Step)
	}

	return a.Min + v
}
