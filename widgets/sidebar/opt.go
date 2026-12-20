// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures category selection and change notifications.
type Opt struct {
	rasm.Opt
	Current  int // active category index
	OnChange func(index int)
}
