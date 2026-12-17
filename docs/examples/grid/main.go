// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid arranges numbered labels in rows and columns.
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
	// #region grid
	root := kit.NewGrid(
		kit.NewLabel("One", kit.LabelOpts{}),
		kit.NewLabel("Two", kit.LabelOpts{}),
		kit.NewLabel("Three", kit.LabelOpts{}),
		kit.NewLabel("Four", kit.LabelOpts{}),
	)
	// #endregion grid
	example.Show("grid", 420, 180, root)
}

func alternate() {
	// #region grid-alternate
	root := kit.NewGridWith(
		kit.GridOpts{
			Columns: new(3),
			Spacing: new(12), Padding: 8,
		},
		kit.NewLabel("One", kit.LabelOpts{}),
		kit.NewLabel("Two", kit.LabelOpts{}),
		kit.NewLabel("Three", kit.LabelOpts{}),
		kit.NewLabel("Four", kit.LabelOpts{}),
		kit.NewLabel("Five", kit.LabelOpts{}),
		kit.NewLabel("Six", kit.LabelOpts{}),
	)
	// #endregion grid-alternate
	example.Show("grid", 420, 180, root)
}
