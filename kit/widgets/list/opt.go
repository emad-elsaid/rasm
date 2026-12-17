// SPDX-License-Identifier: GPL-3.0-or-later

package list

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures a list widget.
type Opt struct {
	kit.Opt
	Rows     int      // visible rows; 0 keeps upstream's 5
	Icons    []string // parallel to the items
	OnChange func(index int)
	OnRename func(index int, name string)
}
