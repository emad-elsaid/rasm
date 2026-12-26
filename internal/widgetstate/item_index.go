// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"math"
)

// ItemIndex stores a nonnegative integral selection without numeric formatting options.
type ItemIndex struct{ Scalar }

// Bounds reports the zero lower bound and unit increment of a selection.
func (*ItemIndex) Bounds() (float64, float64, float64, bool, bool) {
	return 0, 0, 1, true, false
}

// Clamp rounds the selection to a nonnegative index.
func (*ItemIndex) Clamp(v float64) float64 {
	return math.Floor(max(v, 0) + 0.5)
}
