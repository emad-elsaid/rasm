// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures the viewport height.
type Opt struct {
	rasm.Opt
	Height int      // viewport height in px; 0 uses Rows
	Rows   *float64 // natural height in units; nil uses 8
}
