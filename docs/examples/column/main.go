// SPDX-License-Identifier: GPL-3.0-or-later

// Command column stacks controls vertically with configurable spacing.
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
	// #region column
	root := ui.Column(
		uiwidgets.Label("First", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Second", uiwidgets.LabelOpts{}),
	)
	// #endregion column
	example.Show("column", 360, 160, root)
}

func alternate() {
	// #region column-alternate
	root := ui.ColumnWith(
		ui.StackOpts{Spacing: new(16), Padding: 12},
		uiwidgets.Label("First", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Second", uiwidgets.LabelOpts{}),
	)
	// #endregion column-alternate
	example.Show("column", 360, 160, root)
}
