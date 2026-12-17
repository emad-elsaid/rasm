// SPDX-License-Identifier: GPL-3.0-or-later

// Command enum-row selects an axis with a row of mutually exclusive buttons.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region enum-row
	node := enum.New("Axis", []string{"X", "Y", "Z"}, "X", enum.Opt{})
	// #endregion enum-row
	example.Show("enum-row", 440, 100, node)
}

func alternate() {
	// #region enum-row-alternate
	node := enum.New(
		"Axis", []string{"X", "Y", "Z"}, "Y",
		enum.Opt{Vertical: true},
	)
	// #endregion enum-row-alternate
	example.Show("enum-row", 180, 140, node)
}
