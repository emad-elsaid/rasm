// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the grid layout.
type Opt struct {
	rasm.StackOpt
	Columns *int // nil keeps Rasm's two columns
}
