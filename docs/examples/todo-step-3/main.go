// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-3 appends placeholder tasks to a scrolling list.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-3
	tasks := ui.Column()

	app := ui.NewAppWith("To-do", [2]int{420, 220}, ui.AppOpts{},
		widgets.Label("My tasks"),
		ui.Row(
			widgets.TextField("Task", "", widgets.TextOpts{
				Placeholder: "Write a task",
			}),
			widgets.Button("Add", widgets.ButtonOpts{
				Fixed: true,
				OnClick: func() {
					tasks.Add(ui.Box(widgets.Label("New task")))
				},
			}),
		),
		widgets.Label("Your tasks"),
		ui.ScrollView(tasks, ui.ScrollOpts{Height: 100}),
	)
	// #endregion todo-step-3
	example.Run(app)
}
