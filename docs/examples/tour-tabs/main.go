// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-tabs
	form := ui.Column(ui.StackOpts{},
		ui.Row(ui.StackOpts{},
			ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			ui.TextField("", "Cube", ui.TextOpts{}),
		),
		ui.Row(ui.StackOpts{},
			ui.Button("Apply", ui.ButtonOpts{OnClick: func() {}}),
		),
	)
	preview := ui.Column(ui.StackOpts{},
		ui.Label("Preview", ui.LabelOpts{Bold: true}),
		ui.Progress(0.65, ui.ProgressOpts{Text: "65%"}),
	)
	tabs := ui.Tabs([]ui.Tab{
		{Title: "Object", Page: form},
		{Title: "Preview", Page: preview},
	}, ui.TabsOpts{})
	// #endregion tour-tabs
	example.Show("tour-tabs", 540, 300, tabs)
}
