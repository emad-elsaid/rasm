// SPDX-License-Identifier: GPL-3.0-or-later

// Command number-field edits a scale factor with an optional multiplier suffix.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region number-field
	node := &number.Number{Label: text.Text{String: "Scale"}, Value: 1.25}
	// #endregion number-field
	example.Show("number-field", 440, 100, node)
}

func alternate() {
	// #region number-field-alternate
	node := &number.Number{
		Label:     text.Text{String: "Length"},
		Value:     1.25,
		Vmin:      0.0,
		HasMin:    true,
		Vmax:      10.0,
		HasMax:    true,
		Step:      0.25,
		Precision: 2,
		Suffix:    " m",
		Units:     map[string]float64{"cm": 0.01, "mm": 0.001},
	}
	// #endregion number-field-alternate
	example.Show("number-field", 440, 100, node)
}
