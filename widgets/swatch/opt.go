// SPDX-License-Identifier: GPL-3.0-or-later

package swatch

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the color well and its picker.
type Opt struct {
	rasm.Opt
	Tooltip  rasm.Widget
	Picker   string // "circle" (default) or "square"
	NoAlpha  bool
	OnChange func(value rasm.Color)
}
