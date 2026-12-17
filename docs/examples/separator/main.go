// SPDX-License-Identifier: GPL-3.0-or-later

// Command separator divides two sections of a column.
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
	// #region separator
	root := kit.NewColumn(
		kit.NewLabel("Section one", kit.LabelOpts{}),
		kit.NewSeparator(
			kit.SeparatorOpts{Line: true},
		),
		kit.NewLabel("Section two", kit.LabelOpts{}),
	)
	// #endregion separator
	example.Show("separator", 360, 160, root)
}

func alternate() {
	// #region separator-alternate
	factor := 1.5
	root := kit.NewColumn(
		kit.NewLabel("Section one", kit.LabelOpts{}),
		kit.NewSeparator(
			kit.SeparatorOpts{Factor: &factor},
		),
		kit.NewLabel("Section two", kit.LabelOpts{}),
	)
	// #endregion separator-alternate
	example.Show("separator", 360, 160, root)
}
