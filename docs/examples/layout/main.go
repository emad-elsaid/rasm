// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region layout
	name := textfield.New("", "Cube", textfield.Opt{})
	fields := flex.New(flex.Opt{AlignItems: flex.Center}, text.New("Name", text.Opt{}), name)
	fields.SetItem(name, flex.Item{Grow: 1, Shrink: 1, MinWidth: 80})

	form := column.New(column.Opt{}, fields,
		row.New(row.Opt{}, button.New("OK", button.Opt{OnClick: func() {}}),
			button.New("Cancel", button.Opt{OnClick: func() {}}),
		),
	)
	a := app.New()
	root := column.New(column.Opt{Padding: 16},
		panel.New("Settings", panel.Opt{}, form),
	)
	window := a.NewWindowWith("Layout", [2]int{480, 250}, app.Opts{}, root)
	// #endregion layout
	example.Run(window)
}
