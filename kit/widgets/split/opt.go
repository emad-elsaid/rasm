// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the split ratio and layout.
type Opt struct {
	kit.StackOpt
	Factor *float64 // nil uses 0.4, as Blender's layout.split
}
