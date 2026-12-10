// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-panel
	form := ui.Column(ui.StackOpts{},
		ui.Row(ui.StackOpts{},
			ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			ui.TextField("", "Cube", ui.TextOpts{}),
		),
		ui.Row(ui.StackOpts{},
			ui.Button("OK", ui.ButtonOpts{OnClick: func() {}}),
			ui.Button("Cancel", ui.ButtonOpts{OnClick: func() {}}),
		),
	)
	panel := ui.Panel("Object", ui.PanelOpts{},
		form,
		ui.Progress(0.6, ui.ProgressOpts{Text: "60%"}),
	)
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, panel)
}
