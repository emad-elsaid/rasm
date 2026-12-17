// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-tabs separates object settings from a preview.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-tabs
	form := ui.Column(ui.Row(uiwidgets.Label("Name", uiwidgets.LabelOpts{Fixed: true}),
		uiwidgets.TextField("", "Cube", uiwidgets.TextOpts{}),
	),
		ui.Row(uiwidgets.Button("Apply", uiwidgets.ButtonOpts{OnClick: func() {}})),
	)
	preview := ui.Column(uiwidgets.Label("Preview", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Progress(0.65, uiwidgets.ProgressOpts{Text: "65%"}),
	)
	tabs := ui.Tabs([]ui.Tab{
		{Title: "Object", Page: form},
		{Title: "Preview", Page: preview},
	})
	// #endregion tour-tabs
	example.Show("tour-tabs", 540, 300, tabs)
}
