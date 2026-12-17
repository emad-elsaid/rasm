// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-panel wraps an object form in a panel.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-panel
	form := ui.Column(ui.Row(uiwidgets.Label("Name", uiwidgets.LabelOpts{Fixed: true}),
		uiwidgets.TextField("", "Cube", uiwidgets.TextOpts{}),
	),
		ui.Row(uiwidgets.Button("OK", uiwidgets.ButtonOpts{OnClick: func() {}}),
			uiwidgets.Button("Cancel", uiwidgets.ButtonOpts{OnClick: func() {}}),
		),
	)
	panel := ui.Panel("Object", form,
		uiwidgets.Progress(0.6, uiwidgets.ProgressOpts{Text: "60%"}),
	)
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, panel)
}
