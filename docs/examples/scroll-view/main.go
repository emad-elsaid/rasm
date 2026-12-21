// SPDX-License-Identifier: GPL-3.0-or-later

// Command scroll-view fits a column of items into a scrolling viewport.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/scroll"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region scroll-view
	root := scroll.New(
		column.New(
			column.Opt{},
			label.New("Scrollable list",
				label.Opt{Bold: true}),
			label.New("Item 1", label.Opt{}),
			label.New("Item 2", label.Opt{}),
			label.New("Item 3", label.Opt{}),
			label.New("Item 4", label.Opt{}),
			label.New("Item 5", label.Opt{}),
		), scroll.Opt{},
	)
	// #endregion scroll-view
	example.Show("scroll-view", 360, 220, root)
}

func alternate() {
	// #region scroll-view-alternate
	root := scroll.New(
		column.New(
			column.Opt{},
			label.New("Scrollable list",
				label.Opt{Bold: true}),
			label.New("Item 1", label.Opt{}),
			label.New("Item 2", label.Opt{}),
			label.New("Item 3", label.Opt{}),
			label.New("Item 4", label.Opt{}),
			label.New("Item 5", label.Opt{}),
			label.New("Item 6", label.Opt{}),
			label.New("Item 7", label.Opt{}),
		),
		scroll.Opt{Rows: new(3.0)},
	)
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
