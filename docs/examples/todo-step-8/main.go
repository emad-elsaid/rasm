// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-8 moves tasks up and down in the list.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

// #region todo-step-8

type todoTask struct {
	title       string
	description string
	done        bool
	view        *kit.Box
}

type taskList struct {
	tasks *kit.Column
	items []*todoTask
}

func (list *taskList) moveTask(item *todoTask, delta int) {
	for i, current := range list.items {
		if current != item {
			continue
		}
		next := i + delta
		if next < 0 || next >= len(list.items) || !list.tasks.Move(item.view, next) {
			return
		}
		list.items[i], list.items[next] = list.items[next], list.items[i]

		return
	}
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
	item.view = kit.NewBox(kit.NewRow(
		controls.NewCheckbox("", item.done, controls.CheckOpts{
			OnChange: func(value bool) { item.done = value },
		}),
		kit.NewColumn(
			kit.NewLabel(item.title, kit.LabelOpts{Bold: true}),
			kit.NewLabel(item.description),
		),
		controls.NewButton("Up", controls.ButtonOpts{
			OnClick: func() { list.moveTask(item, -1) },
		}),
		controls.NewButton("Down", controls.ButtonOpts{
			OnClick: func() { list.moveTask(item, 1) },
		}),
		controls.NewButton("Delete", controls.ButtonOpts{
			OnClick: func() { list.removeTask(item) },
		}),
	))
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
}

func buildApp() *app.App {
	draftTitle, draftDescription := "", ""
	list := taskList{tasks: kit.NewColumn()}
	titleInput := text.NewTextField("Task", "", text.TextOpts{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := text.NewTextArea("", text.TextAreaOpts{
		Rows: 2, OnChange: func(value string) { draftDescription = value },
	})

	return app.NewAppWith("To-do", [2]int{600, 480}, app.AppOpts{},
		kit.NewLabel("My tasks"),
		kit.NewRow(
			titleInput,
			controls.NewButton("Add", controls.ButtonOpts{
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
		kit.NewLabel("Description (optional)"),
		descriptionInput,
		kit.NewLabel("Your tasks"),
		kit.NewScrollView(list.tasks, kit.ScrollOpts{Height: 200}),
	)
}

// #endregion todo-step-8

func main() {
	example.Run(buildApp())
}
