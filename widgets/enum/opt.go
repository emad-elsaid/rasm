// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures the Enum.
type Opt struct {
	rasm.Opt
	Tooltip  rasm.Widget
	Icons    []icons.Icon // parallel to the items; zero leaves an item iconless
	OnChange func(value string)
	Vertical bool
	IconOnly bool
}
