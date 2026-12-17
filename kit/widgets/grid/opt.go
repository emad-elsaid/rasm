// SPDX-License-Identifier: GPL-3.0-or-later

package grid

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the grid layout.
type Opt struct {
	kit.StackOpt
	Columns *int // nil keeps the kit's two columns
}
