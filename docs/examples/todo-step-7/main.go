// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-7 adds a delete action to each task.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

// #region todo-step-7

type todoTask struct {
	title       string
	description string
	done        bool
	view        *box.Box
}

type taskList struct {
	tasks *column.Column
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
	item.view = box.New(box.Opt{}, row.New(
		row.Opt{},
		checkbox.New("", item.done, checkbox.Opt{
			OnChange: func(value bool) { item.done = value },
		}),
		column.New(
			column.Opt{},
			label.New(item.title, label.Opt{Bold: true}),
			label.New(item.description, label.Opt{}),
		),
		button.New("Delete", button.Opt{
			OnClick: func() { list.removeTask(item) },
		}),
	))
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
}

func buildApp() *app.App {
	draftTitle, draftDescription := "", ""
	list := taskList{tasks: column.New(column.Opt{})}
	titleInput := text.New("Task", "", text.Opt{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := textarea.New("", textarea.Opt{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})

	return app.NewAppWith("To-do", [2]int{520, 430}, app.AppOpts{},
		label.New("My tasks", label.Opt{}),
		row.New(
			row.Opt{}, titleInput,
			button.New("Add", button.Opt{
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
		label.New("Description (optional)", label.Opt{}),
		descriptionInput,
		label.New("Your tasks", label.Opt{}),
		scroll.New(list.tasks, scroll.Opt{Height: 200}),
	)
}

// #endregion todo-step-7

func main() {
	example.Run(buildApp())
}
