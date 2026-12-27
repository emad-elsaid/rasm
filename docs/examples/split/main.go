// SPDX-License-Identifier: GPL-3.0-or-later

// Command split divides available width between two panes by ratio.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region split
	left := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Left pane", Bold: true}),
			rasm.Init(&text.Text{Text: "40% of available width"}),
		},
	})
	right := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Right pane", Bold: true}),
			rasm.Init(&text.Text{Text: "60% of available width"}),
		},
	})
	root := rasm.Init(&split.Split{Left: left, Right: right})
	// #endregion split
	example.Show("split", 560, 240, root)
}

func alternate() {
	// #region split-alternate
	left := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Wide left pane", Bold: true}),
			rasm.Init(&text.Text{Text: "Drag the divider"}),
		},
	})
	right := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Right pane", Bold: true}),
			rasm.Init(&text.Text{Text: "Double-click to reset"}),
		},
	})
	root := rasm.Init(&split.Split{Left: left, Right: right, InitialRatio: 0.65, Resizable: true})
	// #endregion split-alternate
	example.Show("split", 560, 240, root)
}
