// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures the Popover.
type Opt struct {
	rasm.Opt
	Icon *icons.Icon
}
