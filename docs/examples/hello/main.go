// SPDX-License-Identifier: GPL-3.0-or-later

// Command hello prints a message when a button is clicked.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	// #region hello
	app := app.NewAppWith("Hello", [2]int{380, 170}, app.AppOpts{
		Padding: new(18),
		Spacing: new(12),
	},
		label.New("Hello, BUI", label.Opt{Bold: true}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	// #endregion hello
	example.Run(app)
}
