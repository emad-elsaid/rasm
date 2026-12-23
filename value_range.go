// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ValueRange constrains a scalar to optional lower and upper limits.
type ValueRange struct {
	Scalar
	HasMin, HasMax bool
	Vmin, Vmax     float64
}

// SetMin sets the lower bound for numeric input.
func (v *ValueRange) SetMin(value float64) {
	n := v.owner
	n.Stale()

	v.Vmin = value
	v.HasMin = true
}

// SetMax sets the upper bound for numeric input.
func (v *ValueRange) SetMax(value float64) {
	n := v.owner
	n.Stale()

	v.Vmax = value
	v.HasMax = true
}

func (r *ValueRange) clamp(v float64) float64 {
	if r.HasMin && v < r.Vmin {
		v = r.Vmin
	}

	if r.HasMax && v > r.Vmax {
		v = r.Vmax
	}

	return v
}
