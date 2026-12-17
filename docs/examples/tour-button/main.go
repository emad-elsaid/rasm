// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-button pairs a greeting with a Save button.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-button
	label := kit.NewLabel("Hello, BUI", kit.LabelOpts{Bold: true})
	button := controls.NewButton("Save", controls.ButtonOpts{
		Icon:    "FILE_TICK",
		OnClick: func() {},
	})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, button)
}
