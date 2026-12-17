// SPDX-License-Identifier: GPL-3.0-or-later

package gridview

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures a gridview widget.
type Opt struct {
	kit.Opt
	Tile       float64 // widget units per tile; 0 keeps upstream's 4
	Rows       float64 // tile rows of height; 0 keeps upstream's 2
	OnChange   func(index int)
	OnActivate func(index int)
}
