// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region labels
	column := ui.Column(ui.StackOpts{},
		ui.Label("Default label", ui.LabelOpts{}),
		ui.Label("Bold label", ui.LabelOpts{Bold: true}),
		ui.Label("Colored label", ui.LabelOpts{Color: &ui.Color{1, 0.45, 0.2, 1}}),
		ui.Label("Icon label", ui.LabelOpts{Icon: "CHECKMARK"}),
		ui.Label("Right aligned", ui.LabelOpts{
			Opts:  ui.Opts{Fill: true},
			Align: ui.AlignRight,
		}),
	)
	// #endregion labels
	example.Show("labels", 360, 250, column)
}
