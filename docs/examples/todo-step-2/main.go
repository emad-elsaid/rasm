// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-2 adds a task field and an Add button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region todo-step-2
	app := app.NewAppWith("To-do", [2]int{420, 220}, app.AppOpts{},
		label.New("My tasks", label.Opt{}),
		row.New(
			row.Opt{},
			text.New("Task", "", text.Opt{
				Placeholder: "Write a task",
			}),
			button.New("Add", button.Opt{
				Fixed: true,
			}),
		),
	)
	// #endregion todo-step-2
	example.Run(app)
}
