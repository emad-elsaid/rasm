// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region layout-align
	column := ui.ColumnWith(ui.StackOpts{Align: true},
		ui.Button("One", ui.ButtonOpts{OnClick: func() {}}),
		ui.Button("Two", ui.ButtonOpts{OnClick: func() {}}),
	)
	box := ui.Box(column)
	// #endregion layout-align
	example.Show("layout-align", 320, 180, box)
}
