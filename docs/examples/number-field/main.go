// SPDX-License-Identifier: GPL-3.0-or-later

// Command number-field edits a scale factor with an optional multiplier suffix.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region number-field
	node := number.New("Scale", 1.25, number.Opt{})
	// #endregion number-field
	example.Show("number-field", 440, 100, node)
}

func alternate() {
	// #region number-field-alternate
	node := number.New("Scale", 1.25, number.Opt{
		Min:       new(0.0),
		Max:       new(10.0),
		Step:      new(0.25),
		Precision: new(2),
		Suffix:    "×",
	})
	// #endregion number-field-alternate
	example.Show("number-field", 440, 100, node)
}
