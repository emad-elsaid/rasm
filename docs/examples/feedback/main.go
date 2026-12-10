// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region feedback
	column := ui.Column(ui.StackOpts{},
		ui.Progress(0.6, ui.ProgressOpts{Text: "60%"}),
		ui.Meter(0.7, ui.MeterOpts{
			Low: ui.Ptr(0.2), High: ui.Ptr(0.8), Optimum: ui.Ptr(1.0),
		}),
		ui.Scrollbar(ui.ScrollbarOpts{First: 0.25, Last: 0.5}),
		ui.Separator(ui.SeparatorOpts{Line: true}),
	)
	// #endregion feedback
	example.Show("feedback", 420, 280, column)
}
