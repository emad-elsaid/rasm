// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region labels
	column := ui.Column(uiwidgets.Label("Default label", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Bold label", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("Colored label", uiwidgets.LabelOpts{Color: &ui.Color{1, 0.45, 0.2, 1}}),
		uiwidgets.Label("Icon label", uiwidgets.LabelOpts{Icon: "CHECKMARK"}),
		uiwidgets.Label("Right aligned", uiwidgets.LabelOpts{
			Opts:  ui.Opts{Fill: true},
			Align: ui.AlignRight,
		}),
	)
	// #endregion labels
	example.Show("labels", 360, 250, column)
}
