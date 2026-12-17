// SPDX-License-Identifier: GPL-3.0-or-later

package separator

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures Separator.
type Opt struct {
	kit.Opt
	Factor *float64 // widget units; nil keeps 0.5
	Line   bool
}
