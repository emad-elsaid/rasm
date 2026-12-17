// SPDX-License-Identifier: GPL-3.0-or-later

// Command hello prints a message when a button is clicked.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region hello
	app := ui.NewAppWith("Hello", [2]int{380, 170}, ui.AppOpts{
		Padding: new(18),
		Spacing: new(12),
	},
		uiwidgets.Label("Hello, BUI", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Button("Click me", uiwidgets.ButtonOpts{OnClick: func() { fmt.Println("clicked") }}),
	)
	// #endregion hello
	example.Run(app)
}
