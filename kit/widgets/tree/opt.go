// SPDX-License-Identifier: GPL-3.0-or-later

package tree

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Opt configures a tree widget.
type Opt struct {
	kit.Opt
	Rows     int      // visible rows; 0 keeps upstream's 8
	Columns  []string // outliner toggle columns: hide, select, render, lock
	OnChange func(item *TreeItem)
	OnToggle func(item *TreeItem, column string, value bool)
	OnRename func(item *TreeItem, name string)
}
