// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid arranges numbered labels in rows and columns.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region grid
	root := grid.New(
		grid.Opt{},
		label.New("One", label.Opt{}),
		label.New("Two", label.Opt{}),
		label.New("Three", label.Opt{}),
		label.New("Four", label.Opt{}),
	)
	// #endregion grid
	example.Show("grid", 420, 180, root)
}

func alternate() {
	// #region grid-alternate
	root := grid.New(
		grid.Opt{
			Columns: new(3),
			Spacing: new(12), Padding: 8,
		},
		label.New("One", label.Opt{}),
		label.New("Two", label.Opt{}),
		label.New("Three", label.Opt{}),
		label.New("Four", label.Opt{}),
		label.New("Five", label.Opt{}),
		label.New("Six", label.Opt{}),
	)
	// #endregion grid-alternate
	example.Show("grid", 420, 180, root)
}
