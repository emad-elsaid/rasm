// SPDX-License-Identifier: GPL-3.0-or-later

// Command separator divides two sections of a column.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region separator
	root := column.New(
		column.Opt{},
		label.New("Section one", label.Opt{}),
		separator.New(
			separator.Opt{Line: true},
		),
		label.New("Section two", label.Opt{}),
	)
	// #endregion separator
	example.Show("separator", 360, 160, root)
}

func alternate() {
	// #region separator-alternate
	factor := 1.5
	root := column.New(
		column.Opt{},
		label.New("Section one", label.Opt{}),
		separator.New(
			separator.Opt{Factor: &factor},
		),
		label.New("Section two", label.Opt{}),
	)
	// #endregion separator-alternate
	example.Show("separator", 360, 160, root)
}
