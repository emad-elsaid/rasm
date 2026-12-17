// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-4 creates tasks from the text field.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region todo-step-4
	draft := "Plan the week"
	tasks := kit.NewColumn()
	entry := text.NewTextField("Task", "Plan the week", text.TextOpts{
		OnChange: func(value string) {
			draft = value
		},
	})
	app := app.NewAppWith("To-do", [2]int{520, 430}, app.AppOpts{},
		kit.NewLabel("My tasks"),
		kit.NewRow(
			entry,
			controls.NewButton("Add", controls.ButtonOpts{
				Fixed: true,
				OnClick: func() {
					title := strings.TrimSpace(draft)
					if title == "" {
						return
					}
					tasks.Add(kit.NewBox(kit.NewLabel(title)))
					draft = ""
					entry.SetTextValue("")
				},
			}),
		),
		kit.NewLabel("Your tasks"),
		kit.NewScrollView(tasks, kit.ScrollOpts{Height: 200}),
	)
	// #endregion todo-step-4
	example.Run(app)
}
