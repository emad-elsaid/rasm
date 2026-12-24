// SPDX-License-Identifier: GPL-3.0-or-later

// Command hello prints a message when a button is clicked.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region hello
	a := app.New()
	root := column.New(column.Opt{Padding: 18, Spacing: new(12)},
		label.New("Hello, Rasm", label.Opt{Bold: true}),
		button.New("Click me", button.Opt{OnClick: func() { fmt.Println("clicked") }}),
	)
	window := a.NewWindowWith("Hello", [2]int{380, 170}, app.Opts{}, root)
	// #endregion hello
	example.Run(window)
}
