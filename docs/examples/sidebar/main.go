// SPDX-License-Identifier: GPL-3.0-or-later

// Command sidebar groups transform and display panels in a sidebar.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region sidebar
	root := ui.Sidebar([]*kit.Node{
		ui.PanelWith("Transform", ui.PanelOpts{Category: "Item"},
			uiwidgets.Label("Location: 0, 0, 0",
				uiwidgets.LabelOpts{})),
		ui.PanelWith("Display", ui.PanelOpts{Category: "View"},
			uiwidgets.Label("Show overlays",
				uiwidgets.LabelOpts{})),
	})
	// #endregion sidebar
	example.Show("sidebar", 400, 240, root)
}

func alternate() {
	// #region sidebar-alternate
	root := ui.Sidebar([]*kit.Node{
		ui.PanelWith("Transform", ui.PanelOpts{Category: "Item"},
			uiwidgets.Label("Location: 0, 0, 0",
				uiwidgets.LabelOpts{})),
		ui.PanelWith("Display", ui.PanelOpts{Category: "View"},
			uiwidgets.Label("Show overlays",
				uiwidgets.LabelOpts{})),
	}, ui.SidebarOpts{Current: 1})
	// #endregion sidebar-alternate
	example.Show("sidebar", 400, 240, root)
}
