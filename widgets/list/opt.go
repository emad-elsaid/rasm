// SPDX-License-Identifier: GPL-3.0-or-later

package list

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Opt configures a list widget.
type Opt struct {
	rasm.Opt
	Tooltip  string
	Rows     int          // visible rows; 0 uses 5
	Icons    []icons.Icon // parallel to the items
	OnChange func(index int)
	OnRename func(index int, name string)
}
