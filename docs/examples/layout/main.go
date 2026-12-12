// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region layout
	form := ui.Column(ui.Row(ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
		ui.TextField("", "Cube", ui.TextOpts{}),
	),
		ui.Row(ui.Button("OK", ui.ButtonOpts{OnClick: func() {}}),
			ui.Button("Cancel", ui.ButtonOpts{OnClick: func() {}}),
		),
	)
	app := ui.NewWith("Layout", [2]int{480, 250}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	},
		ui.Panel("Settings", form),
	)
	// #endregion layout
	example.Run(app)
}
