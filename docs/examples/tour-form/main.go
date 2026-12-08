package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-form
	form := ui.Column(ui.StackOpts{},
		ui.Row(ui.StackOpts{},
			ui.Label("Name", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			ui.TextField("", "Cube", ui.TextOpts{}),
		),
		ui.Row(ui.StackOpts{},
			ui.NumberField("Count", 42, ui.NumberOpts{Integer: true}),
			ui.Dropdown("Mode", []string{"Add", "Multiply"}, "Add", ui.DropdownOpts{}),
		),
		ui.Row(ui.StackOpts{},
			ui.Button("OK", ui.ButtonOpts{OnClick: func() {}}),
			ui.Button("Cancel", ui.ButtonOpts{OnClick: func() {}}),
		),
	)
	panel := ui.Panel("Object", ui.PanelOpts{}, form)
	// #endregion tour-form
	example.Show("tour-form", 520, 230, panel)
}
