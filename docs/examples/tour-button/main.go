// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-button
	label := ui.Label("Hello, BUI", ui.LabelOpts{Bold: true})
	button := ui.Button("Save", ui.ButtonOpts{
		Icon:    "FILE_TICK",
		OnClick: func() {},
	})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, button)
}
