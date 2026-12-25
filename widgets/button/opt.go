// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures Button.
type Opt struct {
	rasm.Opt
	Tooltip   rasm.Widget
	Icon      icons.Icon
	Flat      bool // no emboss
	PassEnter bool // leave Return and keypad Enter to the parent
	OnClick   func()
}
