// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-5 adds optional multiline task descriptions.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region todo-step-5
	type todoTask struct {
		title       string
		description string
	}

	draftTitle, draftDescription := "", ""
	tasks := ui.Column()
	titleInput := widgets.TextField("Task", "", widgets.TextOpts{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := widgets.TextArea("", widgets.TextAreaOpts{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})
	addTask := func(title, description string) {
		item := &todoTask{title: title, description: description}
		tasks.Add(ui.Box(ui.Column(
			widgets.Label(item.title, widgets.LabelOpts{Bold: true}),
			widgets.Label(item.description),
		)))
	}
	app := ui.NewAppWith("To-do", [2]int{520, 430}, ui.AppOpts{},
		widgets.Label("My tasks"),
		ui.Row(
			titleInput,
			widgets.Button("Add", widgets.ButtonOpts{
				Fixed: true,
				OnClick: func() {
					title := strings.TrimSpace(draftTitle)
					if title == "" {
						return
					}
					addTask(title, strings.TrimSpace(draftDescription))
					draftTitle, draftDescription = "", ""
					titleInput.SetTextValue("")
					descriptionInput.SetTextValue("")
				},
			}),
		),
		widgets.Label("Description (optional)"),
		descriptionInput,
		widgets.Label("Your tasks"),
		ui.ScrollView(tasks, ui.ScrollOpts{Height: 200}),
	)
	// #endregion todo-step-5
	example.Run(app)
}
