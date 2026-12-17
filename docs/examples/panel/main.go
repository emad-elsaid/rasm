// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel groups appearance settings under a panel header.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region panel
	root := ui.Panel(
		"Appearance",
		uiwidgets.Label("Theme: Dark", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Scale: 1.0", uiwidgets.LabelOpts{}),
	)
	// #endregion panel
	example.Show("panel", 380, 200, root)
}

func alternate() {
	// #region panel-alternate
	root := ui.PanelWith(
		"Appearance",
		ui.PanelOpts{Icon: "PREFERENCES", Collapsed: true},
		uiwidgets.Label("Theme: Dark", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Scale: 1.0", uiwidgets.LabelOpts{}),
	)
	// #endregion panel-alternate
	example.Show("panel", 380, 200, root)
}
