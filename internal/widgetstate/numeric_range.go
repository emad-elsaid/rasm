// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"cmp"
	"math"
	"math/bits"
	"strconv"

	"github.com/emad-elsaid/rasm"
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
		prec = calcFloatPrecision(prec, v)
	}

	return strconv.FormatFloat(v, 'f', prec, 64)
}

// SetSuffix sets the text appended to the displayed value.
func (v *NumericRange) SetSuffix(s string) {
	n := v.OwnerBase()
	n.Stale()

	v.Suffix = s

	n.Invalidate()
}

// SetStep sets the increment used for numeric adjustments.
func (v *NumericRange) SetStep(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Step = value
}

// SetPrecision sets the number of decimal places displayed.
func (v *NumericRange) SetPrecision(p int) {
	n := v.OwnerBase()
	n.Stale()

	v.Precision = p

	n.Invalidate()
}

// SetInteger switches numeric input to whole values.
func (v *NumericRange) SetInteger(on bool) {
	n := v.OwnerBase()
	n.UpdateStyle(&v.Integer, on, false)
}

// AttachTo initializes the component when its owner is constructed.
func (r *NumericRange) AttachTo(n *rasm.Base) {
	r.Binding.AttachTo(n)

	r.Precision = cmp.Or(r.Precision, 3)
	r.Step = cmp.Or(r.Step, 0.1)
	r.Vmax = cmp.Or(r.Vmax, 1)
}

// Clamp applies the value constraints of this control.
func (r *NumericRange) Clamp(v float64) float64 {
	v = r.ValueRange.Clamp(v)
	if r.Integer {
		v = math.Floor(v + 0.5)
	}

	return v
}

const uiPrecisionFloatMax = 6

const maxPow = 10000000.0 // One guard digit beyond the display precision.

// calcFloatPrecision returns the decimal places to display, increasing precision for small values.
func calcFloatPrecision(prec int, value float64) int {
	prec = min(max(prec, 0), uiPrecisionFloatMax)

	// Only small values need extra decimal places.
	value = math.Abs(value)
	if value < math.Pow10(-prec) && value > 1.0/maxPow {
		valueI := int(math.Round(value * maxPow))
		if valueI != 0 {
			const precSpan = 3 // show: 0.01001, 5 would allow 0.0100001

			precMin := -1

			var decFlag uint

			i := uiPrecisionFloatMax
			for i != 0 && valueI != 0 {
				if valueI%10 != 0 {
					decFlag |= 1 << i

					precMin = i
				}

				valueI /= 10
				i--
			}

			// a small value whose second-to-last digit is nonzero uses it
			decFlag = (decFlag >> (precMin + 1)) & ((1 << precSpan) - 1)
			prec = max(precMin+bits.Len(decFlag), prec)
		}
	}

	return min(max(prec, 0), uiPrecisionFloatMax)
}
