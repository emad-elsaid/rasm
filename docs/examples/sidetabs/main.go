// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region sidetabs
	tabs := ui.SideTabs([]ui.SideTab{
		{Icon: "OBJECT_DATAMODE", Title: "Object", Page: ui.Column(uiwidgets.Label("Object page", uiwidgets.LabelOpts{}))},
		{Icon: "MODIFIER", Title: "Modifiers", Page: ui.Column(uiwidgets.Label("Modifiers page", uiwidgets.LabelOpts{}))},
		{Icon: "MATERIAL", Title: "Material", Group: true, Page: ui.Column(uiwidgets.Label("Material page", uiwidgets.LabelOpts{}))},
	})

	sidebar := ui.Sidebar([]*kit.Node{
		ui.PanelWith("Object", ui.PanelOpts{Category: "Object"},
			uiwidgets.Label("Name: Cube", uiwidgets.LabelOpts{}),
		),
		ui.PanelWith("Modifiers", ui.PanelOpts{Category: "Modifiers"},
			uiwidgets.Label("No modifiers", uiwidgets.LabelOpts{}),
		),
	})
	row := ui.Row(tabs, sidebar)
	// #endregion sidetabs
	example.Show("sidetabs", 760, 380, row)
}
