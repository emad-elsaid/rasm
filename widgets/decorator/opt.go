// SPDX-License-Identifier: GPL-3.0-or-later

package decorator

import "github.com/emad-elsaid/rasm"

// Opt configures a decorator.
type Opt struct {
	rasm.Opt
	Tooltip  rasm.Widget
	Default  *bool // reset value; nil uses value
	OnChange func(value bool)
}
