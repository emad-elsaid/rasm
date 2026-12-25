// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the split ratio and layout.
type Opt struct {
	rasm.Opt
	Tooltip   string
	Align     bool
	Spacing   *int
	Padding   int
	Factor    *float64 // nil uses 0.4
	Resizable bool     // Drag the gap or double-click it to restore Factor.
}
