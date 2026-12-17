// SPDX-License-Identifier: GPL-3.0-or-later

// Command color-picker edits an RGB color with a picker.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region color-picker
	node := uipopover.ColorPicker(
		"Color", ui.Color3(0.9, 0.3, 0.1),
		uipopover.ColorPickerOpts{},
	)
	// #endregion color-picker
	example.Show("color-picker", 440, 100, node)
}

func alternate() {
	// #region color-picker-alternate
	node := uipopover.ColorPicker(
		"Accent", ui.Color3(0.1, 0.7, 0.4),
		uipopover.ColorPickerOpts{Picker: "square", NoAlpha: true},
	)
	// #endregion color-picker-alternate
	example.Show("color-picker", 440, 100, node)
}
