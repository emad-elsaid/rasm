// SPDX-License-Identifier: GPL-3.0-or-later

// Command scroll-view fits a column of items into a scrolling viewport.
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
	// #region scroll-view
	root := ui.ScrollView(
		ui.Column(
			uiwidgets.Label("Scrollable list",
				uiwidgets.LabelOpts{Bold: true}),
			uiwidgets.Label("Item 1", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 2", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 3", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 4", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 5", uiwidgets.LabelOpts{}),
		),
	)
	// #endregion scroll-view
	example.Show("scroll-view", 360, 220, root)
}

func alternate() {
	// #region scroll-view-alternate
	root := ui.ScrollView(
		ui.Column(
			uiwidgets.Label("Scrollable list",
				uiwidgets.LabelOpts{Bold: true}),
			uiwidgets.Label("Item 1", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 2", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 3", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 4", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 5", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 6", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Item 7", uiwidgets.LabelOpts{}),
		),
		ui.ScrollOpts{Rows: new(3.0)},
	)
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
