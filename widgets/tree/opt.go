// SPDX-License-Identifier: GPL-3.0-or-later

package tree

import (
	"github.com/emad-elsaid/rasm"
)

// Opt configures a tree widget.
type Opt struct {
	rasm.Opt
	Tooltip  string
	Rows     int      // visible rows; 0 uses 8
	Columns  []string // outliner toggle columns: hide, select, render, lock
	OnChange func(item *Node)
	OnToggle func(item *Node, column string, value bool)
	OnRename func(item *Node, name string)
}
