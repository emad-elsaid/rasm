// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-4 creates tasks from the text field.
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
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region todo-step-4
	draft := "Plan the week"
	tasks := rasm.Init(&column.Column{})
	entry := rasm.Init(&textfield.TextField{
		Label: "Task",
		Text:  "Plan the week",
		OnChange: func(value string) {
			draft = value
		},
	})
	a := app.New()
	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 6,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "My tasks"}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					entry,
					rasm.Init(&button.Button{
						Caption: text.Text{Text: "Add"},
						OnClick: func() {
							title := strings.TrimSpace(draft)
							if title == "" {
								return
							}

							tasks.Add(rasm.Init(&box.Box{Content: []rasm.Widget{rasm.Init(&text.Text{Text: title})}}))

							draft = ""

							entry.SetTextValue("")
						},
					}),
				},
			}),
			rasm.Init(&text.Text{Text: "Your tasks"}),
			rasm.Init(&scroll.Scroll{Content: tasks, Height: 200}),
		},
	})
	window := a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
	// #endregion todo-step-4
	example.Run(window)
}
