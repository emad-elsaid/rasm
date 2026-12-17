// SPDX-License-Identifier: GPL-3.0-or-later

// Command sidebar groups transform and display panels in a sidebar.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region sidebar
	root := screen.NewSidebarWith([]kit.Widget{
		panel.NewPanelWith("Transform", panel.PanelOpts{Category: "Item"},
			kit.NewLabel("Location: 0, 0, 0",
				kit.LabelOpts{})),
		panel.NewPanelWith("Display", panel.PanelOpts{Category: "View"},
			kit.NewLabel("Show overlays",
				kit.LabelOpts{})),
	})
	// #endregion sidebar
	example.Show("sidebar", 400, 240, root)
}

func alternate() {
	// #region sidebar-alternate
	root := screen.NewSidebarWith([]kit.Widget{
		panel.NewPanelWith("Transform", panel.PanelOpts{Category: "Item"},
			kit.NewLabel("Location: 0, 0, 0",
				kit.LabelOpts{})),
		panel.NewPanelWith("Display", panel.PanelOpts{Category: "View"},
			kit.NewLabel("Show overlays",
				kit.LabelOpts{})),
	}, screen.SidebarOpts{Current: 1})
	// #endregion sidebar-alternate
	example.Show("sidebar", 400, 240, root)
}
