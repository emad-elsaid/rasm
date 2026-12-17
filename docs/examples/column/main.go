// SPDX-License-Identifier: GPL-3.0-or-later

// Command column stacks controls vertically with configurable spacing.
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
	// #region column
	root := kit.NewColumn(
		kit.NewLabel("First", kit.LabelOpts{}),
		kit.NewLabel("Second", kit.LabelOpts{}),
	)
	// #endregion column
	example.Show("column", 360, 160, root)
}

func alternate() {
	// #region column-alternate
	root := kit.NewColumnWith(
		kit.StackOpts{Spacing: new(16), Padding: 12},
		kit.NewLabel("First", kit.LabelOpts{}),
		kit.NewLabel("Second", kit.LabelOpts{}),
	)
	// #endregion column-alternate
	example.Show("column", 360, 160, root)
}
