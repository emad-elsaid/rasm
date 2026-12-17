// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel groups appearance settings under a panel header.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region panel
	root := panel.NewPanel(
		"Appearance",
		kit.NewLabel("Theme: Dark", kit.LabelOpts{}),
		kit.NewLabel("Scale: 1.0", kit.LabelOpts{}),
	)
	// #endregion panel
	example.Show("panel", 380, 200, root)
}

func alternate() {
	// #region panel-alternate
	root := panel.NewPanelWith(
		"Appearance",
		panel.PanelOpts{Icon: "PREFERENCES", Collapsed: true},
		kit.NewLabel("Theme: Dark", kit.LabelOpts{}),
		kit.NewLabel("Scale: 1.0", kit.LabelOpts{}),
	)
	// #endregion panel-alternate
	example.Show("panel", 380, 200, root)
}
