// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-1 starts a task window with a heading.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region todo-step-1
	a := app.New()
	root := column.New(column.Opt{Padding: 8, Spacing: new(6)},
		label.New("My tasks", label.Opt{}),
	)
	window := a.NewWindowWith("To-do", [2]int{420, 220}, app.Opts{}, root)
	// #endregion todo-step-1
	example.Run(window)
}
