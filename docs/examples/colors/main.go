// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region colors
	row := ui.Row(uiwidgets.ColorSwatch("Base", ui.Color{0.2, 0.5, 0.9, 1}, uiwidgets.SwatchOpts{}),
		uiwidgets.ColorSwatch("Alpha", ui.Color{0.9, 0.4, 0.2, 0.5}, uiwidgets.SwatchOpts{}),
		uipopover.ColorPicker("Picker", ui.Color{0.2, 0.9, 0.4, 1}, uipopover.ColorPickerOpts{}),
	)
	// #endregion colors
	example.Show("colors", 460, 120, row)
}
