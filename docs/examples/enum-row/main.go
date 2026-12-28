// SPDX-License-Identifier: GPL-3.0-or-later

// Command enum-row selects an axis with a row of mutually exclusive buttons.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/enum"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region enum-row
	node := rasm.Init(&enum.Enum{Label: "Axis", Items: []string{"X", "Y", "Z"}, Initial: "X"})
	// #endregion enum-row
	example.Show("enum-row", 440, 100, node)
}

func alternate() {
	// #region enum-row-alternate
	node := rasm.Init(&enum.Enum{Label: "Axis", Items: []string{"X", "Y", "Z"}, Initial: "Y", Vertical: true})
	// #endregion enum-row-alternate
	example.Show("enum-row", 180, 140, node)
}
