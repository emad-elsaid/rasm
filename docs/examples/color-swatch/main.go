// SPDX-License-Identifier: GPL-3.0-or-later

// Command color-swatch displays an editable tint as a swatch.
package main

import (
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region color-swatch
	node := &swatch.Swatch{Label: text.Text{String: "Tint"}, Color: colors.Color3(0.2, 0.6, 0.9)}
	// #endregion color-swatch
	example.Show("color-swatch", 440, 100, node)
}

func alternate() {
	// #region color-swatch-alternate
	node := &swatch.Swatch{
		Label:   text.Text{String: "Accent"},
		Color:   colors.Color3(0.9, 0.2, 0.35),
		Square:  true,
		NoAlpha: true,
	}
	// #endregion color-swatch-alternate
	example.Show("color-swatch", 440, 100, node)
}
