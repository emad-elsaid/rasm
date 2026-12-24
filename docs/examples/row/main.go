// SPDX-License-Identifier: GPL-3.0-or-later

// Command row shares horizontal space between a name and a value.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region row
	root := row.New(
		row.Opt{},
		label.New("Name", label.Opt{}),
		label.New("Value", label.Opt{}),
	)
	// #endregion row
	example.Show("row", 420, 120, root)
}

func alternate() {
	// #region row-alternate
	root := row.New(
		row.Opt{Items: []flex.Item{{}}, Spacing: new(16), Padding: 8},
		label.New(
			"Name",
			label.Opt{},
		),
		label.New("Value fills the remaining width", label.Opt{}),
	)
	// #endregion row-alternate
	example.Show("row", 420, 120, root)
}
