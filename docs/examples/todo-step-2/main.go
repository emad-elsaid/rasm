// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-2 adds a task field and an Add button.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 6,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "My tasks"}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					rasm.Init(&textfield.TextField{Label: "Task", Placeholder: "Write a task"}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Add"}}),
				},
			}),
		},
	})
	window := a.NewWindowWith("To-do", [2]int{420, 220}, app.Opts{}, root)
	// #endregion todo-step-2
	example.Run(window)
}
