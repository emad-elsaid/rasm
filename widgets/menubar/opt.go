// SPDX-License-Identifier: GPL-3.0-or-later

package menubar

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the Menubar.
type Opt struct {
	rasm.Opt
	Right []rasm.Widget // components at the right edge
}
