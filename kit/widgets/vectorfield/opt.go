// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures linked number fields.
type Opt struct {
	kit.Opt
	Axes      string // per-field labels; "" uses upstream's "XYZW"
	Min, Max  *float64
	Step      *float64
	Precision *int
	Integer   bool
	Default   *float64 // each field's reset value
	Suffix    string
	OnChange  func(value []float64)
}
