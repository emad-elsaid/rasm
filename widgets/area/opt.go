// SPDX-License-Identifier: GPL-3.0-or-later

package area

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the optional header and common widget properties.
type Opt struct {
	rasm.Opt
	Tooltip string
	Header  []rasm.Widget // nil: no header region
}
