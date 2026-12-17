// SPDX-License-Identifier: GPL-3.0-or-later

// Command column stacks controls vertically with configurable spacing.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region column
	root := column.New(
		column.Opt{},
		label.New("First", label.Opt{}),
		label.New("Second", label.Opt{}),
	)
	// #endregion column
	example.Show("column", 360, 160, root)
}

func alternate() {
	// #region column-alternate
	root := column.New(
		column.Opt{Spacing: new(16), Padding: 12},
		label.New("First", label.Opt{}),
		label.New("Second", label.Opt{}),
	)
	// #endregion column-alternate
	example.Show("column", 360, 160, root)
}
