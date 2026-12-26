// SPDX-License-Identifier: GPL-3.0-or-later

// Command scroll-view fits a column of items into a scrolling viewport.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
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
			text.New("Scrollable list",
				text.Opt{Bold: true}),
			text.New("Item 1", text.Opt{}),
			text.New("Item 2", text.Opt{}),
			text.New("Item 3", text.Opt{}),
			text.New("Item 4", text.Opt{}),
			text.New("Item 5", text.Opt{}),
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
			text.New("Scrollable list",
				text.Opt{Bold: true}),
			text.New("Item 1", text.Opt{}),
			text.New("Item 2", text.Opt{}),
			text.New("Item 3", text.Opt{}),
			text.New("Item 4", text.Opt{}),
			text.New("Item 5", text.Opt{}),
			text.New("Item 6", text.Opt{}),
			text.New("Item 7", text.Opt{}),
		),
		scroll.Opt{Rows: new(3.0)},
	)
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
