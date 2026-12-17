// SPDX-License-Identifier: GPL-3.0-or-later

// Command enum-row selects an axis with a row of mutually exclusive buttons.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region enum-row
	node := uiwidgets.EnumRow("Axis", []string{"X", "Y", "Z"}, "X")
	// #endregion enum-row
	example.Show("enum-row", 440, 100, node)
}

func alternate() {
	// #region enum-row-alternate
	node := uiwidgets.EnumRow(
		"Axis", []string{"X", "Y", "Z"}, "Y",
		uiwidgets.EnumOpts{Vertical: true},
	)
	// #endregion enum-row-alternate
	example.Show("enum-row", 180, 140, node)
}
