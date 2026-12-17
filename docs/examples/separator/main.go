// SPDX-License-Identifier: GPL-3.0-or-later

// Command separator divides two sections of a column.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region separator
	root := ui.Column(
		uiwidgets.Label("Section one", uiwidgets.LabelOpts{}),
		uiwidgets.Separator(
			uiwidgets.SeparatorOpts{Line: true},
		),
		uiwidgets.Label("Section two", uiwidgets.LabelOpts{}),
	)
	// #endregion separator
	example.Show("separator", 360, 160, root)
}

func alternate() {
	// #region separator-alternate
	factor := 1.5
	root := ui.Column(
		uiwidgets.Label("Section one", uiwidgets.LabelOpts{}),
		uiwidgets.Separator(
			uiwidgets.SeparatorOpts{Factor: &factor},
		),
		uiwidgets.Label("Section two", uiwidgets.LabelOpts{}),
	)
	// #endregion separator-alternate
	example.Show("separator", 360, 160, root)
}
