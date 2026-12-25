// SPDX-License-Identifier: GPL-3.0-or-later

package checkbox

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures Checkbox, Toggle and Decorator.
type Opt struct {
	rasm.Opt
	Tooltip  rasm.Widget
	Icon     icons.Icon // Toggle
	IconOn   icons.Icon // Toggle's icon while on
	Flat     bool       // Toggle without emboss
	Switch   bool       // Toggle with a sliding thumb
	Default  *bool      // reset value; nil uses value
	OnChange func(value bool)
}
