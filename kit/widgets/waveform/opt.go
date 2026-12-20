// SPDX-License-Identifier: GPL-3.0-or-later

package waveform

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the envelope tint and normalized seek callback.
type Opt struct {
	kit.Opt
	Color  [4]uint8
	OnSeek func(fraction float64)
}
