// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the visible tracks, time ruler and user gestures.
type Opt struct {
	kit.Opt
	Rows     int     // Visible tracks, default 1.
	Step     float64 // Positive values snap scrubbing to multiples of Step.
	Format   func(float64) string
	OnSelect func(int)
	OnSeek   func(float64)
}
