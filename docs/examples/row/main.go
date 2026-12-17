// SPDX-License-Identifier: GPL-3.0-or-later

// Command row shares horizontal space between a name and a value.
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
	// #region row
	root := kit.NewRow(
		kit.NewLabel("Name", kit.LabelOpts{}),
		kit.NewLabel("Value", kit.LabelOpts{}),
	)
	// #endregion row
	example.Show("row", 420, 120, root)
}

func alternate() {
	// #region row-alternate
	root := kit.NewRowWith(
		kit.StackOpts{Spacing: new(16), Padding: 8},
		kit.NewLabel(
			"Name",
			kit.LabelOpts{Fixed: true},
		),
		kit.NewLabel("Value fills the remaining width",
			kit.LabelOpts{}),
	)
	// #endregion row-alternate
	example.Show("row", 420, 120, root)
}
