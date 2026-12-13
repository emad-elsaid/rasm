// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region widgets
	row1 := ui.Row(uiwidgets.Button("Button", uiwidgets.ButtonOpts{OnClick: func() {}}),
		uiwidgets.Checkbox("Check", true, uiwidgets.CheckOpts{}),
		uiwidgets.Toggle("Toggle", true, uiwidgets.CheckOpts{}),
	)
	row2 := ui.Row(uiwidgets.NumberField("Count", 42, uiwidgets.NumberOpts{Min: new(0.0), Max: new(100.0), Integer: true}),
		uiwidgets.NumberSlider("Mix", 0.4, uiwidgets.NumberOpts{Min: new(0.0), Max: new(1.0)}),
	)
	row3 := ui.Row(uiwidgets.TextField("Name", "Cube", uiwidgets.TextOpts{}),
		uiwidgets.Dropdown("Mode", []string{"Add", "Multiply"}, "Add", uiwidgets.DropdownOpts{}),
	)
	row4 := ui.Row(uiwidgets.ColorSwatch("Color", ui.Color{0.2, 0.5, 0.9, 1}, uiwidgets.SwatchOpts{}),
		uiwidgets.Progress(0.6, uiwidgets.ProgressOpts{Text: "60%"}),
	)

	app := ui.NewWith("Widgets", [2]int{620, 360}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	},
		ui.Panel("Widgets", row1, row2, row3, row4,
			uiwidgets.Meter(0.7, uiwidgets.MeterOpts{Low: new(0.2), High: new(0.8)}),
		),
	)
	// #endregion widgets
	example.Run(app)
}
