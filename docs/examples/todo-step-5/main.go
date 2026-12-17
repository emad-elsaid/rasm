// SPDX-License-Identifier: GPL-3.0-or-later

// Command todo-step-5 adds optional multiline task descriptions.
package main

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region todo-step-5
	type todoTask struct {
		title       string
		description string
	}

	draftTitle, draftDescription := "", ""
	tasks := kit.NewColumn()
	titleInput := text.NewTextField("Task", "", text.TextOpts{
		Placeholder: "Write a task",
		OnChange:    func(value string) { draftTitle = value },
	})
	descriptionInput := text.NewTextArea("", text.TextAreaOpts{
		Rows:     2,
		OnChange: func(value string) { draftDescription = value },
	})
	addTask := func(title, description string) {
		item := &todoTask{title: title, description: description}
		tasks.Add(kit.NewBox(kit.NewColumn(
			kit.NewLabel(item.title, kit.LabelOpts{Bold: true}),
			kit.NewLabel(item.description),
		)))
	}
	app := app.NewAppWith("To-do", [2]int{520, 430}, app.AppOpts{},
		kit.NewLabel("My tasks"),
		kit.NewRow(
			titleInput,
			controls.NewButton("Add", controls.ButtonOpts{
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
		kit.NewLabel("Description (optional)"),
		descriptionInput,
		kit.NewLabel("Your tasks"),
		kit.NewScrollView(tasks, kit.ScrollOpts{Height: 200}),
	)
	// #endregion todo-step-5
	example.Run(app)
}
