// SPDX-License-Identifier: GPL-3.0-or-later

// Command color-picker edits an RGB color with a picker.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region color-picker
	node := swatch.New(
		"Color", kit.Color3(0.9, 0.3, 0.1),
		swatch.Opt{},
	)
	// #endregion color-picker
	example.Show("color-picker", 440, 100, node)
}

func alternate() {
	// #region color-picker-alternate
	node := swatch.New(
		"Accent", kit.Color3(0.1, 0.7, 0.4),
		swatch.Opt{Picker: "square", NoAlpha: true},
	)
	// #endregion color-picker-alternate
	example.Show("color-picker", 440, 100, node)
}
