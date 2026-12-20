// SPDX-License-Identifier: GPL-3.0-or-later

package dial

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures a continuous zero-to-one dial or a stepped custom range.
type Opt struct {
	kit.Opt
	Min, Max float64
	Step     float64
	Suffix   string
	OnChange func(value float64)
}
