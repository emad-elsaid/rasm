// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-8 moves tasks up and down in the list.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm"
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

// #region todo-step-8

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

	item.view = rasm.Init(&box.Box{
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					rasm.Init(
						&checkbox.Checkbox{
							Value:    checkbox.State(item.done),
							OnChange: func(value bool) { item.done = value },
						},
					),
					rasm.Init(&column.Column{
						Content: []rasm.Widget{
							rasm.Init(&text.Text{Text: item.title, Bold: true}),
							rasm.Init(&text.Text{Text: item.description}),
						},
					}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Up"}, OnClick: func() { list.moveTask(item, -1) }}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Down"}, OnClick: func() { list.moveTask(item, 1) }}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Delete"}, OnClick: func() { list.removeTask(item) }}),
				},
			}),
		},
	})
	list.items = append(list.items, item)
	list.tasks.Add(item.view)
}

func buildWindow(a *app.App) *app.Window {
	draftTitle, draftDescription := "", ""
	list := taskList{tasks: rasm.Init(&column.Column{})}
	titleInput := rasm.Init(&textfield.TextField{
		Label:       "Task",
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := rasm.Init(
		&textarea.Textarea{Rows: 2, OnChange: func(value string) { draftDescription = value }},
	)

	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 6,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "My tasks"}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					titleInput,
					rasm.Init(&button.Button{
						Caption: text.Text{Text: "Add"},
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
				},
			}),
			rasm.Init(&text.Text{Text: "Description (optional)"}),
			descriptionInput,
			rasm.Init(&text.Text{Text: "Your tasks"}),
			rasm.Init(&scroll.Scroll{Content: list.tasks, Height: 200}),
		},
	})

	return a.NewWindowWith("To-do", [2]int{600, 480}, app.Opts{}, root)
}

// #endregion todo-step-8

func main() {
	example.Run(buildWindow(app.New()))
}
