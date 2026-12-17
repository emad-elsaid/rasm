// SPDX-License-Identifier: GPL-3.0-or-later

package normal

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt sets the sphere size and direction change callback.
type Opt struct {
	kit.Opt
	Size     *float64 // widget units; nil keeps upstream's 4
	OnChange func(value [3]float64)
}
