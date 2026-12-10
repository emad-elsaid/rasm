// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region choices
	column := ui.Column(ui.StackOpts{},
		ui.Dropdown("Mode", []string{"Add", "Multiply", "Subtract"}, "Add", ui.DropdownOpts{}),
		ui.EnumRow("Axis", []string{"X", "Y", "Z"}, "X", ui.EnumOpts{}),
	)
	// #endregion choices
	example.Show("choices", 380, 180, column)
}
