// SPDX-License-Identifier: GPL-3.0-or-later

package curvemapping

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures the graph height, channel names and edit callback.
type Opt struct {
	kit.StackOpt
	Channels []string // nil selects a single channel named "C"
	Height   *float64 // widget units; nil uses 8
	OnChange func(channel string, points []CurvePoint)
}
