// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region sidetabs
	tabs := ui.SideTabs([]ui.SideTab{
		{Icon: "OBJECT_DATAMODE", Title: "Object", Page: ui.Column(ui.StackOpts{},
			ui.Label("Object page", ui.LabelOpts{}),
		)},
		{Icon: "MODIFIER", Title: "Modifiers", Page: ui.Column(ui.StackOpts{},
			ui.Label("Modifiers page", ui.LabelOpts{}),
		)},
		{Icon: "MATERIAL", Title: "Material", Group: true, Page: ui.Column(ui.StackOpts{},
			ui.Label("Material page", ui.LabelOpts{}),
		)},
	}, ui.TabsOpts{})

	sidebar := ui.Sidebar([]*kit.Node{
		ui.Panel("Object", ui.PanelOpts{Category: "Object"},
			ui.Label("Name: Cube", ui.LabelOpts{}),
		),
		ui.Panel("Modifiers", ui.PanelOpts{Category: "Modifiers"},
			ui.Label("No modifiers", ui.LabelOpts{}),
		),
	}, ui.SidebarOpts{})
	row := ui.Row(ui.StackOpts{}, tabs, sidebar)
	// #endregion sidetabs
	example.Show("sidetabs", 760, 380, row)
}
