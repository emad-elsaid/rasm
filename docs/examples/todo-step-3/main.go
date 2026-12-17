// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-3 appends placeholder tasks to a scrolling list.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region todo-step-3
	tasks := kit.NewColumn()

	app := app.NewAppWith("To-do", [2]int{420, 220}, app.AppOpts{},
		kit.NewLabel("My tasks"),
		kit.NewRow(
			text.NewTextField("Task", "", text.TextOpts{
				Placeholder: "Write a task",
			}),
			controls.NewButton("Add", controls.ButtonOpts{
				Fixed: true,
				OnClick: func() {
					tasks.Add(kit.NewBox(kit.NewLabel("New task")))
				},
			}),
		),
		kit.NewLabel("Your tasks"),
		kit.NewScrollView(tasks, kit.ScrollOpts{Height: 100}),
	)
	// #endregion todo-step-3
	example.Run(app)
}
