// SPDX-License-Identifier: GPL-3.0-or-later

package textfield

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt holds single-line input settings.
type Opt struct {
	rasm.Opt
	Tooltip     rasm.Widget
	Placeholder string
	Icon        icons.Icon
	Live        bool
	OnChange    func(value string)
}
