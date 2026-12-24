// SPDX-License-Identifier: GPL-3.0-or-later

package curvemapping

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the graph height, channel names and edit callback.
type Opt struct {
	rasm.Opt
	Align    bool
	Spacing  *int
	Padding  int
	Channels []string // nil selects a single channel named "C"
	Height   *float64 // widget units; nil uses 8
	OnChange func(channel string, points []CurvePoint)
}
