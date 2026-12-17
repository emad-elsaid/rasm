// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region layout
	form := kit.NewColumn(kit.NewRow(kit.NewLabel("Name", kit.LabelOpts{Fixed: true}),
		text.NewTextField("", "Cube", text.TextOpts{}),
	),
		kit.NewRow(controls.NewButton("OK", controls.ButtonOpts{OnClick: func() {}}),
			controls.NewButton("Cancel", controls.ButtonOpts{OnClick: func() {}}),
		),
	)
	app := app.NewAppWith("Layout", [2]int{480, 250}, app.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	},
		panel.NewPanel("Settings", form),
	)
	// #endregion layout
	example.Run(app)
}
