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
				rasm.Init(&text.Text{Text: "Scrollable list", Bold: true}),
				rasm.Init(&text.Text{Text: "Item 1"}),
				rasm.Init(&text.Text{Text: "Item 2"}),
				rasm.Init(&text.Text{Text: "Item 3"}),
				rasm.Init(&text.Text{Text: "Item 4"}),
				rasm.Init(&text.Text{Text: "Item 5"}),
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
				rasm.Init(&text.Text{Text: "Scrollable list", Bold: true}),
				rasm.Init(&text.Text{Text: "Item 1"}),
				rasm.Init(&text.Text{Text: "Item 2"}),
				rasm.Init(&text.Text{Text: "Item 3"}),
				rasm.Init(&text.Text{Text: "Item 4"}),
				rasm.Init(&text.Text{Text: "Item 5"}),
				rasm.Init(&text.Text{Text: "Item 6"}),
				rasm.Init(&text.Text{Text: "Item 7"}),
			},
		}),
		HeightUnits: 3.0,
	})
	// #endregion scroll-view-alternate
	example.Show("scroll-view", 360, 220, root)
}
