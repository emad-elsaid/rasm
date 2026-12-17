// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-3 appends placeholder tasks to a scrolling list.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region todo-step-3
	tasks := column.New(column.Opt{})

	app := app.NewAppWith("To-do", [2]int{420, 220}, app.AppOpts{},
		label.New("My tasks", label.Opt{}),
		row.New(
			row.Opt{},
			text.New("Task", "", text.Opt{
				Placeholder: "Write a task",
			}),
			button.New("Add", button.Opt{
				Fixed: true,
				OnClick: func() {
					tasks.Add(box.New(box.Opt{}, label.New("New task", label.Opt{})))
				},
			}),
		),
		label.New("Your tasks", label.Opt{}),
		scroll.New(tasks, scroll.Opt{Height: 100}),
	)
	// #endregion todo-step-3
	example.Run(app)
}
