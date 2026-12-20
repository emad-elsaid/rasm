// SPDX-License-Identifier: GPL-3.0-or-later

package waveformmonitor

import "github.com/emad-elsaid/bui-go/kit"

// Opt selects full-range luma or side-by-side RGB traces.
type Opt struct {
	kit.Opt
	Parade bool
}
