// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region numbers
	column := ui.Column(uiwidgets.NumberField("Count", 42.5, uiwidgets.NumberOpts{
		Min: new(0.0), Max: new(100.0), Precision: new(1),
	}),
		uiwidgets.NumberSlider("Mix", 0.4, uiwidgets.NumberOpts{
			Min: new(0.0), Max: new(1.0),
		}),
		uiwidgets.Int("Steps", 5, uiwidgets.NumberOpts{}),
	)
	// #endregion numbers
	example.Show("numbers", 380, 220, column)
}
