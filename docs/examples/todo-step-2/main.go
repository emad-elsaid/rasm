// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-2 adds a task field and an Add button.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region todo-step-2
	a := app.New()
	root := column.New(column.Opt{Padding: 8, Spacing: new(6)},
		text.New("My tasks", text.Opt{}),
		row.New(
			row.Opt{Items: []flex.Item{flex.Portion(1), {}}},
			textfield.New("Task", "", textfield.Opt{
				Placeholder: "Write a task",
			}),
			button.New("Add", button.Opt{}),
		),
	)
	window := a.NewWindowWith("To-do", [2]int{420, 220}, app.Opts{}, root)
	// #endregion todo-step-2
	example.Run(window)
}
