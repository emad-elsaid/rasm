// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-4 creates tasks from the text field.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-4
	draft := "Plan the week"
	tasks := ui.Column()
	entry := widgets.TextField("Task", "Plan the week", widgets.TextOpts{
		OnChange: func(value string) {
			draft = value
		},
	})
	app := ui.NewAppWith("To-do", [2]int{520, 430}, ui.AppOpts{},
		widgets.Label("My tasks"),
		ui.Row(
			entry,
			widgets.Button("Add", widgets.ButtonOpts{
				Fixed: true,
				OnClick: func() {
					title := strings.TrimSpace(draft)
					if title == "" {
						return
					}
					tasks.Add(ui.Box(widgets.Label(title)))
					draft = ""
					entry.SetTextValue("")
				},
			}),
		),
		widgets.Label("Your tasks"),
		ui.ScrollView(tasks, ui.ScrollOpts{Height: 200}),
	)
	// #endregion todo-step-4
	example.Run(app)
}
