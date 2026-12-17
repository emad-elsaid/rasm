// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-6 adds a completion checkbox to each task.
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

// #region todo-step-6

type todoTask struct {
	title       string
	description string
	done        bool
}

func (item *todoTask) card() *box.Box {
	return box.New(box.Opt{}, row.New(
		row.Opt{},
		checkbox.New("", item.done, checkbox.Opt{
			OnChange: func(value bool) { item.done = value },
		}),
		column.New(
			column.Opt{},
			label.New(item.title, label.Opt{Bold: true}),
			label.New(item.description, label.Opt{}),
		),
	))
}

func buildApp() *app.App {
	draftTitle, draftDescription := "", ""
	tasks := column.New(column.Opt{})
	titleInput := text.New("Task", "", text.Opt{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := textarea.New("", textarea.Opt{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})
	addTask := func(title, description string) {
		item := &todoTask{title: title, description: description}
		tasks.Add(item.card())
	}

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
					addTask(title, strings.TrimSpace(draftDescription))
					draftTitle, draftDescription = "", ""
					titleInput.SetTextValue("")
					descriptionInput.SetTextValue("")
				},
			}),
		),
		label.New("Description (optional)", label.Opt{}),
		descriptionInput,
		label.New("Your tasks", label.Opt{}),
		scroll.New(tasks, scroll.Opt{Height: 200}),
	)
}

// #endregion todo-step-6

func main() {
	example.Run(buildApp())
}
