// SPDX-License-Identifier: GPL-3.0-or-later

// Command color-swatch displays an editable tint as a swatch.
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
	// #region color-swatch
	node := swatch.New("Tint", kit.Color3(0.2, 0.6, 0.9), swatch.Opt{})
	// #endregion color-swatch
	example.Show("color-swatch", 440, 100, node)
}

func alternate() {
	// #region color-swatch-alternate
	node := swatch.New(
		"Accent", kit.Color3(0.9, 0.2, 0.35),
		swatch.Opt{Picker: "square", NoAlpha: true},
	)
	// #endregion color-swatch-alternate
	example.Show("color-swatch", 440, 100, node)
}
