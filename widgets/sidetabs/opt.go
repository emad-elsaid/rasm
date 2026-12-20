// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures a sidetabs widget.
type Opt struct {
	rasm.Opt
	Current  int
	OnChange func(index int)
}
