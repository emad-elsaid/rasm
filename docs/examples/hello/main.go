// SPDX-License-Identifier: GPL-3.0-or-later

// Command hello prints a message when a button is clicked.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region hello
	app := app.NewAppWith("Hello", [2]int{380, 170}, app.AppOpts{
		Padding: new(18),
		Spacing: new(12),
	},
		kit.NewLabel("Hello, BUI", kit.LabelOpts{Bold: true}),
		controls.NewButton("Click me", controls.ButtonOpts{OnClick: func() { fmt.Println("clicked") }}),
	)
	// #endregion hello
	example.Run(app)
}
