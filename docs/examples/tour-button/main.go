// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-button pairs a greeting with a Save button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-button
	label := uiwidgets.Label("Hello, BUI", uiwidgets.LabelOpts{Bold: true})
	button := uiwidgets.Button("Save", uiwidgets.ButtonOpts{
		Icon:    "FILE_TICK",
		OnClick: func() {},
	})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, button)
}
