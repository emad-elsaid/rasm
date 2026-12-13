// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region buttons
	row := ui.Row(uiwidgets.Button("Default", uiwidgets.ButtonOpts{OnClick: func() {}}),
		uiwidgets.Button("Icon", uiwidgets.ButtonOpts{Icon: "PLAY", OnClick: func() {}}),
		uiwidgets.Button("Flat", uiwidgets.ButtonOpts{Flat: true, OnClick: func() {}}),
		uiwidgets.IconButton("TRASH", uiwidgets.IconButtonOpts{OnClick: func() {}}),
	)
	// #endregion buttons
	example.Show("buttons", 560, 110, row)
}
