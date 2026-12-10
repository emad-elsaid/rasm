// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region booleans
	column := ui.Column(ui.StackOpts{},
		ui.Checkbox("Checked", true, ui.CheckOpts{}),
		ui.Checkbox("Unchecked", false, ui.CheckOpts{}),
		ui.Toggle("Enabled", true, ui.CheckOpts{}),
		ui.Toggle("Disabled", false, ui.CheckOpts{Opts: ui.Opts{Disabled: true}}),
		ui.Decorator(true, ui.CheckOpts{}),
	)
	// #endregion booleans
	example.Show("booleans", 320, 260, column)
}
