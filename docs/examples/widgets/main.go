// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region widgets
	row1 := ui.Row(ui.StackOpts{},
		ui.Button("Button", ui.ButtonOpts{OnClick: func() {}}),
		ui.Checkbox("Check", true, ui.CheckOpts{}),
		ui.Toggle("Toggle", true, ui.CheckOpts{}),
	)
	row2 := ui.Row(ui.StackOpts{},
		ui.NumberField("Count", 42, ui.NumberOpts{Min: ui.Ptr(0.0), Max: ui.Ptr(100.0), Integer: true}),
		ui.NumberSlider("Mix", 0.4, ui.NumberOpts{Min: ui.Ptr(0.0), Max: ui.Ptr(1.0)}),
	)
	row3 := ui.Row(ui.StackOpts{},
		ui.TextField("Name", "Cube", ui.TextOpts{}),
		ui.Dropdown("Mode", []string{"Add", "Multiply"}, "Add", ui.DropdownOpts{}),
	)
	row4 := ui.Row(ui.StackOpts{},
		ui.ColorSwatch("Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.SwatchOpts{}),
		ui.Progress(0.6, ui.ProgressOpts{Text: "60%"}),
	)

	app := ui.NewApp("Widgets", [2]int{620, 360}, ui.AppOpts{
		Padding: ui.Ptr(16),
		Spacing: ui.Ptr(10),
	},
		ui.Panel("Widgets", ui.PanelOpts{},
			row1, row2, row3, row4,
			ui.Meter(0.7, ui.MeterOpts{Low: ui.Ptr(0.2), High: ui.Ptr(0.8)}),
		),
	)
	// #endregion widgets
	example.Run(app, "widgets", 620, 360)
}
