// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region choices
	column := ui.Column(uiwidgets.Dropdown("Mode", []string{"Add", "Multiply", "Subtract"}, "Add", uiwidgets.DropdownOpts{}),
		uiwidgets.EnumRow("Axis", []string{"X", "Y", "Z"}, "X", uiwidgets.EnumOpts{}),
	)
	// #endregion choices
	example.Show("choices", 380, 180, column)
}
