// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-row
	row := ui.Row(ui.StackOpts{},
		ui.Button("Save", ui.ButtonOpts{
			Opts:    ui.Opts{Fixed: true},
			OnClick: func() {},
		}),
		ui.Checkbox("Visible", true, ui.CheckOpts{}),
		ui.Toggle("Enabled", true, ui.CheckOpts{}),
	)
	// #endregion tour-row
	example.Show("tour-row", 500, 100, row)
}
