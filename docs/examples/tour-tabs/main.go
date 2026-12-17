// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-tabs separates object settings from a preview.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-tabs
	form := kit.NewColumn(kit.NewRow(kit.NewLabel("Name", kit.LabelOpts{Fixed: true}),
		text.NewTextField("", "Cube", text.TextOpts{}),
	),
		kit.NewRow(controls.NewButton("Apply", controls.ButtonOpts{OnClick: func() {}})),
	)
	preview := kit.NewColumn(kit.NewLabel("Preview", kit.LabelOpts{Bold: true}),
		meter.NewProgress(0.65, meter.ProgressOpts{Text: "65%"}),
	)
	tabs := panel.NewTabsWith([]panel.Tab{
		{Title: "Object", Page: form},
		{Title: "Preview", Page: preview},
	})
	// #endregion tour-tabs
	example.Show("tour-tabs", 540, 300, tabs)
}
