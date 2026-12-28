// SPDX-License-Identifier: GPL-3.0-or-later

// #region hello

// Command hello updates a badge when the user clicks a button.
package main

import (
	"log"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	a := app.New()
	defer a.Close()

	status := rasm.Init(&badge.Badge{Text: "Ready"})
	root := rasm.Init(&column.Column{
		Padding: 18,
		Spacing: 12,
		Content: []rasm.Widget{
			status,
			rasm.Init(
				&button.Button{Caption: text.Text{Text: "Click me"}, OnClick: func() { status.SetText("Hello, Rasm") }},
			),
		},
	})
	a.NewWindowWith("Hello", [2]int{380, 170}, app.Opts{}, root)

	if err := a.Run(); err != nil {
		log.Print(err)
	}
}

// #endregion hello
