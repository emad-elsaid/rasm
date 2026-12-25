// SPDX-License-Identifier: GPL-3.0-or-later

package menubutton

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures the Menubutton.
type Opt struct {
	rasm.Opt
	Tooltip rasm.Widget
	Icon    icons.Icon
}
