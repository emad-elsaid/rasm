// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-1 starts a task window with a heading.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	// #region todo-step-1
	app := app.NewAppWith("To-do", [2]int{420, 220}, app.AppOpts{},
		label.New("My tasks", label.Opt{}),
	)
	// #endregion todo-step-1
	example.Run(app)
}
