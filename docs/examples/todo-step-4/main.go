// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-4 creates tasks from the text field.
package main

import (
	"strings"

	"github.com/emad-elsaid/rasm/widgets/flex"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	a := app.New()
	root := column.New(column.Opt{Padding: 8, Spacing: new(6)},
		label.New("My tasks", label.Opt{}),
		row.New(
			row.Opt{Items: []flex.Item{flex.Portion(1), {}}}, entry,
			button.New("Add", button.Opt{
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
	window := a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
	// #endregion todo-step-4
	example.Run(window)
}
