// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-2 adds a task field and an Add button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-2
	app := ui.NewAppWith("To-do", [2]int{420, 220}, ui.AppOpts{},
		widgets.Label("My tasks"),
		ui.Row(
			widgets.TextField("Task", "", widgets.TextOpts{
				Placeholder: "Write a task",
			}),
			widgets.Button("Add", widgets.ButtonOpts{
				Fixed: true,
			}),
		),
	)
	// #endregion todo-step-2
	example.Run(app)
}
