// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-6 adds a completion checkbox to each task.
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

// #region todo-step-6

type todoTask struct {
	title       string
	description string
	done        bool
}

func (item *todoTask) card() *box.Box {
	return rasm.Init(&box.Box{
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
				},
			}),
		},
	})
}

func buildWindow(a *app.App) *app.Window {
	draftTitle, draftDescription := "", ""
	tasks := rasm.Init(&column.Column{})
	titleInput := rasm.Init(&textfield.TextField{
		Label:       "Task",
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := rasm.Init(
		&textarea.Textarea{Rows: 2, OnChange: func(value string) { draftDescription = value }},
	)
	addTask := func(title, description string) {
		item := &todoTask{title: title, description: description}
		tasks.Add(item.card())
	}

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

							addTask(title, strings.TrimSpace(draftDescription))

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
			rasm.Init(&scroll.Scroll{Content: tasks, Height: 200}),
		},
	})

	return a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
}

// #endregion todo-step-6

func main() {
	example.Run(buildWindow(app.New()))
}
