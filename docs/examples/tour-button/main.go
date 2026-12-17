// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-button pairs a greeting with a Save button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	// #region tour-button
	label := label.New("Hello, BUI", label.Opt{Bold: true})
	button := button.New("Save", button.Opt{
		Icon:    "FILE_TICK",
		OnClick: func() {},
	})
	// #endregion tour-button
	example.Show("tour-button", 360, 140, label, button)
}
