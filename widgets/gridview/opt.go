// SPDX-License-Identifier: GPL-3.0-or-later

package gridview

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures a gridview widget.
type Opt struct {
	rasm.Opt
	Tooltip    string
	Tile       float64 // widget units per tile; 0 uses 4
	Rows       float64 // height in tile rows; 0 uses 2
	OnChange   func(index int)
	OnActivate func(index int)
}
