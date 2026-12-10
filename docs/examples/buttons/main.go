// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region buttons
	row := ui.Row(ui.StackOpts{},
		ui.Button("Default", ui.ButtonOpts{OnClick: func() {}}),
		ui.Button("Icon", ui.ButtonOpts{Icon: "PLAY", OnClick: func() {}}),
		ui.Button("Flat", ui.ButtonOpts{Flat: true, OnClick: func() {}}),
		ui.IconButton("TRASH", ui.IconButtonOpts{OnClick: func() {}}),
	)
	// #endregion buttons
	example.Show("buttons", 560, 110, row)
}
