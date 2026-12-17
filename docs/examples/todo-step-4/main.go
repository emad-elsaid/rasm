// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-4 creates tasks from the text field.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

func main() {
	// #region todo-step-4
	draft := "Plan the week"
	tasks := column.New(column.Opt{})
	entry := text.New("Task", "Plan the week", text.Opt{
		OnChange: func(value string) {
			draft = value
		},
	})
	app := app.NewAppWith("To-do", [2]int{520, 430}, app.AppOpts{},
		label.New("My tasks", label.Opt{}),
		row.New(
			row.Opt{}, entry,
			button.New("Add", button.Opt{
				Fixed: true,
				OnClick: func() {
					title := strings.TrimSpace(draft)
					if title == "" {
						return
					}
					tasks.Add(box.New(box.Opt{}, label.New(title, label.Opt{})))
					draft = ""
					entry.SetTextValue("")
				},
			}),
		),
		label.New("Your tasks", label.Opt{}),
		scroll.New(tasks, scroll.Opt{Height: 200}),
	)
	// #endregion todo-step-4
	example.Run(app)
}
