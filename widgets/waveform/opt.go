// SPDX-License-Identifier: GPL-3.0-or-later

package waveform

import "github.com/emad-elsaid/rasm"

// Opt configures the envelope tint and normalized seek callback.
type Opt struct {
	rasm.Opt
	Color  [4]uint8
	OnSeek func(fraction float64)
}
