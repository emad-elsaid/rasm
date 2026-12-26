// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-7 adds a delete action to each task.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm/widgets/flex"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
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
			text.New(item.title, text.Opt{Bold: true}),
			text.New(item.description, text.Opt{}),
		),
		button.New("Delete", button.Opt{
			OnClick: func() { list.removeTask(item) },
		}),
	))
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
}

func buildWindow(a *app.App) *app.Window {
	draftTitle, draftDescription := "", ""
	list := taskList{tasks: column.New(column.Opt{})}
	titleInput := textfield.New("Task", "", textfield.Opt{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := textarea.New("", textarea.Opt{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})

	root := column.New(column.Opt{Padding: 8, Spacing: new(6)},
		text.New("My tasks", text.Opt{}),
		row.New(
			row.Opt{Items: []flex.Item{flex.Portion(1), {}}}, titleInput,
			button.New("Add", button.Opt{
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
		text.New("Description (optional)", text.Opt{}),
		descriptionInput,
		text.New("Your tasks", text.Opt{}),
		scroll.New(list.tasks, scroll.Opt{Height: 200}),
	)

	return a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
}

// #endregion todo-step-7

func main() {
	example.Run(buildWindow(app.New()))
}
