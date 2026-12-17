// SPDX-License-Identifier: GPL-3.0-or-later

// Command scroll-view fits a column of items into a scrolling viewport.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region scroll-view
	root := kit.NewScrollView(
		kit.NewColumn(
			kit.NewLabel("Scrollable list",
				kit.LabelOpts{Bold: true}),
			kit.NewLabel("Item 1", kit.LabelOpts{}),
			kit.NewLabel("Item 2", kit.LabelOpts{}),
			kit.NewLabel("Item 3", kit.LabelOpts{}),
			kit.NewLabel("Item 4", kit.LabelOpts{}),
			kit.NewLabel("Item 5", kit.LabelOpts{}),
		),
	)
	// #endregion scroll-view
	example.Show("scroll-view", 360, 220, root)
}

func alternate() {
	// #region scroll-view-alternate
	root := kit.NewScrollView(
		kit.NewColumn(
			kit.NewLabel("Scrollable list",
				kit.LabelOpts{Bold: true}),
			kit.NewLabel("Item 1", kit.LabelOpts{}),
			kit.NewLabel("Item 2", kit.LabelOpts{}),
			kit.NewLabel("Item 3", kit.LabelOpts{}),
			kit.NewLabel("Item 4", kit.LabelOpts{}),
			kit.NewLabel("Item 5", kit.LabelOpts{}),
			kit.NewLabel("Item 6", kit.LabelOpts{}),
			kit.NewLabel("Item 7", kit.LabelOpts{}),
		),
		kit.ScrollOpts{Rows: new(3.0)},
	)
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
