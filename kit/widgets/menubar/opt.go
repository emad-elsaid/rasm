// SPDX-License-Identifier: GPL-3.0-or-later

package menubar

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the Menubar.
type Opt struct {
	kit.Opt
	Right []kit.Widget // components at the right edge
}
