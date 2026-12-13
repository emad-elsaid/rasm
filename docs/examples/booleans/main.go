// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region booleans
	column := ui.Column(uiwidgets.Checkbox("Checked", true, uiwidgets.CheckOpts{}),
		uiwidgets.Checkbox("Unchecked", false, uiwidgets.CheckOpts{}),
		uiwidgets.Toggle("Enabled", true, uiwidgets.CheckOpts{}),
		uiwidgets.Toggle("Disabled", false, uiwidgets.CheckOpts{Opts: ui.Opts{Disabled: true}}),
		uiwidgets.Decorator(true, uiwidgets.CheckOpts{}),
	)
	// #endregion booleans
	example.Show("booleans", 320, 260, column)
}
