// SPDX-License-Identifier: GPL-3.0-or-later

// Command split divides available width between two panes by ratio.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/split"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region split
	left := column.New(
		column.Opt{},
		label.New("Left pane",
			label.Opt{Bold: true}),
		label.New("40% of available width", label.Opt{}),
	)
	right := column.New(
		column.Opt{},
		label.New("Right pane",
			label.Opt{Bold: true}),
		label.New("60% of available width", label.Opt{}),
	)
	root := split.New(left, right, split.Opt{})
	// #endregion split
	example.Show("split", 560, 240, root)
}

func alternate() {
	// #region split-alternate
	left := column.New(
		column.Opt{},
		label.New("Wide left pane",
			label.Opt{Bold: true}),
		label.New("Drag the divider", label.Opt{}),
	)
	right := column.New(
		column.Opt{},
		label.New("Right pane",
			label.Opt{Bold: true}),
		label.New("Double-click to reset", label.Opt{}),
	)
	root := split.New(left, right, split.Opt{Factor: new(0.65), Resizable: true})
	// #endregion split-alternate
	example.Show("split", 560, 240, root)
}
