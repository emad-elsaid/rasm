// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region colors
	row := ui.Row(ui.StackOpts{},
		ui.ColorSwatch("Base", ui.Color{0.2, 0.5, 0.9, 1}, ui.SwatchOpts{}),
		ui.ColorSwatch("Alpha", ui.Color{0.9, 0.4, 0.2, 0.5}, ui.SwatchOpts{}),
		ui.ColorPicker("Picker", ui.Color{0.2, 0.9, 0.4, 1}, ui.ColorPickerOpts{}),
	)
	// #endregion colors
	example.Show("colors", 460, 120, row)
}
