// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region hello
	app := ui.NewApp("Hello", [2]int{380, 170}, ui.AppOpts{
		Padding: ui.Ptr(18),
		Spacing: ui.Ptr(12),
	},
		ui.Label("Hello, BUI", ui.LabelOpts{Bold: true}),
		ui.Button("Click me", ui.ButtonOpts{OnClick: func() { fmt.Println("clicked") }}),
	)
	// #endregion hello
	example.Run(app, "hello", 380, 170)
}
