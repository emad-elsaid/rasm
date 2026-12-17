// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-form combines text, numeric and choice fields in a form.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-form
	form := ui.Column(ui.Row(uiwidgets.Label("Name", uiwidgets.LabelOpts{Fixed: true}),
		uiwidgets.TextField("", "Cube", uiwidgets.TextOpts{}),
	),
		ui.Row(uiwidgets.NumberField("Count", 42, uiwidgets.NumberOpts{Integer: true}),
			uiwidgets.Dropdown("Mode", []string{"Add", "Multiply"}, "Add", uiwidgets.DropdownOpts{}),
		),
		ui.Row(uiwidgets.Button("OK", uiwidgets.ButtonOpts{OnClick: func() {}}),
			uiwidgets.Button("Cancel", uiwidgets.ButtonOpts{OnClick: func() {}}),
		),
	)
	// #endregion tour-form
	example.Show("tour-form", 520, 230, form)
}
