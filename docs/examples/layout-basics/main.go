// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region layout-basics
	row := ui.Row(ui.StackOpts{},
		ui.Label("Left", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
		ui.Label("Right", ui.LabelOpts{}),
	)
	grid := ui.Grid(ui.GridOpts{Columns: ui.Ptr(3)},
		ui.Label("a", ui.LabelOpts{}),
		ui.Label("b", ui.LabelOpts{}),
		ui.Label("c", ui.LabelOpts{}),
		ui.Label("d", ui.LabelOpts{}),
		ui.Label("e", ui.LabelOpts{}),
		ui.Label("f", ui.LabelOpts{}),
	)
	column := ui.Column(ui.StackOpts{}, row, grid)
	// #endregion layout-basics
	example.Show("layout-basics", 480, 300, column)
}
