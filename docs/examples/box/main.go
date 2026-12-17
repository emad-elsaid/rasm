// SPDX-License-Identifier: GPL-3.0-or-later

// Command box groups labels in a themed box with adjustable insets.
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
	// #region box
	root := ui.Box(
		uiwidgets.Label("Grouped content",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("Box uses the theme background.",
			uiwidgets.LabelOpts{}),
	)
	// #endregion box
	example.Show("box", 360, 150, root)
}

func alternate() {
	// #region box-alternate
	root := ui.BoxWith(
		ui.StackOpts{Padding: 20, Spacing: new(12)},
		uiwidgets.Label("Grouped content",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("More inset and space.",
			uiwidgets.LabelOpts{}),
	)
	// #endregion box-alternate
	example.Show("box", 360, 150, root)
}
