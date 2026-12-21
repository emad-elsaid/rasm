// SPDX-License-Identifier: GPL-3.0-or-later

// Command sidebar groups transform and display panels in a sidebar.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region sidebar
	root := sidebar.New(sidebar.Opt{}, []rasm.Widget{
		panel.New("Transform", panel.Opt{Category: "Item"},
			label.New("Location: 0, 0, 0",
				label.Opt{})),
		panel.New("Display", panel.Opt{Category: "View"},
			label.New("Show overlays", label.Opt{})),
	}...)
	// #endregion sidebar
	example.Show("sidebar", 400, 240, root)
}

func alternate() {
	// #region sidebar-alternate
	root := sidebar.New(sidebar.Opt{Current: 1}, []rasm.Widget{
		panel.New("Transform", panel.Opt{Category: "Item"},
			label.New("Location: 0, 0, 0",
				label.Opt{})),
		panel.New("Display", panel.Opt{Category: "View"},
			label.New("Show overlays", label.Opt{})),
	}...)
	// #endregion sidebar-alternate
	example.Show("sidebar", 400, 240, root)
}
