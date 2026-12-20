// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Opt configures the Enum.
type Opt struct {
	menu.ChoiceOpts
	Vertical bool
	IconOnly bool
}
