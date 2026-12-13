// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region layout-align
	column := ui.ColumnWith(ui.StackOpts{Align: true},
		uiwidgets.Button("One", uiwidgets.ButtonOpts{OnClick: func() {}}),
		uiwidgets.Button("Two", uiwidgets.ButtonOpts{OnClick: func() {}}),
	)
	box := ui.Box(column)
	// #endregion layout-align
	example.Show("layout-align", 320, 180, box)
}
