// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures a tabs widget.
type Opt struct {
	rasm.Opt
	Current  int
	OnChange func(index int)
}
