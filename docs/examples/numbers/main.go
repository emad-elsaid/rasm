// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region numbers
	column := ui.Column(ui.StackOpts{},
		ui.NumberField("Count", 42.5, ui.NumberOpts{
			Min: ui.Ptr(0.0), Max: ui.Ptr(100.0), Precision: ui.Ptr(1),
		}),
		ui.NumberSlider("Mix", 0.4, ui.NumberOpts{
			Min: ui.Ptr(0.0), Max: ui.Ptr(1.0),
		}),
		ui.Int("Steps", 5, ui.NumberOpts{}),
	)
	// #endregion numbers
	example.Show("numbers", 380, 220, column)
}
