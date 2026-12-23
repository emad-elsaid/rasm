// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"math"
	"strconv"

	"github.com/emad-elsaid/rasm/core"
)

// NumericRange adds stepping, rounding and formatting to a bounded value.
type NumericRange struct {
	ValueRange
	Integer   bool
	Step      float64
	Precision int
	Suffix    string
}

// Bounds reports limits, increment and which limits are active.
func (v *NumericRange) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return v.Vmin, v.Vmax, v.Step, v.HasMin, v.HasMax
}

// FormatNumber formats a value using the field's integer and precision settings.
func (r *NumericRange) FormatNumber(v float64) string {
	if r.Integer {
		return strconv.Itoa(int(math.Floor(v + 0.5)))
	}

	prec := r.Precision
	if prec <= 6 {
		prec = core.CalcFloatPrecision(prec, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// SetSuffix sets the text appended to the displayed value.
func (v *NumericRange) SetSuffix(s string) {
	n := v.owner
	n.Stale()

	v.Suffix = s

	Invalidate(n)
}

// SetStep sets the increment used for numeric adjustments.
func (v *NumericRange) SetStep(value float64) {
	n := v.owner
	n.Stale()

	v.Step = value
}

// SetPrecision sets the number of decimal places displayed.
func (v *NumericRange) SetPrecision(p int) {
	n := v.owner
	n.Stale()

	v.Precision = p

	Invalidate(n)
}

// SetInteger switches numeric input to whole values.
func (v *NumericRange) SetInteger(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Integer, on, false)
}

func (r *NumericRange) attachTo(n *Base) {
	r.owner = n
	r.Precision = cmp.Or(r.Precision, 3)
	r.Step = cmp.Or(r.Step, 0.1)
	r.Vmax = cmp.Or(r.Vmax, 1)
}

func (r *NumericRange) clamp(v float64) float64 {
	v = r.ValueRange.clamp(v)
	if r.Integer {
		v = math.Floor(v + 0.5)
	}

	return v
}
