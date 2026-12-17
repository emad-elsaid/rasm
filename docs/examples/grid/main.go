// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid arranges numbered labels in rows and columns.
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
	// #region grid
	root := ui.Grid(
		uiwidgets.Label("One", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Two", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Three", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Four", uiwidgets.LabelOpts{}),
	)
	// #endregion grid
	example.Show("grid", 420, 180, root)
}

func alternate() {
	// #region grid-alternate
	root := ui.GridWith(
		ui.GridOpts{
			Columns: new(3),
			Spacing: new(12), Padding: 8,
		},
		uiwidgets.Label("One", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Two", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Three", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Four", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Five", uiwidgets.LabelOpts{}),
		uiwidgets.Label("Six", uiwidgets.LabelOpts{}),
	)
	// #endregion grid-alternate
	example.Show("grid", 420, 180, root)
}
