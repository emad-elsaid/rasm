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
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region todo-step-4
	draft := "Plan the week"
	tasks := column.New(column.Opt{})
	entry := textfield.New("Task", "Plan the week", textfield.Opt{
		OnChange: func(value string) {
			draft = value
		},
	})
	a := app.New()
	root := column.New(column.Opt{Padding: 8, Spacing: new(6)},
		text.New("My tasks", text.Opt{}),
		row.New(
			row.Opt{Items: []flex.Item{flex.Portion(1), {}}}, entry,
			button.New("Add", button.Opt{
				OnClick: func() {
					title := strings.TrimSpace(draft)
					if title == "" {
						return
					}

					tasks.Add(box.New(box.Opt{}, text.New(title, text.Opt{})))

					draft = ""

					entry.SetTextValue("")
				},
			}),
		),
		text.New("Your tasks", text.Opt{}),
		scroll.New(tasks, scroll.Opt{Height: 200}),
	)
	window := a.NewWindowWith("To-do", [2]int{520, 430}, app.Opts{}, root)
	// #endregion todo-step-4
	example.Run(window)
}
