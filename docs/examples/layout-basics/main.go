// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region layout-basics
	row := ui.Row(uiwidgets.Label("Left", uiwidgets.LabelOpts{Opts: ui.Opts{Fixed: true}}),
		uiwidgets.Label("Right", uiwidgets.LabelOpts{}),
	)
	grid := ui.GridWith(ui.GridOpts{Columns: new(3)},
		uiwidgets.Label("a", uiwidgets.LabelOpts{}),
		uiwidgets.Label("b", uiwidgets.LabelOpts{}),
		uiwidgets.Label("c", uiwidgets.LabelOpts{}),
		uiwidgets.Label("d", uiwidgets.LabelOpts{}),
		uiwidgets.Label("e", uiwidgets.LabelOpts{}),
		uiwidgets.Label("f", uiwidgets.LabelOpts{}),
	)
	column := ui.Column(row, grid)
	// #endregion layout-basics
	example.Show("layout-basics", 480, 300, column)
}
