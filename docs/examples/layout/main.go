// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	a := app.New()
	window := a.NewWindowWith("Layout", [2]int{480, 250}, app.Opts{
		Padding: new(16),
		Spacing: new(10),
	},
		panel.New("Settings", panel.Opt{}, form),
	)
	// #endregion layout
	example.Run(window)
}
