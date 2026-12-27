// SPDX-License-Identifier: GPL-3.0-or-later

// Command color-picker edits an RGB color with a picker.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region color-picker
	node := rasm.Init(&swatch.Swatch{Label: "Color", Color: colors.Color3(0.9, 0.3, 0.1)})

	node.ColorPickerOpener = func(*rasm.Base) *rasm.Base {
		return rasm.Init(&colorpicker.ColorPicker{Swatch: node}).BaseWidget()
	}
	// #endregion color-picker
	example.Show("color-picker", 440, 440, node)
}

func alternate() {
	// #region color-picker-alternate
	node := rasm.Init(&swatch.Swatch{
		Label:   "Accent",
		Color:   colors.Color3(0.1, 0.7, 0.4),
		Square:  true,
		NoAlpha: true,
	})
	// #endregion color-picker-alternate
	example.Show("color-picker", 440, 440, node)
}
