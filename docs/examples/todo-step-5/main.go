// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-5 adds optional multiline task descriptions.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region todo-step-5
	type todoTask struct {
		title       string
		description string
	}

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
		tasks.Add(rasm.Init(&box.Box{
			Content: []rasm.Widget{
				rasm.Init(&column.Column{
					Content: []rasm.Widget{
						rasm.Init(&text.Text{Text: item.title, Bold: true}),
						rasm.Init(&text.Text{Text: item.description}),
					},
				}),
			},
		}))
	}
	a := app.New()
	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 6,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "My tasks"}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					titleInput,
					button.New("Add", button.Opt{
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
	window := a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
	// #endregion todo-step-5
	example.Run(window)
}
