// SPDX-License-Identifier: GPL-3.0-or-later

// Command scroll-view fits a column of items into a scrolling viewport.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	root := rasm.Init(&scroll.Scroll{
		Content: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				text.New("Scrollable list",
					text.Opt{Bold: true}),
				text.New("Item 1", text.Opt{}),
				text.New("Item 2", text.Opt{}),
				text.New("Item 3", text.Opt{}),
				text.New("Item 4", text.Opt{}),
				text.New("Item 5", text.Opt{}),
			},
		}),
	})
	// #endregion scroll-view
	example.Show("scroll-view", 360, 220, root)
}

func alternate() {
	// #region scroll-view-alternate
	root := rasm.Init(&scroll.Scroll{
		Content: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				text.New("Scrollable list",
					text.Opt{Bold: true}),
				text.New("Item 1", text.Opt{}),
				text.New("Item 2", text.Opt{}),
				text.New("Item 3", text.Opt{}),
				text.New("Item 4", text.Opt{}),
				text.New("Item 5", text.Opt{}),
				text.New("Item 6", text.Opt{}),
				text.New("Item 7", text.Opt{}),
			},
		}),
		HeightUnits: 3.0,
	})
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
