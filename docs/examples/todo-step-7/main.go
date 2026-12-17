// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-7 adds a delete action to each task.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

// #region todo-step-7

type todoTask struct {
	title       string
	description string
	done        bool
	view        *kit.Node
}

type taskList struct {
	tasks *kit.Node
	items []*todoTask
}

func (list *taskList) removeTask(item *todoTask) {
	for i, current := range list.items {
		if current == item {
			list.tasks.Remove(item.view)
			list.items = append(list.items[:i], list.items[i+1:]...)

			return
		}
	}
}

func (list *taskList) addTask(title, description string) {
	item := &todoTask{title: title, description: description}
	item.view = ui.Box(ui.Row(
		widgets.Checkbox("", item.done, widgets.CheckOpts{
			OnChange: func(value bool) { item.done = value },
		}),
		ui.Column(
			widgets.Label(item.title, widgets.LabelOpts{Bold: true}),
			widgets.Label(item.description),
		),
		widgets.Button("Delete", widgets.ButtonOpts{
			OnClick: func() { list.removeTask(item) },
		}),
	))
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
}

func buildApp() *ui.App {
	draftTitle, draftDescription := "", ""
	list := taskList{tasks: ui.Column()}
	titleInput := widgets.TextField("Task", "", widgets.TextOpts{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := widgets.TextArea("", widgets.TextAreaOpts{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})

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
					list.addTask(title, strings.TrimSpace(draftDescription))
					draftTitle, draftDescription = "", ""
					titleInput.SetTextValue("")
					descriptionInput.SetTextValue("")
				},
			}),
		),
		widgets.Label("Description (optional)"),
		descriptionInput,
		widgets.Label("Your tasks"),
		ui.ScrollView(list.tasks, ui.ScrollOpts{Height: 200}),
	)
}

// #endregion todo-step-7

func main() {
	example.Run(buildApp())
}
