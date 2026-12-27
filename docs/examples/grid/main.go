// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid arranges numbered labels in rows and columns.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region grid
	root := rasm.Init(&grid.Grid{
		Content: []rasm.Widget{
			text.New("One", text.Opt{}),
			text.New("Two", text.Opt{}),
			text.New("Three", text.Opt{}),
			text.New("Four", text.Opt{}),
		},
	})
	// #endregion grid
	example.Show("grid", 420, 180, root)
}

func alternate() {
	// #region grid-alternate
	root := rasm.Init(&grid.Grid{
		Columns: 3,
		Spacing: 12,
		Padding: 8,
		Content: []rasm.Widget{
			text.New("One", text.Opt{}),
			text.New("Two", text.Opt{}),
			text.New("Three", text.Opt{}),
			text.New("Four", text.Opt{}),
			text.New("Five", text.Opt{}),
			text.New("Six", text.Opt{}),
		},
	})
	// #endregion grid-alternate
	example.Show("grid", 420, 180, root)
}
