// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region feedback
	column := ui.Column(uiwidgets.Progress(0.6, uiwidgets.ProgressOpts{Text: "60%"}),
		uiwidgets.Meter(0.7, uiwidgets.MeterOpts{
			Low: new(0.2), High: new(0.8), Optimum: new(1.0),
		}),
		uiwidgets.Scrollbar(uiwidgets.ScrollbarOpts{First: 0.25, Last: 0.5}),
		uiwidgets.Separator(uiwidgets.SeparatorOpts{Line: true}),
	)
	// #endregion feedback
	example.Show("feedback", 420, 280, column)
}
