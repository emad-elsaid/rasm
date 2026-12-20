// SPDX-License-Identifier: GPL-3.0-or-later

package dropdown

import (
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Opt configures the Dropdown.
type Opt struct {
	menu.ChoiceOpts
	IconOnly bool
}
