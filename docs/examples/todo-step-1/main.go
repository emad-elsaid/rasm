// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-1 starts a task window with a heading.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region todo-step-1
	a := app.New()
	root := rasm.Init(
		&column.Column{Padding: 8, Spacing: 6, Content: []rasm.Widget{rasm.Init(&text.Text{String: "My tasks"})}},
	)
	window := a.NewWindowWith("To-do", [2]int{420, 220}, app.Opts{}, root)
	// #endregion todo-step-1
	example.Run(window)
}
