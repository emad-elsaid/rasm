// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region layout
	form := column.New(column.Opt{}, row.New(row.Opt{}, label.New("Name", label.Opt{Fixed: true}),
		text.New("", "Cube", text.Opt{}),
	),
		row.New(row.Opt{}, button.New("OK", button.Opt{OnClick: func() {}}),
			button.New("Cancel", button.Opt{OnClick: func() {}}),
		),
	)
	app := app.NewAppWith("Layout", [2]int{480, 250}, app.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	},
		panel.New("Settings", panel.Opt{}, form),
	)
	// #endregion layout
	example.Run(app)
}
