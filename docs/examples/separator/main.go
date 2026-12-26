// SPDX-License-Identifier: GPL-3.0-or-later

// Command separator divides two sections of a column.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region separator
	root := column.New(
		column.Opt{},
		text.New("Section one", text.Opt{}),
		separator.New(
			separator.Opt{Line: true},
		),
		text.New("Section two", text.Opt{}),
	)
	// #endregion separator
	example.Show("separator", 360, 160, root)
}

func alternate() {
	// #region separator-alternate
	factor := 1.5
	root := column.New(
		column.Opt{},
		text.New("Section one", text.Opt{}),
		separator.New(
			separator.Opt{Factor: &factor},
		),
		text.New("Section two", text.Opt{}),
	)
	// #endregion separator-alternate
	example.Show("separator", 360, 160, root)
}
