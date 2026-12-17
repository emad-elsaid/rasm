// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-form combines text, numeric and choice fields in a form.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-form
	form := kit.NewColumn(kit.NewRow(kit.NewLabel("Name", kit.LabelOpts{Fixed: true}),
		text.NewTextField("", "Cube", text.TextOpts{}),
	),
		kit.NewRow(number.NewNumberField("Count", 42, number.NumberOpts{Integer: true}),
			menus.NewDropdown("Mode", []string{"Add", "Multiply"}, "Add", menus.DropdownOpts{}),
		),
		kit.NewRow(controls.NewButton("OK", controls.ButtonOpts{OnClick: func() {}}),
			controls.NewButton("Cancel", controls.ButtonOpts{OnClick: func() {}}),
		),
	)
	// #endregion tour-form
	example.Show("tour-form", 520, 230, form)
}
