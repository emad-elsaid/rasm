// SPDX-License-Identifier: GPL-3.0-or-later

package dropdown

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

// Opt configures the Dropdown.
type Opt struct {
	menu.ChoiceOpts
	IconOnly bool
}
