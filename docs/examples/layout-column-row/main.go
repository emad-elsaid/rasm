// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region layout-column-row
	column := ui.ColumnWith(ui.StackOpts{Padding: 12, Spacing: new(8)},
		ui.Row(uiwidgets.Label("Left", uiwidgets.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			uiwidgets.Label("Right", uiwidgets.LabelOpts{}),
		),
		ui.Row(uiwidgets.Button("OK", uiwidgets.ButtonOpts{OnClick: func() {}}),
			uiwidgets.Button("Cancel", uiwidgets.ButtonOpts{OnClick: func() {}}),
		),
	)
	// #endregion layout-column-row
	example.Show("layout-column-row", 480, 180, column)
}
