// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures linked number fields.
type Opt struct {
	rasm.Opt
	Tooltip   rasm.Widget // Hint for each axis.
	Axes      string      // per-field labels; "" uses "XYZW"
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64 // each field's reset value
	Suffix    string
	OnChange  func(value []float64)
}
