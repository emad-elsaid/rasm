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
			text.New("Left pane",
				text.Opt{Bold: true}),
			text.New("40% of available width", text.Opt{}),
		},
	})
	right := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			text.New("Right pane",
				text.Opt{Bold: true}),
			text.New("60% of available width", text.Opt{}),
		},
	})
	root := split.New(left, right, split.Opt{})
	// #endregion split
	example.Show("split", 560, 240, root)
}

func alternate() {
	// #region split-alternate
	left := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			text.New("Wide left pane",
				text.Opt{Bold: true}),
			text.New("Drag the divider", text.Opt{}),
		},
	})
	right := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			text.New("Right pane",
				text.Opt{Bold: true}),
			text.New("Double-click to reset", text.Opt{}),
		},
	})
	root := split.New(left, right, split.Opt{Factor: new(0.65), Resizable: true})
	// #endregion split-alternate
	example.Show("split", 560, 240, root)
}
