// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-6 adds a completion checkbox to each task.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

// #region todo-step-6

type todoTask struct {
	title       string
	description string
	done        bool
}

func (item *todoTask) card() *kit.Node {
	return ui.Box(ui.Row(
		widgets.Checkbox("", item.done, widgets.CheckOpts{
			OnChange: func(value bool) { item.done = value },
		}),
		ui.Column(
			widgets.Label(item.title, widgets.LabelOpts{Bold: true}),
			widgets.Label(item.description),
		),
	))
}

func buildApp() *ui.App {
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
		tasks.Add(item.card())
	}

	return ui.NewAppWith("To-do", [2]int{520, 430}, ui.AppOpts{},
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
}

// #endregion todo-step-6

func main() {
	example.Run(buildApp())
}
