// SPDX-License-Identifier: GPL-3.0-or-later

// Command split divides available width between two panes by ratio.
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
	// #region split
	left := kit.NewColumn(
		kit.NewLabel("Left pane",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("40% of available width",
			kit.LabelOpts{}),
	)
	right := kit.NewColumn(
		kit.NewLabel("Right pane",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("60% of available width",
			kit.LabelOpts{}),
	)
	root := kit.NewSplitWith(left, right)
	// #endregion split
	example.Show("split", 560, 240, root)
}

func alternate() {
	// #region split-alternate
	left := kit.NewColumn(
		kit.NewLabel("Wide left pane",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("65% of available width",
			kit.LabelOpts{}),
	)
	right := kit.NewColumn(
		kit.NewLabel("Right pane",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("35% of available width",
			kit.LabelOpts{}),
	)
	root := kit.NewSplitWith(left, right, kit.SplitOpts{Factor: new(0.65)})
	// #endregion split-alternate
	example.Show("split", 560, 240, root)
}
