// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region layout
	form := ui.Column(ui.Row(uiwidgets.Label("Name", uiwidgets.LabelOpts{Fixed: true}),
		uiwidgets.TextField("", "Cube", uiwidgets.TextOpts{}),
	),
		ui.Row(uiwidgets.Button("OK", uiwidgets.ButtonOpts{OnClick: func() {}}),
			uiwidgets.Button("Cancel", uiwidgets.ButtonOpts{OnClick: func() {}}),
		),
	)
	app := ui.NewAppWith("Layout", [2]int{480, 250}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	},
		ui.Panel("Settings", form),
	)
	// #endregion layout
	example.Run(app)
}
