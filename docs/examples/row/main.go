// SPDX-License-Identifier: GPL-3.0-or-later

// Command row shares horizontal space between a name and a value.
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
	// #region row
	root := ui.Row(
		uiwidgets.Label("Name", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Value", uiwidgets.LabelOpts{}),
	)
	// #endregion row
	example.Show("row", 420, 120, root)
}

func alternate() {
	// #region row-alternate
	root := ui.RowWith(
		ui.StackOpts{Spacing: new(16), Padding: 8},
		uiwidgets.Label(
			"Name",
			uiwidgets.LabelOpts{Fixed: true},
		),
		uiwidgets.Label("Value fills the remaining width",
			uiwidgets.LabelOpts{}),
	)
	// #endregion row-alternate
	example.Show("row", 420, 120, root)
}
